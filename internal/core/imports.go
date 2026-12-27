package core

import (
	"bufio"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"jellynfo/internal/config"
	"jellynfo/internal/jelly"
)

// oldPlay is a play from another app. The names match the query in putPlays.
type oldPlay struct {
	Key      string    `json:"k"`
	Person   string    `json:"person"`
	Name     string    `json:"person_name"`
	Item     string    `json:"item"`
	ItemName string    `json:"item_name"`
	Top      string    `json:"top"`
	TopName  string    `json:"top_name"`
	Type     string    `json:"type"`
	Season   *int      `json:"season_no"`
	Episode  *int      `json:"episode_no"`
	Started  time.Time `json:"started"`
	Ended    time.Time `json:"ended"`
	Watched  int       `json:"watched"`
	Method   string    `json:"method"`
	Reasons  []string  `json:"reasons"`
	IP       string    `json:"ip"`
	Away     bool      `json:"away"`
	Device   string    `json:"device"`
	DeviceID string    `json:"device_id"`
	Client   string    `json:"client"`
	Version  string    `json:"version"`
	Shape    string    `json:"shape"`
	Stream   Stream    `json:"stream"`
}

type importer struct {
	a      *App
	r      *Run
	server *Server
	source string
	batch  []oldPlay
	read   int
	stored int
	known  int // already here
	short  int // shorter than the shortest play that is kept
	odd    int // without a person, a title or a time
}

func (m *importer) add(ctx context.Context, p oldPlay) error {
	m.read++
	switch {
	case p.Person == "" || p.Item == "" || p.Started.Year() < 1995:
		m.odd++
		return nil
	case p.Watched < m.a.DB.Settings().MinSeconds:
		m.short++
		return nil
	}
	if p.Reasons == nil {
		p.Reasons = []string{}
	}
	p.Name, p.Device, p.DeviceID = tidy(p.Name, 120), tidy(p.Device, 120), tidy(p.DeviceID, 200)
	p.Client, p.Version = tidy(p.Client, 80), tidy(p.Version, 40)
	p.Shape, p.Away = shapeOf(p.Device, p.Client), m.a.away(p.IP)
	if p.DeviceID == "" {
		p.DeviceID = p.Device
	}
	m.batch = append(m.batch, p)
	if len(m.batch) >= 500 {
		return m.flush(ctx)
	}
	return nil
}

