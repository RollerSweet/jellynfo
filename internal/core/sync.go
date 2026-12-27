package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"jellynfo/internal/jelly"
)

// row is one title on its way into the items table. The names match the columns.
type row struct {
	RemoteID     string   `json:"remote_id"`
	RemoteParent string   `json:"remote_parent"`
	RemoteTop    string   `json:"remote_top"`
	Type         string   `json:"type"`
	Kind         string   `json:"kind"`
	Name         string   `json:"name"`
	SortName     string   `json:"sort_name"`
	ByName       string   `json:"by_name"`
	SeasonNo     *int     `json:"season_no"`
	EpisodeNo    *int     `json:"episode_no"`
	Year         *int     `json:"year"`
	Premiered    *string  `json:"premiered"`
	Overview     string   `json:"overview"`
	RuntimeS     int      `json:"runtime_s"`
	Genres       []string `json:"genres"`
	Studios      []string `json:"studios"`
	Tags         []string `json:"tags"`
	AgeRating    string   `json:"age_rating"`
	Score        *float64 `json:"score"`
	Critics      *float64 `json:"critics"`
	IMDB         string   `json:"imdb"`
	TMDB         string   `json:"tmdb"`
	TVDB         string   `json:"tvdb"`
	ImageTag     string   `json:"image_tag"`
	BackdropTag  string   `json:"backdrop_tag"`
	Path         string   `json:"path"`
	SizeBytes    int64    `json:"size_bytes"`
	Bitrate      int64    `json:"bitrate"`
	Container    string   `json:"container"`
	Video        string   `json:"video"`
	Audio        string   `json:"audio"`
	Channels     int      `json:"channels"`
	Width        int      `json:"width"`
	Height       int      `json:"height"`
	HDR          string   `json:"hdr"`
	AudioLangs   []string `json:"audio_langs"`
	SubLangs     []string `json:"sub_langs"`
	Versions     int      `json:"versions"`
	AddedAt      *string  `json:"added_at"`
}

const rowColumns = `remote_id, remote_parent, remote_top, type, kind, name, sort_name, by_name, season_no, episode_no, year, premiered, overview, runtime_s, genres, studios, tags,
	age_rating, score, critics, imdb, tmdb, tvdb, image_tag, backdrop_tag, path, size_bytes, bitrate, container, video, audio, channels, width, height, hdr, audio_langs, sub_langs, versions, added_at`

var types = map[string]string{"Movie": "movie", "Series": "series", "Season": "season", "Episode": "episode", "MusicAlbum": "album", "Audio": "track", "MusicVideo": "video", "Video": "video", "Book": "book", "AudioBook": "book"}

