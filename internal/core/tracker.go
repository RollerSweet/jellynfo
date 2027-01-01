package core

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"

	"jellynfo/internal/jelly"
)

// Stream describes how something was played. It is stored with every play.
type Stream struct {
	Container string `json:"container,omitempty"`
	Video     string `json:"video,omitempty"` // for example "4K HEVC"
	Width     int    `json:"width,omitempty"`
	Height    int    `json:"height,omitempty"`
	HDR       string `json:"hdr,omitempty"`
	Bitrate   int64  `json:"bitrate,omitempty"`
	Audio     string `json:"audio,omitempty"`
	Channels  int    `json:"channels,omitempty"`
	Language  string `json:"language,omitempty"`
	Subtitle  string `json:"subtitle,omitempty"`
	Version   string `json:"version,omitempty"` // of the player
	To        *To    `json:"to,omitempty"`      // what the server converted it into
}

type To struct {
	Container   string  `json:"container,omitempty"`
	Video       string  `json:"video,omitempty"`
	Audio       string  `json:"audio,omitempty"`
	VideoDirect bool    `json:"videoDirect,omitempty"`
	AudioDirect bool    `json:"audioDirect,omitempty"`
	Width       int     `json:"width,omitempty"`
	Height      int     `json:"height,omitempty"`
	Bitrate     int64   `json:"bitrate,omitempty"`
	FPS         float64 `json:"fps,omitempty"`
	Hardware    string  `json:"hardware,omitempty"`
	Done        float64 `json:"done,omitempty"` // how far the conversion is, in percent
}

// Live is one running stream, as the browser sees it.
type Live struct {
	ID       int64    `json:"id"`
	Server   int      `json:"server"`
	Person   int      `json:"person"`
	Item     int64    `json:"item"`
	Title    int64    `json:"title"`
	Kind     string   `json:"kind"`
	Name     string   `json:"name"`
	Top      string   `json:"top"`
	Season   *int     `json:"season"`
	Episode  *int     `json:"episode"`
	Device   int      `json:"device"`
	Started  int64    `json:"started"`
	Watched  int      `json:"watched"`
	Position int      `json:"position"`
	Runtime  int      `json:"runtime"`
	Paused   bool     `json:"paused"`
	Method   string   `json:"method"`
	Reasons  []string `json:"reasons"`
	Away     bool     `json:"away"`
	Again    bool     `json:"again"`
	IP       string   `json:"ip,omitempty"`
	Stream   Stream   `json:"stream"`
	At       int64    `json:"at"` // when this was measured
	Marks    []Mark   `json:"marks,omitempty"`
}

// play is a stream the tracker follows. Its row exists in the database from the
// first moment, so a restart does not lose it.
type play struct {
	Live
	seen    time.Time
	start   time.Time
	moved   time.Time // when the picture last moved
	watched float64
	paused  float64
	still   float64 // counted as watched since then
	idle    float64 // not counted any more, because the player hangs
	far     int     // the furthest point reached, in seconds
	saved   time.Time
	dirty   bool
	before  *closed // set when this play continues an earlier one
}

type closed struct {
	ended           time.Time
	watched, paused int
	position        int
	pct             float32
	marks           []Mark
}

// watch asks one server again and again what is playing.
func (a *App) watch(ctx context.Context, s *Server) {
	slog.Debug("Watching", "server", s.Name)
	for {
		set := a.DB.Settings()
		wait := time.Duration(set.PollIdle) * time.Second
		c, cancel := context.WithTimeout(ctx, 12*time.Second)
		list, err := s.Client.Sessions(c)
		cancel()
		if ctx.Err() != nil {
			s.save(a)
			return
		}
		if err != nil {
			a.lost(ctx, s, err)
		} else {
			a.found(ctx, s)
			if n := a.observe(ctx, s, list, time.Now()); n > 0 {
				wait = time.Duration(set.PollActive) * time.Second
			}
		}
		select {
		case <-ctx.Done():
			s.save(a)
			return
		case <-time.After(wait):
		}
	}
}