func (m *importer) flush(ctx context.Context) error {
	if len(m.batch) == 0 {
		return nil
	}
	db, js, id := m.a.DB, mustJSON(m.batch), m.server.ID
	const from = ` FROM json_to_recordset($2::json) AS q (k text, person text, person_name text, item text, item_name text, top text, top_name text, type text, season_no int, episode_no int,
		started timestamptz, ended timestamptz, watched int, method text, reasons text[], ip text, away boolean, device text, device_id text, client text, version text, shape text, stream jsonb)`
	// People, devices and titles the server no longer has are kept as removed, so
	// that the history still has names.
	for _, q := range []string{
		`INSERT INTO people (server_id, remote_id, name, removed_at) SELECT DISTINCT ON (person) $1::int, person, coalesce(nullif(person_name, ''), 'Former account'), now()` + from + ` ON CONFLICT DO NOTHING`,
		`INSERT INTO devices (server_id, remote_id, name, client, version, shape) SELECT DISTINCT ON (device_id, client) $1::int, device_id, coalesce(nullif(device, ''), client), client, coalesce(version, ''), shape` + from + ` WHERE device_id <> '' OR client <> '' ON CONFLICT DO NOTHING`,
		`INSERT INTO items (server_id, remote_id, type, kind, name, removed_at) SELECT DISTINCT ON (top) $1::int, top, 'series', 'show', coalesce(nullif(top_name, ''), 'Removed show'), now()` + from + ` WHERE top <> '' AND top <> item ON CONFLICT DO NOTHING`,
		`INSERT INTO items (server_id, remote_id, remote_top, remote_parent, type, kind, name, season_no, episode_no, removed_at)
			SELECT DISTINCT ON (item) $1::int, item, CASE WHEN top <> item THEN top ELSE '' END, CASE WHEN top <> item THEN top ELSE '' END, type,
				CASE type WHEN 'movie' THEN 'movie' WHEN 'episode' THEN 'show' WHEN 'track' THEN 'music' WHEN 'album' THEN 'music' ELSE 'other' END, coalesce(nullif(item_name, ''), 'Removed title'), season_no, episode_no, now()` + from + `
			ON CONFLICT (server_id, remote_id) DO UPDATE SET type = excluded.type, kind = excluded.kind WHERE items.removed_at IS NOT NULL AND items.type = 'track' AND excluded.type = 'movie'`,
	} {
		if _, err := db.Exec(ctx, q, id, js); err != nil {
			return err
		}
	}
	// A play that Jellynfo or another import has already is recognised by the
	// person, the title and an overlapping time.
	t, err := db.Exec(ctx, `
		INSERT INTO plays (server_id, person_id, item_id, device_id, remote_item, item_name, top_name, kind, started_at, ended_at, seen_at, watched_s, paused_s, runtime_s, position_s, pct, finished, method, reasons, ip, away, stream, source, import_key)
		SELECT $1, u.id, i.id, d.id, q.item, q.item_name, q.top_name, i.kind, q.started, q.ended, q.ended, q.watched, greatest(0, extract(epoch FROM q.ended - q.started)::int - q.watched), i.runtime_s,
			CASE WHEN i.runtime_s > 0 THEN least(i.runtime_s, q.watched) ELSE q.watched END, CASE WHEN i.runtime_s > 0 THEN least(100, q.watched * 100.0 / i.runtime_s) ELSE 0 END,
			i.runtime_s > 0 AND q.watched * 100.0 / i.runtime_s >= $4, q.method, q.reasons, q.ip, q.away, q.stream, $3, q.k`+from+`
		JOIN people u ON u.server_id = $1 AND u.remote_id = q.person
		JOIN items i ON i.server_id = $1 AND i.remote_id = q.item
		LEFT JOIN devices d ON d.server_id = $1 AND d.remote_id = q.device_id AND d.client = q.client
		WHERE NOT EXISTS (SELECT 1 FROM plays p WHERE p.person_id = u.id AND p.item_id = i.id AND p.source <> $3
			AND p.started_at < q.ended + interval '4 minutes' AND coalesce(p.ended_at, now()) > q.started - interval '4 minutes')
		ON CONFLICT (server_id, source, import_key) DO NOTHING`, id, js, m.source, m.a.DB.Settings().FinishedPct)
	if err != nil {
		return err
	}
	n := int(t.RowsAffected())
	m.stored, m.known, m.batch = m.stored+n, m.known+len(m.batch)-n, m.batch[:0]
	return nil
}

func (m *importer) done(ctx context.Context) error {
	if err := m.flush(ctx); err != nil {
		return err
	}
	if err := m.a.link(ctx, m.server.ID); err != nil {
		return err
	}
	if err := m.settle(ctx); err != nil {
		return err
	}
	if err := m.a.DB.MarkRepeats(ctx); err != nil {
		return err
	}
	left := ""
	for _, x := range []struct {
		n    int
		text string
	}{{m.known, "already here"}, {m.short, fmt.Sprintf("shorter than %d seconds", m.a.DB.Settings().MinSeconds)}, {m.odd, "without a person, a title or a time"}} {
		if x.n > 0 {
			left += fmt.Sprintf(", %d %s", x.n, x.text)
		}
	}
	m.r.Logf("%d plays read: %d added%s", m.read, m.stored, left)
	m.r.Sum("%s added%s", plural(m.stored, "play", "plays"), left)
	m.a.Changed()
	return nil
}