func rowOf(it jelly.Item) (row, bool) {
	typ := types[it.Type]
	if typ == "" || it.ID == "" || (typ == "episode" && it.LocationType == "Virtual") {
		return row{}, false
	}
	list := func(l []string) []string {
		if l == nil {
			return []string{}
		}
		return l
	}
	r := row{RemoteID: it.ID, Type: typ, Kind: kindOf(it.Type), Name: first(it.Name, "Untitled"), SortName: it.SortName, Year: it.ProductionYear, RuntimeS: jelly.Seconds(it.RunTimeTicks),
		Genres: list(it.Genres), Tags: list(it.Tags), Studios: []string{}, AgeRating: it.OfficialRating, Score: it.CommunityRating, Critics: it.CriticRating, Path: it.Path, Container: it.Container,
		AudioLangs: []string{}, SubLangs: []string{}, Versions: max(1, len(it.MediaSources)), ImageTag: it.ImageTags["Primary"]}
	for k, v := range it.ProviderIDs {
		switch strings.ToLower(k) {
		case "imdb":
			r.IMDB = v
		case "tmdb":
			r.TMDB = v
		case "tvdb":
			r.TVDB = v
		}
	}
	for _, s := range it.Studios {
		r.Studios = append(r.Studios, s.Name)
	}
	if len(it.BackdropImageTags) > 0 {
		r.BackdropTag = it.BackdropImageTags[0]
	}
	if t := it.PremiereDate; t != nil && t.Year() > 1000 && t.Year() < 3000 {
		s := t.Format("2006-01-02")
		r.Premiered = &s
	}
	if t := it.DateCreated; t != nil && t.Year() > 1970 && t.Year() < 3000 {
		s := t.Format(time.RFC3339)
		r.AddedAt = &s
	}
	switch typ {
	case "movie", "series", "album", "video", "book":
		r.Overview = it.Overview
	}
	switch typ {
	case "season":
		r.RemoteParent, r.RemoteTop, r.SeasonNo = it.SeriesID, it.SeriesID, it.IndexNumber
	case "episode":
		r.RemoteParent, r.RemoteTop, r.SeasonNo, r.EpisodeNo = first(it.SeasonID, it.SeriesID), it.SeriesID, it.ParentIndexNumber, it.IndexNumber
	case "track":
		r.RemoteParent, r.RemoteTop, r.SeasonNo, r.EpisodeNo = it.AlbumID, it.AlbumID, it.ParentIndexNumber, it.IndexNumber
		r.ByName = first(it.AlbumArtist, strings.Join(it.Artists, ", "))
	case "album":
		r.ByName = first(it.AlbumArtist, strings.Join(it.Artists, ", "))
	}
	for i, s := range it.MediaSources {
		r.SizeBytes += s.Size
		if i > 0 {
			continue
		}
		r.Bitrate = s.Bitrate
		r.Container = strings.Split(first(s.Container, it.Container), ",")[0]
		if r.Path == "" {
			r.Path = s.Path
		}
		seenA, seenS := map[string]bool{}, map[string]bool{}
		for _, m := range s.MediaStreams {
			switch m.Type {
			case "Video":
				if r.Video == "" && !strings.EqualFold(m.Codec, "mjpeg") && !strings.EqualFold(m.Codec, "png") {
					r.Video, r.Width, r.Height, r.HDR = codecName(m.Codec), m.Width, m.Height, hdrOf(m)
				}
			case "Audio":
				if r.Audio == "" || m.IsDefault {
					r.Audio, r.Channels = codecName(m.Codec), m.Channels
				}
				if l := m.Language; l != "" && !seenA[l] {
					seenA[l] = true
					r.AudioLangs = append(r.AudioLangs, l)
				}
			case "Subtitle":
				if l := m.Language; l != "" && !seenS[l] {
					seenS[l] = true
					r.SubLangs = append(r.SubLangs, l)
				}
			}
		}
	}
	r.Container = strings.Split(r.Container, ",")[0]
	return r, true
}

// put stores titles. Only new or changed ones are written.
func (a *App) put(ctx context.Context, server int, library *int, rows []row) (added, changed int, err error) {
	if len(rows) == 0 {
		return
	}
	b, err := json.Marshal(rows)
	if err != nil {
		return
	}
	var sets, olds, news []string
	for _, c := range strings.Split(rowColumns, ",") {
		c = strings.TrimSpace(c)
		if c == "remote_id" {
			continue
		}
		sets = append(sets, c+" = excluded."+c)
		olds = append(olds, "i."+c)
		news = append(news, "excluded."+c)
	}
	err = a.DB.QueryRow(ctx, `
		WITH w AS (
			INSERT INTO items AS i (server_id, library_id, `+rowColumns+`)
			SELECT $1, $2, `+rowColumns+` FROM json_populate_recordset(null::items, $3::json)
			ON CONFLICT (server_id, remote_id) DO UPDATE SET library_id = coalesce(excluded.library_id, i.library_id), removed_at = NULL, rev = nextval('rev'), `+strings.Join(sets, ", ")+`
			WHERE i.removed_at IS NOT NULL OR (coalesce(excluded.library_id, i.library_id), `+strings.Join(news, ", ")+`) IS DISTINCT FROM (i.library_id, `+strings.Join(olds, ", ")+`)
			RETURNING (xmax = 0) AS fresh)
		SELECT count(*) FILTER (WHERE fresh), count(*) FILTER (WHERE NOT fresh) FROM w`, server, library, string(b)).Scan(&added, &changed)
	return
}