func (a *App) lost(ctx context.Context, s *Server, err error) {
	s.mu.Lock()
	s.fails++
	first := s.online && s.fails >= 3
	if first || !s.online {
		s.online, s.failure = false, jelly.Plain(err)
	}
	st := Status{s.ID, s.online, s.failure}
	s.mu.Unlock()
	if first {
		slog.Warn("Server does not answer", "server", s.Name, "error", err)
		a.Bus.Send("server", st)
		a.Alert(Alert{Event: "server.offline", Server: s.ID, Title: s.Name + " does not answer", Text: st.Problem, Data: map[string]any{"server": s.Name}})
	}
}

func (a *App) found(ctx context.Context, s *Server) {
	s.mu.Lock()
	back := !s.online
	s.fails, s.online, s.failure = 0, true, ""
	s.mu.Unlock()
	if back {
		slog.Info("Server is back", "server", s.Name)
		a.Bus.Send("server", Status{s.ID, true, ""})
		a.Alert(Alert{Event: "server.online", Server: s.ID, Title: s.Name + " is back", Data: map[string]any{"server": s.Name}})
	}
}

// restore picks up plays that were running when Jellynfo stopped.
func (s *Server) restore(ctx context.Context, a *App) error {
	rows, err := a.DB.Query(ctx, `
		SELECT p.id, p.person_id, coalesce(p.item_id, 0), coalesce(i.top_id, p.item_id, 0), p.remote_item, u.remote_id, coalesce(d.remote_id, ''), coalesce(p.device_id, 0),
		       p.started_at, p.seen_at, p.watched_s, p.paused_s, p.position_s, p.runtime_s, p.kind, p.item_name, p.top_name, p.method, p.reasons, p.away, p.again, p.ip, p.marks,
		       CASE WHEN p.kind = 'show' THEN i.season_no END, CASE WHEN p.kind = 'show' THEN i.episode_no END
		FROM plays p JOIN people u ON u.id = p.person_id LEFT JOIN devices d ON d.id = p.device_id LEFT JOIN items i ON i.id = p.item_id
		WHERE p.server_id = $1 AND p.ended_at IS NULL`, s.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		p := &play{}
		var item, person, dev string
		var w, z int
		if err := rows.Scan(&p.ID, &p.Person, &p.Item, &p.Title, &item, &person, &dev, &p.Device, &p.start, &p.seen, &w, &z, &p.Position, &p.Runtime, &p.Kind, &p.Name, &p.Top, &p.Method, &p.Reasons, &p.Away, &p.Again, &p.IP, &p.Marks, &p.Season, &p.Episode); err != nil {
			return err
		}
		p.watched, p.paused, p.far, p.Server, p.Started = float64(w), float64(z), p.Position, s.ID, p.start.Unix()
		p.moved = p.seen
		s.live[person+"|"+dev+"|"+item] = p
	}
	return rows.Err()
}

func (s *Server) save(a *App) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.live {
		p.store(ctx, a)
	}
}

func (p *play) pct() float32 {
	if p.Runtime <= 0 {
		return 0
	}
	return min(100, float32(p.far)/float32(p.Runtime)*100)
}

func (p *play) store(ctx context.Context, a *App) {
	_, err := a.DB.Exec(ctx, `UPDATE plays SET seen_at = $2, watched_s = $3, paused_s = $4, position_s = $5, pct = $6, method = $7, reasons = $8, stream = $9, runtime_s = $10, marks = $11 WHERE id = $1`,
		p.ID, p.seen, int(p.watched), int(p.paused), p.far, p.pct(), p.Method, p.Reasons, mustJSON(p.Stream), p.Runtime, p.marksJSON())
	if err != nil {
		slog.Error("Can't save a running play", "error", err)
		return
	}
	p.saved, p.dirty = time.Now(), false
}