// settle corrects what the other app could not know. It only noted how long
// something played, not how far people got.
func (m *importer) settle(ctx context.Context) error {
	db, set := m.a.DB, m.a.DB.Settings()
	if _, err := db.Exec(ctx, `UPDATE plays p SET kind = i.kind FROM items i WHERE i.id = p.item_id AND p.server_id = $1 AND p.source = $2 AND p.kind <> i.kind`, m.server.ID, m.source); err != nil {
		return err
	}
	t, err := db.Exec(ctx, `UPDATE plays SET watched_s = runtime_s, paused_s = 0, ended_at = started_at + make_interval(secs => runtime_s), seen_at = started_at + make_interval(secs => runtime_s)
		WHERE server_id = $1 AND source = $2 AND kind IN ('movie', 'show') AND runtime_s > 0 AND watched_s > runtime_s + 4 * 3600`, m.server.ID, m.source)
	if err != nil {
		return err
	}
	if n := t.RowsAffected(); n > 0 {
		m.r.Logf("%d went on for hours after the title had ended, because the player hung: counted as watched once", n)
	}

	rows, err := db.Query(ctx, `
		SELECT p.id, p.person_id, p.item_id, p.watched_s, p.runtime_s, p.position_s, p.finished, coalesce(s.played, false), i.removed_at IS NOT NULL
		FROM plays p JOIN items i ON i.id = p.item_id LEFT JOIN item_state s ON s.person_id = p.person_id AND s.item_id = p.item_id
		WHERE p.server_id = $1 AND p.source = $2 AND p.runtime_s > 0 ORDER BY p.person_id, p.item_id, p.started_at, p.id`, m.server.ID, m.source)
	if err != nil {
		return err
	}
	defer rows.Close()
	var ids []int64
	var at []int
	var far []float32
	var done []bool
	var l []part
	var person, runtime int
	var item int64
	var seen, gone bool
	settled := func() {
		sittings(l, runtime, set.FinishedPct, seen, gone)
		for _, p := range l {
			if p.at != p.was || p.done != p.wasDone {
				ids, at, far, done = append(ids, p.id), append(at, p.at), append(far, float32(p.at)/float32(runtime)*100), append(done, p.done)
			}
		}
		l = l[:0]
	}
	for rows.Next() {
		var p part
		var who, length int
		var what int64
		var s, g bool
		if err := rows.Scan(&p.id, &who, &what, &p.watched, &length, &p.was, &p.wasDone, &s, &g); err != nil {
			return err
		}
		if len(l) > 0 && (who != person || what != item) {
			settled()
		}
		person, item, runtime, seen, gone = who, what, length, s, g
		l = append(l, p)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(l) > 0 {
		settled()
	}
	if len(ids) == 0 {
		return nil
	}
	_, err = db.Exec(ctx, `UPDATE plays p SET position_s = q.at, pct = q.far, finished = q.done FROM unnest($1::bigint[], $2::int[], $3::real[], $4::boolean[]) AS q (id, at, far, done) WHERE p.id = q.id`, ids, at, far, done)
	return err
}

// part is one play of a title that someone may have watched in several parts.
type part struct {
	id      int64
	watched int
	at, was int // how far it got, in seconds
	done    bool
	wasDone bool
}

// sittings finds out which plays reached the end. l holds the plays of one
// person and one title in order, enough is the share that counts as finished.
//
// A play that is long enough did. When there is none but the media server says
// this person has seen the title, it was watched in parts, or without the intro
// and the credits: the play that brings the total to 70% was the last part. For
// a title that is gone nobody can say, so there the total has to be enough.
func sittings(l []part, runtime, enough int, seen, gone bool) {
	alone := false
	for i := range l {
		p := &l[i]
		p.at = min(runtime, p.watched)
		p.done = p.watched*100 >= runtime*enough
		alone = alone || p.done
	}
	if alone || !(seen || gone) {
		return
	}
	need := enough
	if seen {
		need = min(enough, 70)
	}
	total := 0
	for i := range l {
		if total += l[i].watched; total*100 >= runtime*need {
			l[i].at, l[i].done = runtime, true
			return
		}
	}
}

/* ---------- Jellystat ---------- */

// jsRow is a play as Jellystat stores it. Numbers sometimes come as text.
type jsRow struct {
	ID                 text `json:"Id"`
	UserID             text `json:"UserId"`
	UserName           text
	Client             text
	DeviceName         text
	DeviceID           text `json:"DeviceId"`
	ApplicationVersion text
	NowPlayingItemID   text `json:"NowPlayingItemId"`
	NowPlayingItemName text
	EpisodeID          text `json:"EpisodeId"`
	SeriesName         text
	PlaybackDuration   loose
	PlayMethod         text
	Inserted           text `json:"ActivityDateInserted"`
	MediaStreams       []jelly.Stream
	TranscodingInfo    *jelly.Transcoding
	OriginalContainer  text
	RemoteEndPoint     text
	SeasonNumber       *int
	EpisodeNumber      *int
	Imported           bool `json:"imported"`
}

// text also takes numbers: the API of Jellystat sends the version 1.0, or a
// film that is called 1917, as a number.
type text string

func (t *text) UnmarshalJSON(b []byte) error {
	var s string
	switch {
	case json.Unmarshal(b, &s) == nil:
		*t = text(s)
	case b[0] != '{' && b[0] != '[':
		*t = text(b)
	}
	return nil
}

// lenient forgives a single value of an unexpected type. Everything around it
// was read, so one odd field does not cost a whole play.
func lenient(err error) error {
	var t *json.UnmarshalTypeError
	if errors.As(err, &t) {
		return nil
	}
	return err
}

type loose float64

func (l *loose) UnmarshalJSON(b []byte) error {
	f, err := strconv.ParseFloat(strings.Trim(string(b), `" `), 64)
	if err == nil {
		*l = loose(f)
	}
	return nil
}

func parseTime(s string) time.Time {
	for _, f := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.999Z0700", "2006-01-02 15:04:05.999Z07:00", "2006-01-02 15:04:05.999-07", "2006-01-02 15:04:05.9999999", "2006-01-02 15:04:05"} {
		if t, err := time.Parse(f, s); err == nil {
			return t
		}
	}
	return time.Time{}
}