// link connects episodes to seasons and series, and tracks to albums. It also
// connects plays that were recorded or imported before their title was known.
func (a *App) link(ctx context.Context, server int) error {
	for _, q := range []string{
		`UPDATE items c SET parent_id = p.id FROM items p WHERE c.server_id = $1 AND p.server_id = $1 AND c.remote_parent <> '' AND p.remote_id = c.remote_parent AND c.parent_id IS DISTINCT FROM p.id`,
		`UPDATE items c SET top_id = p.id FROM items p WHERE c.server_id = $1 AND p.server_id = $1 AND c.remote_top <> '' AND p.remote_id = c.remote_top AND c.top_id IS DISTINCT FROM p.id`,
		`UPDATE items SET top_id = id WHERE server_id = $1 AND top_id IS NULL AND remote_top = ''`,
		`UPDATE plays p SET item_id = i.id, kind = i.kind FROM items i WHERE p.server_id = $1 AND p.item_id IS NULL AND i.server_id = $1 AND p.remote_item <> '' AND i.remote_id = p.remote_item`,
	} {
		if _, err := a.DB.Exec(ctx, q, server); err != nil {
			return err
		}
	}
	return nil
}

const itemFields = "DateCreated,SortName,Genres,Tags,Studios,Path,MediaSources,ProviderIds,Overview,OfficialRating,CommunityRating,CriticRating,PremiereDate"

var wanted = "Movie,Series,Season,Episode,MusicAlbum,Audio,MusicVideo,Video,Book,AudioBook"

// FetchItem reads one title again, together with the series or album it belongs to.
func (a *App) FetchItem(ctx context.Context, s *Server, remote string) error {
	it, err := s.Client.One(ctx, remote, itemFields)
	if err != nil {
		return err
	}
	all := []jelly.Item{it}
	for _, id := range []string{it.SeasonID, it.SeriesID, it.AlbumID} {
		if id != "" && id != remote {
			if up, err := s.Client.One(ctx, id, itemFields); err == nil {
				all = append(all, up)
			}
		}
	}
	var rows []row
	for _, x := range all {
		if r, ok := rowOf(x); ok {
			rows = append(rows, r)
		}
	}
	if len(rows) == 0 {
		return errors.New("this kind of title is not kept")
	}
	// The library follows from the series or album, or from the folder on disk.
	var lib *int
	a.DB.QueryRow(ctx, `SELECT library_id FROM items WHERE server_id = $1 AND library_id IS NOT NULL AND (remote_id = ANY($2) OR ($3 <> '' AND path <> '' AND split_part($3, '/', 2) <> '' AND
		regexp_replace(path, '/[^/]+/[^/]+$', '') = regexp_replace($3, '/[^/]+/[^/]+$', ''))) ORDER BY (remote_id = ANY($2)) DESC LIMIT 1`, s.ID, []string{it.SeriesID, it.AlbumID, remote}, it.Path).Scan(&lib)
	if _, _, err := a.put(ctx, s.ID, lib, rows); err != nil {
		return err
	}
	return a.link(ctx, s.ID)
}