// observe compares what plays now with what played a moment ago.
func (a *App) observe(ctx context.Context, s *Server, list []jelly.Session, now time.Time) int {
	set := a.DB.Settings()
	s.mu.Lock()
	defer s.mu.Unlock()
	here := map[string]bool{}
	views := make([]Live, 0, len(list))
	longest := time.Duration(max(set.PollIdle, set.PollActive)*3+5) * time.Second

	for _, x := range list {
		it := x.NowPlayingItem
		if it == nil || it.ID == "" || x.UserID == "" || it.Type == "Trailer" {
			continue
		}
		// An app can send anything here, and it is kept for ever.
		x.UserName, x.DeviceID, x.DeviceName = tidy(x.UserName, 120), tidy(x.DeviceID, 200), tidy(x.DeviceName, 120)
		x.Client, x.ApplicationVersion = tidy(x.Client, 80), tidy(x.ApplicationVersion, 40)
		key := x.UserID + "|" + x.DeviceID + "|" + it.ID
		if here[key] {
			continue
		}
		p := s.live[key]
		if p == nil {
			var err error
			if p, err = a.begin(ctx, s, x, now); err != nil {
				slog.Error("Can't record a play", "error", err)
				continue
			}
			if p == nil { // this person or library is not tracked
				continue
			}
			s.live[key] = p
		} else {
			// Time only counts while the picture moves. A long silence, such as a
			// sleeping computer, is not counted at all.
			gap := now.Sub(p.seen)
			if gap > longest {
				p.mark(p.seen, false, false)
				gap = 0
			}
			p.count(now, gap.Seconds())
		}
		here[key] = true
		p.seen = now
		if p.Paused != x.PlayState.IsPaused {
			p.Paused, p.dirty, p.moved, p.still = x.PlayState.IsPaused, true, now, 0
		}
		if t := it.RunTimeTicks; t > 0 {
			p.Runtime = jelly.Seconds(t)
		}
		before := p.Position
		if pos := jelly.Seconds(x.PlayState.PositionTicks); pos > 0 {
			p.move(pos, now)
		}
		p.note(now, p.Position != before)
		m, why, st := describe(x)
		if st.To == nil && p.Stream.To != nil && x.PlayState.PlayMethod != "DirectPlay" {
			// The server is done converting and says nothing about it any more.
			m, why, st.To = p.Method, p.Reasons, p.Stream.To
		}
		if m != p.Method {
			p.dirty = true
		}
		if len(why) == 0 && m == p.Method {
			why = p.Reasons
		}
		p.Method, p.Reasons, p.Stream = m, why, st
		if p.dirty || now.Sub(p.saved) > 30*time.Second {
			p.store(ctx, a)
		}
		v := p.Live
		v.Watched, v.At = int(p.watched), now.Unix()
		views = append(views, v)
	}
	for key, p := range s.live {
		if !here[key] {
			delete(s.live, key)
			a.finish(ctx, s, p)
		}
	}
	changed := len(views) != len(s.views) || len(views) > 0
	s.views, s.checked = views, now
	if changed {
		a.Bus.Send("live", nil)
	}
	return len(views)
}

// hung is how long the picture may stand still in an app that says it plays.
// Some players stay like that for hours after the end. Apps tell where they are
// every few seconds, and the server gives up on them after five minutes.
const hung = 5 * time.Minute

// count adds the time since the last look.
func (p *play) count(now time.Time, sec float64) {
	switch {
	case p.Paused:
		p.paused += sec
	case p.Position > 0 && now.Sub(p.moved) > hung:
		p.watched, p.idle, p.still = p.watched-p.still, p.idle+p.still+sec, 0
	default:
		p.watched, p.still = p.watched+sec, p.still+sec
	}
}

// move notes where the picture is. If the player hung before, that was a pause.
func (p *play) move(pos int, now time.Time) {
	if pos != p.Position {
		p.moved, p.still = now, 0
		p.paused, p.idle = p.paused+p.idle, 0
	}
	p.Position, p.far = pos, max(p.far, pos)
}

// end is when a play was over: when it stopped, or when the player hung.
func (p *play) end() time.Time {
	if p.idle > 0 {
		return p.moved
	}
	return p.seen
}

// Live lists every running stream.
func (a *App) Live() []Live {
	l := []Live{}
	for _, s := range a.Servers() {
		s.mu.Lock()
		l = append(l, s.views...)
		s.mu.Unlock()
	}
	return l
}