// play converts a row. Jellystat notes when a play ended, so the start is
// worked out from its length.
func (j jsRow) play(kinds map[string]string) oldPlay {
	id := func(s text) string { return strings.ToLower(strings.ReplaceAll(string(s), "-", "")) }
	end := parseTime(string(j.Inserted))
	w := int(j.PlaybackDuration)
	p := oldPlay{Key: string(j.ID), Person: id(j.UserID), Name: string(j.UserName), Item: id(j.NowPlayingItemID), Top: id(j.NowPlayingItemID), ItemName: string(j.NowPlayingItemName), TopName: string(j.NowPlayingItemName),
		Ended: end, Started: end.Add(-time.Duration(w) * time.Second), Watched: w, IP: cleanIP(string(j.RemoteEndPoint)), Device: string(j.DeviceName), DeviceID: string(j.DeviceID), Client: string(j.Client), Version: string(j.ApplicationVersion),
		Season: j.SeasonNumber, Episode: j.EpisodeNumber}
	if j.Imported { // these came from the plugin, which notes the start
		p.Started, p.Ended = end, end.Add(time.Duration(w)*time.Second)
	}
	if len(j.EpisodeID) > 1 { // "1" stands for "no episode" in the API
		p.Item, p.TopName, p.Type = id(j.EpisodeID), string(j.SeriesName), "episode"
	} else if p.Type = kinds[p.Item]; p.Type == "" {
		p.Type = guess(j.MediaStreams, w)
	}
	x := jelly.Session{NowPlayingItem: &jelly.Item{Container: string(j.OriginalContainer), MediaStreams: j.MediaStreams}, TranscodingInfo: j.TranscodingInfo, ApplicationVersion: string(j.ApplicationVersion)}
	x.PlayState.PlayMethod = strings.Split(string(j.PlayMethod), " ")[0]
	p.Method, p.Reasons, p.Stream = describe(x)
	return p
}

// guess tells what a title was that is not in the library any more: with a
// picture it was a film, and with only sound a song.
func guess(l []jelly.Stream, watched int) string {
	sound := false
	for _, s := range l {
		switch s.Type {
		case "Video":
			if c := strings.ToLower(s.Codec); c != "mjpeg" && c != "png" { // the cover of a song
				return "movie"
			}
		case "Audio":
			sound = true
		}
	}
	if sound || watched < 1200 {
		return "track"
	}
	return "movie"
}