// syncServer brings people, libraries, titles and watch states up to date.
// A quick sync only looks at what changed since the last one.
func (a *App) syncServer(ctx context.Context, r *Run, s *Server, full bool) (news int, err error) {
	began := time.Now()
	var last *time.Time
	if err := a.DB.QueryRow(ctx, `SELECT synced_at FROM servers WHERE id = $1`, s.ID).Scan(&last); err != nil {
		return 0, err
	}
	if last == nil {
		full = true
	}
	info, err := s.Client.Admin(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: %s", s.Name, jelly.Plain(err))
	}
	if info.ID != s.RemoteID {
		return 0, fmt.Errorf("%s: another server answers at this address now. Connect it again if that is right", s.Name)
	}
	if _, err := a.DB.Exec(ctx, `UPDATE servers SET name = $2, version = $3 WHERE id = $1`, s.ID, info.ServerName, info.Version); err != nil {
		return 0, err
	}
	s.mu.Lock()
	s.Name, s.Version = info.ServerName, info.Version
	s.mu.Unlock()

	users, err := s.Client.Users(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: can't read the people: %s", s.Name, jelly.Plain(err))
	}
	if err := a.putPeople(ctx, s.ID, users); err != nil {
		return 0, err
	}
	r.Logf("%s: %s", s.Name, plural(len(users), "person", "people"))

	libs, err := a.putLibraries(ctx, s)
	if err != nil {
		return 0, err
	}
	total := 0
	for i, l := range libs {
		if ctx.Err() != nil {
			return news, ctx.Err()
		}
		q := url.Values{"parentId": {l.remote}, "recursive": {"true"}, "includeItemTypes": {wanted}, "fields": {itemFields}, "enableUserData": {"false"}, "sortBy": {"DateCreated"}, "sortOrder": {"Ascending"}, "enableImageTypes": {"Primary,Backdrop"}}
		if !full {
			q.Set("minDateLastSaved", last.Add(-10*time.Minute).UTC().Format(time.RFC3339))
		}
		id, seen, added, changed := l.id, []string{}, 0, 0
		err := s.Client.Items(ctx, q, 400, func(items []jelly.Item, n int) error {
			rows := make([]row, 0, len(items))
			for _, it := range items {
				if x, ok := rowOf(it); ok {
					rows = append(rows, x)
					seen = append(seen, x.RemoteID)
				}
			}
			ad, ch, err := a.put(ctx, s.ID, &id, rows)
			added, changed = added+ad, changed+ch
			if n > 0 {
				r.Progress((float64(i) + float64(len(seen))/float64(n)) / float64(len(libs)) * .8)
			}
			return err
		})
		if err != nil {
			if ctx.Err() != nil {
				return news, ctx.Err()
			}
			// One broken library must not mark all of its titles as removed.
			r.Logf("%s: can't read the library %s: %s", s.Name, l.name, jelly.Plain(err))
			continue
		}
		gone := int64(0)
		if full {
			t, err := a.DB.Exec(ctx, `UPDATE items SET removed_at = now(), rev = nextval('rev') WHERE library_id = $1 AND removed_at IS NULL AND remote_id <> ALL($2)`, l.id, seen)
			if err != nil {
				return news, err
			}
			gone = t.RowsAffected()
		}
		news += added
		total += added + changed + int(gone)
		if full || added+changed > 0 {
			r.Logf("%s, %s: %d read, %d new, %d changed, %d removed", s.Name, l.name, len(seen), added, changed, gone)
		}
	}
	if err := a.link(ctx, s.ID); err != nil {
		return news, err
	}
	if err := a.syncStates(ctx, r, s, users, last, full); err != nil {
		return news, err
	}
	if full {
		if _, err := a.DB.Exec(ctx, `
			INSERT INTO library_days (library_id, day, titles, files, size_bytes)
			SELECT l.id, current_date, count(i.id) FILTER (WHERE i.type IN ('movie','series','album','video','book')), count(i.id) FILTER (WHERE i.type IN ('movie','episode','track','video','book')), coalesce(sum(i.size_bytes), 0)
			FROM libraries l LEFT JOIN items i ON i.library_id = l.id AND i.removed_at IS NULL WHERE l.server_id = $1 AND l.removed_at IS NULL GROUP BY l.id
			ON CONFLICT (library_id, day) DO UPDATE SET titles = excluded.titles, files = excluded.files, size_bytes = excluded.size_bytes`, s.ID); err != nil {
			return news, err
		}
	}
	if _, err := a.DB.Exec(ctx, `UPDATE servers SET synced_at = $2 WHERE id = $1`, s.ID, began); err != nil {
		return news, err
	}
	if last != nil && news > 0 {
		a.newTitles(ctx, s, began)
	}
	if total > 0 || last == nil {
		a.Changed()
	}
	return news, nil
}