// begin records a new play, or continues one that stopped a short while ago.
func (a *App) begin(ctx context.Context, s *Server, x jelly.Session, now time.Time) (*play, error) {
	set := a.DB.Settings()
	it := x.NowPlayingItem
	person, tracked, err := a.person(ctx, s.ID, x.UserID, x.UserName)
	if err != nil || !tracked {
		return nil, err
	}
	p := &play{start: now, seen: now, moved: now}
	p.Server, p.Person, p.Started, p.Paused = s.ID, person, now.Unix(), x.PlayState.IsPaused
	p.Kind = kindOf(it.Type)
	p.Name, p.Top, p.Season, p.Episode = it.Name, it.Name, it.ParentIndexNumber, it.IndexNumber
	switch p.Kind {
	case "show":
		p.Top = first(it.SeriesName, it.Name)
	case "music":
		p.Top = first(it.Album, it.Name)
		p.Season, p.Episode = nil, nil
	default:
		p.Season, p.Episode = nil, nil
	}
	p.Runtime, p.Position = jelly.Seconds(it.RunTimeTicks), jelly.Seconds(x.PlayState.PositionTicks)
	p.far = p.Position
	p.Method, p.Reasons, p.Stream = describe(x)
	p.IP = cleanIP(x.RemoteEndPoint)
	p.Away = a.away(p.IP)

	item, ok, err := a.item(ctx, s, it.ID)
	if err != nil {
		slog.Debug("Title is not in the library yet", "error", err)
	}
	if !ok {
		return nil, nil
	}
	p.Item, p.Title = item.id, item.top
	if item.top == 0 {
		p.Title = item.id
	}
	if p.Device, err = a.device(ctx, s.ID, x.DeviceID, x.DeviceName, x.Client, x.ApplicationVersion); err != nil {
		return nil, err
	}

	// The same person resumes the same thing: one play, not two.
	if set.MergeHours > 0 {
		b := &closed{}
		var started time.Time
		err := a.DB.QueryRow(ctx, `
			SELECT id, started_at, ended_at, watched_s, paused_s, position_s, pct, again, marks FROM plays
			WHERE server_id = $1 AND person_id = $2 AND remote_item = $3 AND ended_at > $4 AND NOT finished AND source = 'live'
			ORDER BY ended_at DESC LIMIT 1`, s.ID, person, it.ID, now.Add(-time.Duration(set.MergeHours*float64(time.Hour)))).
			Scan(&p.ID, &started, &b.ended, &b.watched, &b.paused, &b.position, &b.pct, &p.Again, &b.marks)
		if err == nil {
			p.start, p.Started, p.before = started, started.Unix(), b
			p.watched, p.far = float64(b.watched), max(p.far, b.position)
			p.paused = float64(b.paused) + now.Sub(b.ended).Seconds()
			_, err = a.DB.Exec(ctx, `UPDATE plays SET ended_at = NULL, seen_at = $2, device_id = $3, ip = $4, away = $5 WHERE id = $1`, p.ID, now, nz(p.Device), p.IP, p.Away)
			p.Marks = slices.Clip(b.marks)
			p.note(now, true)
			p.dirty = true
			return p, err
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
	}
	err = a.DB.QueryRow(ctx, `
		INSERT INTO plays (server_id, person_id, item_id, device_id, remote_item, item_name, top_name, kind, started_at, seen_at, runtime_s, position_s, pct, method, reasons, ip, away, stream, again)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $9, $10, $11, $12, $13, $14, $15, $16, $17,
			EXISTS (SELECT 1 FROM plays WHERE person_id = $2 AND item_id = $3 AND finished) OR
			EXISTS (SELECT 1 FROM item_state WHERE person_id = $2 AND item_id = $3 AND played AND position_s = 0))
		RETURNING id, again`,
		s.ID, person, nz64(p.Item), nz(p.Device), it.ID, p.Name, p.Top, p.Kind, now, p.Runtime, p.Position, p.pct(), p.Method, p.Reasons, p.IP, p.Away, mustJSON(p.Stream)).
		Scan(&p.ID, &p.Again)
	if err != nil {
		return nil, err
	}
	p.saved = now
	a.playAlert("playback.started", s, p)
	if p.Method == "transcode" {
		a.playAlert("playback.transcoding", s, p)
	}
	return p, nil
}

// finish closes a play that is no longer in the server's list.
func (a *App) finish(ctx context.Context, s *Server, p *play) {
	set := a.DB.Settings()
	extra := p.watched
	if p.before != nil {
		extra -= float64(p.before.watched)
	}
	if extra < float64(set.MinSeconds) {
		// Too short to keep. A play that was continued goes back to how it was.
		var err error
		if b := p.before; b != nil {
			_, err = a.DB.Exec(ctx, `UPDATE plays SET ended_at = $2, watched_s = $3, paused_s = $4, position_s = $5, pct = $6, marks = $7 WHERE id = $1`, p.ID, b.ended, b.watched, b.paused, b.position, b.pct, marksJSON(b.marks))
		} else {
			_, err = a.DB.Exec(ctx, `DELETE FROM plays WHERE id = $1`, p.ID)
		}
		if err != nil {
			slog.Error("Can't drop a short play", "error", err)
		}
		a.Bus.Send("live", nil)
		return
	}
	done := p.pct() >= float32(set.FinishedPct)
	p.stop(p.end())
	_, err := a.DB.Exec(ctx, `UPDATE plays SET ended_at = $2, seen_at = $2, watched_s = $3, paused_s = $4, position_s = $5, pct = $6, finished = $7, method = $8, reasons = $9, stream = $10, runtime_s = $11, marks = $12 WHERE id = $1`,
		p.ID, p.end(), int(p.watched), int(p.paused), p.far, p.pct(), done, p.Method, p.Reasons, mustJSON(p.Stream), p.Runtime, p.marksJSON())
	if err != nil {
		slog.Error("Can't save a finished play", "error", err)
		return
	}
	if p.Item != 0 {
		// The same as the media server does, so "seen by" is right without a sync.
		if _, err := a.DB.Exec(ctx, `
			INSERT INTO item_state (person_id, item_id, played, play_count, last_at, position_s) VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (person_id, item_id) DO UPDATE SET played = item_state.played OR excluded.played, play_count = item_state.play_count + excluded.play_count,
				last_at = excluded.last_at, position_s = excluded.position_s`,
			p.Person, p.Item, done, b2i(done), p.end(), map[bool]int{true: 0, false: p.Position}[done]); err != nil {
			slog.Error("Can't update what a person has seen", "error", err)
		}
	}
	a.Bus.Send("play", p.ID)
	a.playAlert("playback.ended", s, p)
	if !done && p.Kind != "music" {
		a.playAlert("playback.unfinished", s, p)
	}
}

/* ---------- people, devices and titles a stream refers to ---------- */

func (a *App) person(ctx context.Context, server int, remote, name string) (id int, tracked bool, err error) {
	err = a.DB.QueryRow(ctx, `SELECT id, tracked FROM people WHERE server_id = $1 AND remote_id = $2`, server, remote).Scan(&id, &tracked)
	if errors.Is(err, pgx.ErrNoRows) {
		err = a.DB.QueryRow(ctx, `INSERT INTO people (server_id, remote_id, name) VALUES ($1, $2, $3)
			ON CONFLICT (server_id, remote_id) DO UPDATE SET name = excluded.name RETURNING id, tracked`, server, remote, first(name, "Unknown")).Scan(&id, &tracked)
		a.Changed()
	}
	return
}

func (a *App) device(ctx context.Context, server int, remote, name, client, version string) (int, error) {
	if remote == "" {
		remote = name
	}
	if remote == "" && client == "" {
		return 0, nil
	}
	var id int
	err := a.DB.QueryRow(ctx, `
		INSERT INTO devices (server_id, remote_id, name, client, version, shape) VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (server_id, remote_id, client) DO UPDATE SET name = CASE WHEN excluded.name <> '' THEN excluded.name ELSE devices.name END,
			version = CASE WHEN excluded.version <> '' THEN excluded.version ELSE devices.version END
		RETURNING id`, server, remote, first(name, client), client, version, shapeOf(name, client)).Scan(&id)
	return id, err
}

type itemRef struct{ id, top int64 }

// item finds a title by its id on the server. A title that was added a minute
// ago is fetched first. The answer is false when its library is not tracked.
func (a *App) item(ctx context.Context, s *Server, remote string) (itemRef, bool, error) {
	find := func() (r itemRef, ok bool, err error) {
		err = a.DB.QueryRow(ctx, `SELECT i.id, coalesce(i.top_id, i.id), coalesce(l.tracked, true) FROM items i LEFT JOIN libraries l ON l.id = i.library_id WHERE i.server_id = $1 AND i.remote_id = $2`, s.ID, remote).Scan(&r.id, &r.top, &ok)
		return
	}
	r, ok, err := find()
	if !errors.Is(err, pgx.ErrNoRows) {
		return r, ok, err
	}
	if err := a.FetchItem(ctx, s, remote); err != nil {
		return itemRef{}, true, err
	}
	r, ok, err = find()
	if errors.Is(err, pgx.ErrNoRows) {
		return itemRef{}, true, nil
	}
	return r, ok, err
}

/* ---------- reading a session ---------- */

func describe(x jelly.Session) (method string, reasons []string, st Stream) {
	it, t := x.NowPlayingItem, x.TranscodingInfo
	reasons = []string{}
	st.Version = x.ApplicationVersion
	st.Container = strings.Split(it.Container, ",")[0]
	pick := func(idx *int, typ string) *jelly.Stream {
		var best *jelly.Stream
		for i := range it.MediaStreams {
			m := &it.MediaStreams[i]
			if m.Type != typ {
				continue
			}
			if idx != nil && m.Index == *idx {
				return m
			}
			if best == nil || (m.IsDefault && !best.IsDefault) {
				best = m
			}
		}
		return best
	}
	if v := pick(nil, "Video"); v != nil {
		st.Width, st.Height, st.Bitrate = v.Width, v.Height, v.BitRate
		st.HDR = hdrOf(*v)
		st.Video = strings.TrimSpace(sizeName(v.Width, v.Height) + " " + codecName(v.Codec))
	}
	if au := pick(x.PlayState.AudioStreamIndex, "Audio"); au != nil {
		st.Audio, st.Channels, st.Language = codecName(au.Codec), au.Channels, au.Language
		if st.Bitrate == 0 {
			st.Bitrate = au.BitRate
		}
	}
	if i := x.PlayState.SubtitleStreamIndex; i != nil && *i >= 0 {
		if su := pick(i, "Subtitle"); su != nil && su.Index == *i {
			st.Subtitle = first(su.DisplayTitle, su.Language, "On")
		}
	}
	switch x.PlayState.PlayMethod {
	case "Transcode":
		method = "transcode"
	case "DirectStream":
		method = "remux"
	default:
		method = "direct"
	}
	if t != nil && x.PlayState.PlayMethod != "DirectPlay" {
		if t.IsVideoDirect && t.IsAudioDirect {
			method = "remux"
		} else {
			method = "transcode"
		}
		if t.TranscodeReasons != nil {
			reasons = append(reasons, t.TranscodeReasons...)
		}
		st.To = &To{Container: t.Container, Video: strings.TrimSpace(sizeName(t.Width, t.Height) + " " + codecName(t.VideoCodec)), Audio: codecName(t.AudioCodec), VideoDirect: t.IsVideoDirect, AudioDirect: t.IsAudioDirect,
			Width: t.Width, Height: t.Height, Bitrate: t.Bitrate, FPS: t.Framerate, Done: t.CompletionPercentage}
		if h := t.HardwareAccelerationType; h != "" && !strings.EqualFold(h, "none") {
			st.To.Hardware = h
		}
	}
	return
}

func kindOf(typ string) string {
	switch typ {
	case "Movie":
		return "movie"
	case "Series", "Season", "Episode":
		return "show"
	case "MusicAlbum", "Audio":
		return "music"
	}
	return "other"
}

// sizeName is the everyday name of a picture size. Wide films are less tall
// than their name suggests, so the width decides too.
func sizeName(w, h int) string {
	switch {
	case w == 0 && h == 0:
		return ""
	case w > 4200 || h > 2300:
		return "8K"
	case w > 2600 || h > 1500:
		return "4K"
	case w > 1980 || h > 1100:
		return "1440p"
	case w > 1300 || h > 780:
		return "1080p"
	case w > 1000 || h > 580:
		return "720p"
	}
	return "SD"
}

func codecName(c string) string {
	switch strings.ToLower(c) {
	case "":
		return ""
	case "h264", "avc":
		return "H.264"
	case "hevc", "h265":
		return "HEVC"
	case "mpeg2video":
		return "MPEG-2"
	case "mpeg4", "msmpeg4v3", "msmpeg4":
		return "MPEG-4"
	case "vc1":
		return "VC-1"
	case "av1":
		return "AV1"
	case "ac3":
		return "Dolby Digital"
	case "eac3":
		return "Dolby Digital+"
	case "truehd":
		return "TrueHD"
	case "dts", "dca":
		return "DTS"
	case "opus":
		return "Opus"
	case "vorbis":
		return "Vorbis"
	}
	return strings.ToUpper(c)
}

func hdrOf(v jelly.Stream) string {
	switch t := v.VideoRangeType; {
	case t == "" || t == "SDR" || t == "Unknown":
		if v.VideoRange == "HDR" {
			return "HDR"
		}
		return ""
	case strings.HasPrefix(t, "DOVI") || strings.Contains(t, "DolbyVision"):
		return "Dolby Vision"
	case strings.HasPrefix(t, "HDR10Plus"):
		return "HDR10+"
	default:
		return t
	}
}

func shapeOf(name, client string) string {
	s := strings.ToLower(name + " " + client)
	has := func(w ...string) bool {
		for _, x := range w {
			if strings.Contains(s, x) {
				return true
			}
		}
		return false
	}
	switch {
	case has("finamp", "symfonium", "sonos", "speaker", "feishin", "music", "homepod"):
		return "speaker"
	case has("tv", "webos", "tizen", "roku", "kodi", "shield", "chromecast", "cast", "projector", "xbox", "playstation", "libreelec", "vidaa"):
		return "tv"
	case has("ipad", "tablet", "tab "):
		return "tablet"
	case has("iphone", "android", "pixel", "phone", "mobile", "swiftfin", "galaxy", "findroid", "streamyfin"):
		return "phone"
	case has("web", "chrome", "firefox", "edge", "safari", "opera", "media player", "mpv", "desktop", "windows", "mac", "linux", "laptop"):
		return "laptop"
	}
	return "tv"
}

// cleanIP drops the port and the IPv6 form of an IPv4 address.
func cleanIP(s string) string {
	s = strings.TrimSpace(s)
	if ap, err := netip.ParseAddrPort(s); err == nil {
		return ap.Addr().Unmap().WithZone("").String()
	}
	if ad, err := netip.ParseAddr(strings.Trim(s, "[]")); err == nil {
		return ad.Unmap().WithZone("").String()
	}
	return ""
}

// tidy keeps a name short, and leaves out characters that can't be seen.
func tidy(s string, most int) string {
	s = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s))
	if r := []rune(s); len(r) > most {
		return strings.TrimSpace(string(r[:most]))
	}
	return s
}

func first(s ...string) string {
	for _, x := range s {
		if x != "" {
			return x
		}
	}
	return ""
}

func nz(n int) *int {
	if n == 0 {
		return nil
	}
	return &n
}

func nz64(n int64) *int64 {
	if n == 0 {
		return nil
	}
	return &n
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// EpisodeCode is the usual short form, S2 E5.
func EpisodeCode(season, episode *int) string {
	switch {
	case season != nil && episode != nil:
		return fmt.Sprintf("S%d E%d", *season, *episode)
	case episode != nil:
		return fmt.Sprintf("E%d", *episode)
	}
	return ""
}