// ImportJellystatFile reads a backup made by Jellystat: the older .json or the
// newer .jsonl, also inside a gzip file.
func (a *App) ImportJellystatFile(ctx context.Context, r *Run, server *Server, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	size := int64(1)
	if i, err := f.Stat(); err == nil {
		size = max(1, i.Size())
	}
	var rd io.Reader = bufio.NewReaderSize(f, 1<<16)
	if b, _ := rd.(*bufio.Reader).Peek(2); len(b) == 2 && b[0] == 0x1f && b[1] == 0x8b {
		if rd, err = gzip.NewReader(rd); err != nil {
			return errors.New("the file is damaged")
		}
	}
	m := &importer{a: a, r: r, server: server, source: "jellystat"}
	kinds, runtimes, found := map[string]string{}, []map[string]any{}, false
	n := 0
	in := &meter{r: rd, left: maxLine}
	each := func(table string, raw json.RawMessage) error {
		in.left = maxLine // for the next row
		if n++; n%2000 == 0 {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			at, _ := f.Seek(0, io.SeekCurrent)
			r.Progress(float64(at) / float64(size))
		}
		switch table {
		case "jf_library_items", "jf_library_episodes":
			found = true
			var x struct {
				ID             string `json:"Id"`
				EpisodeID      string `json:"EpisodeId"`
				Name, Type     string
				ProductionYear *int
				RunTimeTicks   loose
				Primary        string `json:"ImageTagsPrimary"`
				Archived       bool   `json:"archived"`
			}
			if json.Unmarshal(raw, &x) != nil {
				return nil
			}
			id := first(x.EpisodeID, x.ID)
			t := types[x.Type]
			kinds[id] = t
			if x.Archived && t != "" {
				runtimes = append(runtimes, map[string]any{"remote_id": id, "runtime_s": int(x.RunTimeTicks / 1e7), "year": x.ProductionYear, "name": x.Name})
			}
		case "jf_playback_activity":
			found = true
			var x jsRow
			if err := lenient(json.Unmarshal(raw, &x)); err != nil {
				m.read++
				m.odd++
				return nil
			}
			return m.add(ctx, x.play(kinds))
		}
		return nil
	}
	if err := readTables(json.NewDecoder(in), each); err != nil {
		return err
	}
	if !found {
		return errors.New("there is no Jellystat history in this file")
	}
	if err := m.flush(ctx); err != nil {
		return err
	}
	if len(runtimes) > 0 {
		// Removed titles get back their length and year, and with the length how
		// far someone watched.
		if _, err := a.DB.Exec(ctx, `UPDATE items i SET runtime_s = q.runtime_s, year = coalesce(i.year, q.year) FROM json_to_recordset($2::json) AS q (remote_id text, runtime_s int, year int, name text)
			WHERE i.server_id = $1 AND i.remote_id = q.remote_id AND i.runtime_s = 0 AND q.runtime_s > 0`, server.ID, mustJSON(runtimes)); err != nil {
			return err
		}
		if _, err := a.DB.Exec(ctx, `UPDATE plays p SET runtime_s = i.runtime_s, pct = least(100, p.watched_s * 100.0 / i.runtime_s), finished = p.watched_s * 100.0 / i.runtime_s >= $2
			FROM items i WHERE i.id = p.item_id AND p.server_id = $1 AND p.source = 'jellystat' AND p.runtime_s = 0 AND i.runtime_s > 0`, server.ID, a.DB.Settings().FinishedPct); err != nil {
			return err
		}
	}
	return m.done(ctx)
}

// maxLine is the largest row that is read from a file, in bytes. Without a
// limit a small packed file could fill the memory.
const maxLine = 16 << 20

// meter stops reading when nothing useful came for too long.
type meter struct {
	r    io.Reader
	left int
}

func (m *meter) Read(b []byte) (int, error) {
	if m.left <= 0 {
		return 0, errors.New("this file has a part that is far too large")
	}
	n, err := m.r.Read(b[:min(len(b), m.left)])
	m.left -= n
	return n, err
}