func (a *App) putPeople(ctx context.Context, server int, users []jelly.User) error {
	ids := make([]string, 0, len(users))
	for _, u := range users {
		ids = append(ids, u.ID)
		var seen *time.Time
		if !u.LastActivity.IsZero() && u.LastActivity.Year() > 1970 {
			seen = &u.LastActivity
		}
		if _, err := a.DB.Exec(ctx, `
			INSERT INTO people (server_id, remote_id, name, is_admin, disabled, image_tag, last_seen_at) VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (server_id, remote_id) DO UPDATE SET name = excluded.name, is_admin = excluded.is_admin, disabled = excluded.disabled, image_tag = excluded.image_tag,
				last_seen_at = excluded.last_seen_at, removed_at = NULL`, server, u.ID, u.Name, u.Policy.IsAdministrator, u.Policy.IsDisabled, u.PrimaryImageTag, seen); err != nil {
			return err
		}
	}
	if len(ids) == 0 {
		return nil
	}
	_, err := a.DB.Exec(ctx, `UPDATE people SET removed_at = now() WHERE server_id = $1 AND removed_at IS NULL AND remote_id <> ALL($2)`, server, ids)
	return err
}

type libRef struct {
	id           int
	remote, name string
}

func (a *App) putLibraries(ctx context.Context, s *Server) ([]libRef, error) {
	folders, err := s.Client.Libraries(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: can't read the libraries: %s", s.Name, jelly.Plain(err))
	}
	var out []libRef
	ids := []string{}
	for _, f := range folders {
		switch f.CollectionType {
		case "boxsets", "playlists", "livetv", "trailers":
			continue
		case "":
			f.CollectionType = "mixed"
		}
		l := libRef{remote: f.ItemID, name: f.Name}
		ids = append(ids, f.ItemID)
		if err := a.DB.QueryRow(ctx, `INSERT INTO libraries (server_id, remote_id, name, kind) VALUES ($1, $2, $3, $4)
			ON CONFLICT (server_id, remote_id) DO UPDATE SET name = excluded.name, kind = excluded.kind, removed_at = NULL RETURNING id`, s.ID, f.ItemID, f.Name, f.CollectionType).Scan(&l.id); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	if _, err := a.DB.Exec(ctx, `UPDATE libraries SET removed_at = now() WHERE server_id = $1 AND removed_at IS NULL AND remote_id <> ALL($2)`, s.ID, ids); err != nil {
		return nil, err
	}
	_, err = a.DB.Exec(ctx, `UPDATE items i SET removed_at = now(), rev = nextval('rev') FROM libraries l WHERE l.id = i.library_id AND l.server_id = $1 AND l.removed_at IS NOT NULL AND i.removed_at IS NULL`, s.ID)
	return out, err
}

type state struct {
	Item     string  `json:"remote_id"`
	Played   bool    `json:"played"`
	Count    int     `json:"play_count"`
	Last     *string `json:"last_at"`
	Position int     `json:"position_s"`
	Favorite bool    `json:"favorite"`
}

// syncStates reads what each person has played, stopped halfway or marked as a
// favourite. The media server knows this also for the time before Jellynfo.
func (a *App) syncStates(ctx context.Context, r *Run, s *Server, users []jelly.User, last *time.Time, full bool) error {
	for n, u := range users {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !full && last != nil && u.LastActivity.Before(last.Add(-10*time.Minute)) {
			continue
		}
		var person int
		var tracked bool
		if err := a.DB.QueryRow(ctx, `SELECT id, tracked FROM people WHERE server_id = $1 AND remote_id = $2`, s.ID, u.ID).Scan(&person, &tracked); err != nil {
			return err
		}
		if !tracked {
			if _, err := a.DB.Exec(ctx, `DELETE FROM item_state WHERE person_id = $1`, person); err != nil {
				return err
			}
			continue
		}
		all := map[string]state{}
		var failed error
		for _, f := range []string{"IsPlayed", "IsResumable", "IsFavorite"} {
			q := url.Values{"userId": {u.ID}, "recursive": {"true"}, "filters": {f}, "enableUserData": {"true"}, "enableImages": {"false"}, "includeItemTypes": {"Movie,Episode,Audio,MusicVideo,Video,Book,AudioBook"}}
			if f == "IsFavorite" {
				q.Set("includeItemTypes", "Movie,Series,Episode,MusicAlbum,Audio")
			}
			if failed = s.Client.Items(ctx, q, 1000, func(items []jelly.Item, _ int) error {
				for _, it := range items {
					d := it.UserData
					st := state{Item: it.ID, Played: d.Played, Count: d.PlayCount, Position: jelly.Seconds(d.PlaybackPositionTicks), Favorite: d.IsFavorite}
					if t := d.LastPlayedDate; t != nil && t.Year() > 1990 {
						x := t.Format(time.RFC3339)
						st.Last = &x
					}
					all[it.ID] = st
				}
				return nil
			}); failed != nil {
				break
			}
		}
		if failed != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			r.Logf("%s: can't read what one person has played: %s", s.Name, jelly.Plain(failed))
			continue
		}
		list := make([]state, 0, len(all))
		for _, x := range all {
			list = append(list, x)
		}
		if _, err := a.DB.Exec(ctx, `
			WITH x AS (SELECT i.id, q.* FROM json_to_recordset($3::json) AS q (remote_id text, played boolean, play_count int, last_at timestamptz, position_s int, favorite boolean)
			           JOIN items i ON i.server_id = $1 AND i.remote_id = q.remote_id),
			gone AS (DELETE FROM item_state WHERE person_id = $2 AND item_id NOT IN (SELECT id FROM x))
			INSERT INTO item_state AS s (person_id, item_id, played, play_count, last_at, position_s, favorite)
			SELECT $2, id, played, play_count, last_at, position_s, favorite FROM x
			ON CONFLICT (person_id, item_id) DO UPDATE SET played = excluded.played, play_count = excluded.play_count, last_at = coalesce(excluded.last_at, s.last_at), position_s = excluded.position_s, favorite = excluded.favorite
			WHERE (s.played, s.play_count, s.last_at, s.position_s, s.favorite) IS DISTINCT FROM (excluded.played, excluded.play_count, excluded.last_at, excluded.position_s, excluded.favorite)`,
			s.ID, person, mustJSON(list)); err != nil {
			return err
		}
		r.Progress(.8 + .2*float64(n+1)/float64(len(users)))
	}
	return nil
}