// readTables walks through both file formats without loading them whole.
func readTables(d *json.Decoder, each func(string, json.RawMessage) error) error {
	bad := errors.New("this is not a Jellystat backup")
	t, err := d.Token()
	if err != nil {
		return bad
	}
	switch t {
	case json.Delim('['): // [{"jf_users": [row, row]}, {"jf_libraries": [...]}]
		for d.More() {
			if t, err = d.Token(); err != nil || t != json.Delim('{') {
				return bad
			}
			for d.More() {
				k, err := d.Token()
				name, ok := k.(string)
				if err != nil || !ok {
					return bad
				}
				if t, err = d.Token(); err != nil || t != json.Delim('[') {
					return bad
				}
				for d.More() {
					var raw json.RawMessage
					if err := d.Decode(&raw); err != nil {
						return errors.New("the file is damaged or not complete")
					}
					if err := each(name, raw); err != nil {
						return err
					}
				}
				d.Token()
			}
			d.Token()
		}
		return nil
	case json.Delim('{'): // {"type":"row","table":"jf_users","data":{...}} on every line
		first := map[string]json.RawMessage{}
		for d.More() {
			k, err := d.Token()
			name, ok := k.(string)
			var raw json.RawMessage
			if err != nil || !ok || d.Decode(&raw) != nil {
				return bad
			}
			first[name] = raw
		}
		d.Token()
		if first["type"] == nil || first["table"] == nil {
			return bad
		}
		var tb string
		json.Unmarshal(first["table"], &tb)
		if string(first["type"]) == `"row"` {
			if err := each(tb, first["data"]); err != nil {
				return err
			}
		}
		for {
			var l struct {
				Type, Table string
				Data        json.RawMessage
			}
			if err := d.Decode(&l); err == io.EOF {
				return nil
			} else if err != nil {
				return errors.New("the file is damaged or not complete")
			}
			if l.Type == "row" {
				if err := each(l.Table, l.Data); err != nil {
					return err
				}
			}
		}
	}
	return bad
}

// ImportJellystatLive copies the history from a running Jellystat. It only reads.
func (a *App) ImportJellystatLive(ctx context.Context, r *Run, server *Server, base, key string) error {
	m := &importer{a: a, r: r, server: server, source: "jellystat"}
	if err := readJellystat(ctx, base, key, r.Progress, func(x jsRow) error { return m.add(ctx, x.play(nil)) }); err != nil {
		return err
	}
	if m.read == 0 {
		return errors.New("Jellystat has no history")
	}
	return m.done(ctx)
}

// readJellystat hands over every play of a running Jellystat, once.
//
// Its list of the whole history has one line for each person and title. For an
// episode that line holds all plays, but for a film or a song only the newest.
// So this list only tells who there is, and then the plays are read person by
// person. People who are gone from the media server are in it too.
func readJellystat(ctx context.Context, base, key string, progress func(float64), each func(jsRow) error) error {
	client := &http.Client{Timeout: 3 * time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	ask := func(path, person string, page int, into any) error {
		q := url.Values{"size": {"250"}, "page": {strconv.Itoa(page)}, "sort": {"ActivityDateInserted"}, "desc": {"true"}}
		method, body := http.MethodGet, io.Reader(nil)
		if person != "" {
			method, body = http.MethodPost, strings.NewReader(mustJSON(map[string]string{"userid": person}))
		}
		req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(base, "/")+path+"?"+q.Encode(), body)
		if err != nil {
			return err
		}
		req.Header.Set("x-api-token", key)
		req.Header.Set("User-Agent", "Jellynfo/"+config.Version)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		res, err := client.Do(req)
		if err != nil {
			return errors.New(jelly.Plain(err))
		}
		defer res.Body.Close()
		switch {
		case res.StatusCode == 404 && person != "":
			return errors.New("this Jellystat is too old to be read directly. Make a backup in Jellystat and import that file")
		case res.StatusCode == 401 || res.StatusCode == 403 || res.StatusCode == 404:
			return errors.New("Jellystat refused the API key. Make one in Jellystat under Settings, API Key")
		case res.StatusCode != 200:
			return fmt.Errorf("Jellystat answered with status %d", res.StatusCode)
		case !strings.Contains(res.Header.Get("Content-Type"), "json"):
			return errors.New("this address answers, but it is not Jellystat")
		}
		return lenient(json.NewDecoder(io.LimitReader(res.Body, 512<<20)).Decode(into))
	}

	var people []string
	known := map[string]bool{}
	for page := 1; ; page++ {
		var h struct {
			Pages   loose `json:"pages"`
			Results []struct {
				UserID text `json:"UserId"`
			} `json:"results"`
		}
		if err := ask("/api/getHistory", "", page, &h); err != nil {
			return err
		}
		for _, x := range h.Results {
			if id := string(x.UserID); id != "" && !known[id] {
				known[id] = true
				people = append(people, id)
			}
		}
		if len(h.Results) == 0 || float64(page) >= float64(h.Pages) {
			break
		}
		progress(.3 * float64(page) / float64(h.Pages))
	}
	for i, person := range people {
		// A play that is added meanwhile moves the others on, so that the last one
		// of a page comes again on the next.
		seen := map[text]bool{}
		for page := 1; ; page++ {
			var h struct {
				Pages   loose   `json:"pages"`
				Results []jsRow `json:"results"`
			}
			if err := ask("/api/getUserHistory", person, page, &h); err != nil {
				return err
			}
			for _, x := range h.Results {
				if x.ID != "" && seen[x.ID] {
					continue
				}
				seen[x.ID] = true
				if err := each(x); err != nil {
					return err
				}
			}
			part := 1.0
			if h.Pages > 0 {
				part = min(1, float64(page)/float64(h.Pages))
			}
			progress(.3 + .7*(float64(i)+part)/float64(len(people)))
			if len(h.Results) == 0 || float64(page) >= float64(h.Pages) {
				break
			}
		}
	}
	return nil
}