// newTitles sends one alert for what arrived since the last sync.
func (a *App) newTitles(ctx context.Context, s *Server, since time.Time) {
	rows, err := a.DB.Query(ctx, `
		SELECT t.id, t.remote_id, t.name, t.year, t.kind, count(*) FILTER (WHERE i.type = 'episode')
		FROM items i JOIN items t ON t.id = i.top_id JOIN libraries l ON l.id = i.library_id
		WHERE i.server_id = $1 AND i.type IN ('movie','episode','album','video','book') AND i.added_at > $2 AND i.added_at < now() + interval '1 day' AND i.removed_at IS NULL AND l.tracked
		GROUP BY t.id ORDER BY max(i.added_at) DESC LIMIT 12`, s.ID, since.Add(-36*time.Hour))
	if err != nil {
		return
	}
	defer rows.Close()
	var known map[string]bool
	a.DB.Get(ctx, "announced", &known)
	now := map[string]bool{}
	for rows.Next() {
		var id int64
		var remote, name, kind string
		var year *int
		var eps int
		if rows.Scan(&id, &remote, &name, &year, &kind, &eps) != nil {
			return
		}
		key := fmt.Sprintf("%d:%d", id, eps)
		now[key] = true
		if known[key] {
			continue
		}
		title := name
		if year != nil {
			title += fmt.Sprintf(" (%d)", *year)
		}
		text := "New in " + s.Name
		if eps > 0 {
			text = plural(eps, "new episode", "new episodes") + " in " + s.Name
		}
		a.Alert(Alert{Event: "media.added", Server: s.ID, Title: title, Text: text, Link: jelly.Link(s.Kind, s.PublicURL, s.RemoteID, remote), Image: id,
			Data: map[string]any{"title": name, "year": year, "kind": kind, "episodes": eps, "server": s.Name}})
	}
	a.DB.Put(ctx, "announced", now)
}