/* ---------- Playback Reporting plugin ---------- */

func (a *App) importPlugin(ctx context.Context, r *Run) error {
	var problems []string
	total := 0
	for _, s := range a.Servers() {
		m := &importer{a: a, r: r, server: s, source: "plugin"}
		var last string
		a.DB.QueryRow(ctx, `SELECT coalesce(max(import_key::bigint), 0)::text FROM plays WHERE server_id = $1 AND source = 'plugin' AND import_key ~ '^[0-9]+$'`, s.ID).Scan(&last)
		if last == "" {
			last = "0"
		}
		loc := a.DB.Settings().Location() // the plugin writes the local time of its server
		for from, _ := strconv.ParseInt(last, 10, 64); ; {
			_, rows, err := s.Client.PluginQuery(ctx, fmt.Sprintf(`SELECT rowid, DateCreated, UserId, ItemId, ItemType, ItemName, PlaybackMethod, ClientName, DeviceName, PlayDuration FROM PlaybackActivity WHERE rowid > %d ORDER BY rowid LIMIT 2000`, from))
			if err != nil {
				var je *jelly.Error
				if errors.As(err, &je) && je.Status == 404 {
					err = errors.New("the Playback Reporting plugin is not installed")
				}
				problems = append(problems, s.Name+": "+err.Error())
				break
			}
			if len(rows) == 0 {
				break
			}
			for _, x := range rows {
				if len(x) < 10 {
					continue
				}
				t := func(i int) string {
					if x[i] == nil {
						return ""
					}
					if f, ok := x[i].(float64); ok {
						return strconv.FormatInt(int64(f), 10)
					}
					return strings.TrimSpace(fmt.Sprint(x[i]))
				}
				from, _ = strconv.ParseInt(t(0), 10, 64)
				at, err := time.ParseInLocation("2006-01-02 15:04:05", strings.Split(strings.ReplaceAll(t(1), "T", " "), ".")[0], loc)
				if err != nil {
					continue
				}
				w, _ := strconv.ParseFloat(t(9), 64)
				typ := types[t(4)]
				if typ == "" {
					continue
				}
				p := oldPlay{Key: t(0), Person: strings.ReplaceAll(t(2), "-", ""), Item: strings.ReplaceAll(t(3), "-", ""), ItemName: t(5), TopName: t(5), Type: typ, Started: at, Ended: at.Add(time.Duration(w) * time.Second), Watched: int(w),
					Client: t(7), Device: t(8), Method: "direct"}
				p.Top = p.Item
				if typ == "episode" { // "Series - s02e05 - Name"
					if l := strings.SplitN(p.ItemName, " - ", 3); len(l) == 3 {
						p.TopName, p.ItemName = l[0], l[2]
					}
					p.Top = ""
				}
				switch how := t(6); {
				case strings.HasPrefix(how, "Transcode"):
					p.Method = "transcode"
					if strings.Contains(how, "v:direct") && strings.Contains(how, "a:direct") {
						p.Method = "remux"
					}
				case strings.HasPrefix(how, "DirectStream"):
					p.Method = "remux"
				}
				if err := m.add(ctx, p); err != nil {
					return err
				}
			}
			if len(rows) < 2000 {
				break
			}
		}
		if m.read > 0 {
			if err := m.done(ctx); err != nil {
				return err
			}
			total += m.stored
		}
	}
	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "; "))
	}
	if total == 0 {
		r.Sum("Nothing new")
	}
	return nil
}
