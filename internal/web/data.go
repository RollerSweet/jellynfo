package web

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"jellynfo/internal/config"
	"jellynfo/internal/core"
	"jellynfo/internal/jelly"
)

// The browser gets the history once, as columns of numbers, and does the
// counting itself. That is why every filter reacts at once. A year of plays is
// one file that the browser keeps until something in that year changes.

func itoa(n int) string { return strconv.Itoa(n) }

const playColumns = `json_build_object(
	'id', coalesce(json_agg(q.id), '[]'), 's', coalesce(json_agg(q.s), '[]'), 'e', coalesce(json_agg(q.e), '[]'), 'w', coalesce(json_agg(q.w), '[]'),
	't', coalesce(json_agg(q.t), '[]'), 'i', coalesce(json_agg(q.i), '[]'), 'p', coalesce(json_agg(q.person_id), '[]'), 'd', coalesce(json_agg(q.d), '[]'),
	'm', coalesce(json_agg(q.m), '[]'), 'c', coalesce(json_agg(q.c), '[]'), 'f', coalesce(json_agg(q.f), '[]'), 'k', coalesce(json_agg(q.k), '[]'),
	'why', coalesce(json_object_agg(q.id, q.why) FILTER (WHERE q.why <> ''), '{}'),
	'lost', coalesce(json_object_agg(q.id, json_build_array(q.top_name, q.item_name)) FILTER (WHERE q.t = 0), '{}'),
	'eps', coalesce(json_object_agg(q.i, json_build_array(q.sn, q.en, q.name)) FILTER (WHERE q.i > 0 AND q.nth = 1), '{}'))`

// One row per play. kind and method become small numbers, flags share one number.
const playRows = `SELECT p.id, extract(epoch FROM p.started_at)::bigint AS s, greatest(0, extract(epoch FROM p.ended_at - p.started_at))::int AS e, p.watched_s AS w,
	coalesce(i.top_id, p.item_id, 0) AS t, CASE WHEN i.top_id <> i.id THEN i.id ELSE 0 END AS i, p.person_id, coalesce(p.device_id, 0) AS d,
	CASE p.method WHEN 'direct' THEN 0 WHEN 'remux' THEN 1 ELSE 2 END AS m, round(p.pct)::int AS c, p.finished::int + p.again::int * 2 + p.away::int * 4 + (p.runtime_s = 0 AND NOT p.finished)::int * 8 AS f,
	CASE p.kind WHEN 'movie' THEN 0 WHEN 'show' THEN 1 WHEN 'music' THEN 2 ELSE 3 END AS k,
	array_to_string(p.reasons, '|') AS why, p.top_name, p.item_name, i.season_no AS sn, i.episode_no AS en, i.name,
	row_number() OVER (PARTITION BY p.item_id) AS nth
	FROM plays p JOIN people u ON u.id = p.person_id LEFT JOIN items i ON i.id = p.item_id LEFT JOIN libraries l ON l.id = i.library_id
	WHERE p.ended_at IS NOT NULL AND u.tracked AND coalesce(l.tracked, true) AND ($1 = 0 OR p.person_id = $1)`

const titleSQL = `
WITH t AS (
	SELECT i.id, i.kind, i.type, i.name, i.by_name, i.year, i.library_id, i.image_tag, i.genres, i.score, i.removed_at, i.server_id, i.runtime_s, i.size_bytes, i.added_at, i.width, i.height, i.video, i.audio, i.hdr, i.premiered
	FROM items i LEFT JOIN libraries l ON l.id = i.library_id
	WHERE i.type IN ('movie', 'series', 'album', 'video', 'book', 'channel') AND coalesce(l.tracked, true)
	   OR (i.type IN ('track', 'episode') AND i.top_id = i.id)
), f AS (
	SELECT top_id, count(*) AS files, count(DISTINCT season_no) FILTER (WHERE season_no > 0) AS seasons, sum(size_bytes) AS size, avg(nullif(runtime_s, 0))::int AS runtime, max(added_at) AS newest, min(added_at) AS first,
		mode() WITHIN GROUP (ORDER BY picture(width, height)) FILTER (WHERE width > 0) AS pic, mode() WITHIN GROUP (ORDER BY video) FILTER (WHERE video <> '') AS video,
		mode() WITHIN GROUP (ORDER BY audio) FILTER (WHERE audio <> '') AS audio, mode() WITHIN GROUP (ORDER BY hdr) FILTER (WHERE width > 0) AS hdr, sum(runtime_s) AS total
	FROM items WHERE type IN ('episode', 'track') AND removed_at IS NULL AND top_id <> id GROUP BY top_id
), g AS (SELECT array_agg(DISTINCT x ORDER BY x) AS names FROM t, unnest(t.genres) x)
SELECT json_build_object('genres', coalesce((SELECT names FROM g), '{}'),
	'id', coalesce(json_agg(q.id), '[]'), 'k', coalesce(json_agg(q.k), '[]'), 'n', coalesce(json_agg(q.name), '[]'), 'by', coalesce(json_agg(q.by_name), '[]'), 'y', coalesce(json_agg(q.year), '[]'),
	'l', coalesce(json_agg(q.l), '[]'), 'z', coalesce(json_agg(q.z), '[]'), 'a', coalesce(json_agg(q.a), '[]'), 'na', coalesce(json_agg(q.na), '[]'), 'lib', coalesce(json_agg(q.lib), '[]'),
	'img', coalesce(json_agg(q.img), '[]'), 'g', coalesce(json_agg(q.g), '[]'), 'q', coalesce(json_agg(q.q), '[]'), 'vc', coalesce(json_agg(q.vc), '[]'), 'h', coalesce(json_agg(q.h), '[]'),
	'f', coalesce(json_agg(q.f), '[]'), 'sn', coalesce(json_agg(q.sn), '[]'), 'sc', coalesce(json_agg(q.sc), '[]'), 'rm', coalesce(json_agg(q.rm), '[]'), 'sv', coalesce(json_agg(q.server_id), '[]'))
FROM (
	SELECT t.id, CASE t.kind WHEN 'movie' THEN 0 WHEN 'show' THEN 1 WHEN 'music' THEN 2 ELSE 3 END AS k, t.name, t.by_name, t.year,
		CASE WHEN t.type = 'series' THEN coalesce(f.runtime, t.runtime_s, 0) WHEN t.type = 'album' THEN coalesce(f.total, t.runtime_s, 0) ELSE t.runtime_s END AS l,
		coalesce(f.size, t.size_bytes) AS z, coalesce(extract(epoch FROM least(t.added_at, f.first)), 0)::bigint AS a, coalesce(extract(epoch FROM coalesce(f.newest, t.added_at)), 0)::bigint AS na,
		coalesce(t.library_id, 0) AS lib, left(t.image_tag, 8) AS img, (SELECT coalesce(array_agg(array_position(g.names, x) - 1), '{}') FROM g, unnest(t.genres) x) AS g,
		CASE WHEN t.kind = 'music' THEN coalesce(f.audio, t.audio) ELSE coalesce(f.pic, picture(t.width, t.height)) END AS q,
		coalesce(f.video, t.video) AS vc, coalesce(f.hdr, t.hdr) AS h, coalesce(f.files, CASE WHEN t.type IN ('series', 'album') THEN 0 ELSE 1 END) AS f, coalesce(f.seasons, 0) AS sn,
		round(coalesce(t.score, 0)::numeric, 1) AS sc, coalesce(extract(epoch FROM t.removed_at), 0)::bigint AS rm, t.server_id
	FROM t LEFT JOIN f ON f.top_id = t.id ORDER BY t.id) q`

const stateSQL = `
SELECT json_build_object('p', coalesce(json_agg(q.p), '[]'), 't', coalesce(json_agg(q.t), '[]'), 'n', coalesce(json_agg(q.n), '[]'), 'c', coalesce(json_agg(q.c), '[]'), 'l', coalesce(json_agg(q.l), '[]'), 'f', coalesce(json_agg(q.f), '[]'), 'r', coalesce(json_agg(q.r), '[]'))
FROM (SELECT s.person_id AS p, coalesce(i.top_id, i.id) AS t, count(*) FILTER (WHERE s.played AND i.type NOT IN ('series', 'album')) AS n, sum(s.play_count) AS c, coalesce(max(extract(epoch FROM s.last_at)), 0)::bigint AS l, bool_or(s.favorite)::int AS f,
		coalesce(max(CASE WHEN s.position_s > 0 AND i.runtime_s > 0 THEN round(s.position_s * 100.0 / i.runtime_s) END), 0) AS r
	FROM item_state s JOIN items i ON i.id = s.item_id JOIN people u ON u.id = s.person_id LEFT JOIN libraries l ON l.id = i.library_id
	WHERE u.tracked AND coalesce(l.tracked, true) AND ($1 = 0 OR s.person_id = $1) GROUP BY 1, 2) q`

// pack sends prepared data, compressed once and then kept.
func (s *Server) pack(w http.ResponseWriter, r *http.Request, key string, make func(ctx context.Context) (json.RawMessage, error)) {
	gz := s.cache.get(key)
	if gz == nil {
		var err error
		if gz, err = s.prepare(r.Context(), key, make); err != nil {
			s.problem(w, r, err)
			return
		}
	}
	h := w.Header()
	h.Set("Content-Type", "application/json")
	if r.URL.Query().Get("v") != "" {
		h.Set("Cache-Control", "private, max-age=31536000, immutable")
	}
	h.Set("Vary", "Accept-Encoding, Cookie")
	if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		z, err := gzip.NewReader(bytes.NewReader(gz))
		if err != nil {
			s.problem(w, r, err)
			return
		}
		io.Copy(w, z)
		return
	}
	h.Set("Content-Encoding", "gzip")
	h.Set("Content-Length", itoa(len(gz)))
	w.Write(gz)
}

// prepare makes the data once, however many browsers ask at the same moment.
func (s *Server) prepare(ctx context.Context, key string, make func(ctx context.Context) (json.RawMessage, error)) ([]byte, error) {
	leave, err := s.packing.enter(ctx, key)
	if err != nil {
		return nil, err
	}
	defer leave()
	if gz := s.cache.get(key); gz != nil {
		return gz, nil
	}
	b, err := make(ctx)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	z, _ := gzip.NewWriterLevel(&buf, 6)
	z.Write(b)
	z.Close()
	s.cache.put(key, buf.Bytes())
	return buf.Bytes(), nil
}

func (s *Server) titles(w http.ResponseWriter, r *http.Request) {
	v := s.versions(r.Context(), who(r).Scope())
	s.pack(w, r, "titles|"+v.library, func(ctx context.Context) (json.RawMessage, error) { return s.DB.JSON(ctx, titleSQL) })
}

func (s *Server) states(w http.ResponseWriter, r *http.Request) {
	sc := who(r).Scope()
	v := s.versions(r.Context(), sc)
	s.pack(w, r, fmt.Sprintf("states|%d|%s", sc, v.States), func(ctx context.Context) (json.RawMessage, error) { return s.DB.JSON(ctx, stateSQL, sc) })
}

func (s *Server) plays(w http.ResponseWriter, r *http.Request) {
	y, sc := id(r, "year"), who(r).Scope()
	if y < 1970 || y > 2200 {
		fail(w, http.StatusBadRequest, "This is not a year")
		return
	}
	v := s.versions(r.Context(), sc)
	s.pack(w, r, fmt.Sprintf("plays|%d|%d|%s", sc, y, v.Years[itoa(y)]), func(ctx context.Context) (json.RawMessage, error) {
		return s.DB.JSON(ctx, `SELECT `+playColumns+` FROM (`+playRows+` AND p.started_at >= make_timestamptz($2, 1, 1, 0, 0, 0, 'UTC') AND p.started_at < make_timestamptz($2 + 1, 1, 1, 0, 0, 0, 'UTC') ORDER BY p.started_at) q`, sc, y)
	})
}

// Versions change exactly when the data behind them changes. They are scrambled,
// so that they don't tell a viewer how much others have watched.
type versions struct {
	Titles  string            `json:"titles"`
	States  string            `json:"states"`
	Years   map[string]string `json:"years"`
	library string            // the same for everyone
}

func (s *Server) versions(ctx context.Context, scope int) versions {
	v := versions{Years: map[string]string{}}
	mix := func(what, x string) string {
		return base64.RawURLEncoding.EncodeToString(s.Vault.MAC("version", what+"|"+itoa(scope)+"|"+x)[:12])
	}
	s.DB.QueryRow(ctx, `SELECT count(*) || '.' || coalesce(max(rev), 0) || '.' || (SELECT count(*) FILTER (WHERE tracked) || '.' || count(*) FROM libraries) FROM items`).Scan(&v.Titles)
	s.DB.QueryRow(ctx, `SELECT count(*) || '.' || coalesce(sum(play_count), 0) || '.' || coalesce(sum(position_s), 0) || '.' || count(*) FILTER (WHERE played) || '.' || count(*) FILTER (WHERE favorite) || '.' || coalesce(extract(epoch FROM max(last_at))::bigint, 0) || '.' || $1::int
		FROM item_state s JOIN people u ON u.id = s.person_id WHERE u.tracked AND ($1 = 0 OR person_id = $1)`, scope).Scan(&v.States)
	rows, err := s.DB.Query(ctx, `SELECT extract(year FROM p.started_at AT TIME ZONE 'UTC')::int::text, count(*) || '.' || max(p.rev) || '.' || $1::int || '.' || (SELECT count(*) FILTER (WHERE tracked) FROM libraries) FROM plays p JOIN people u ON u.id = p.person_id
		WHERE p.ended_at IS NOT NULL AND u.tracked AND ($1 = 0 OR p.person_id = $1) GROUP BY 1`, scope)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var y, x string
			if rows.Scan(&y, &x) == nil {
				v.Years[y] = mix("plays"+y, x+"."+v.Titles[strings.LastIndexByte(v.Titles, '.')+1:])
			}
		}
	}
	v.library, v.Titles, v.States = v.Titles, mix("titles", v.Titles), mix("states", v.States)
	return v
}

// me is everything the app needs before it can draw a page.
func (s *Server) me(r *http.Request) (any, error) {
	ctx, x := r.Context(), who(r)
	sc := x.Scope()
	set := s.DB.Settings()
	var prefs json.RawMessage
	if err := s.DB.QueryRow(ctx, `SELECT prefs FROM accounts WHERE id = $1`, x.ID).Scan(&prefs); err != nil {
		return nil, err
	}
	people, err := s.DB.List(ctx, `SELECT id, server_id AS server, name, left(image_tag, 8) AS img, is_admin AS admin, tracked, removed_at IS NOT NULL AS removed, coalesce(extract(epoch FROM last_seen_at), 0)::bigint AS seen FROM people WHERE ($1 = 0 OR id = $1) AND ($2 OR tracked) ORDER BY id`, sc, x.Admin())
	if err != nil {
		return nil, err
	}
	libs, err := s.DB.List(ctx, `SELECT id, server_id AS server, name, kind, tracked, removed_at IS NOT NULL AS removed FROM libraries WHERE $1 OR tracked ORDER BY id`, x.Admin())
	if err != nil {
		return nil, err
	}
	devs, err := s.DB.List(ctx, `SELECT d.id, coalesce(nullif(d.own_name, ''), d.name) AS name, d.client, d.shape FROM devices d WHERE $2 OR d.id IN (SELECT p.device_id FROM plays p JOIN people u ON u.id = p.person_id WHERE u.tracked AND ($1 = 0 OR p.person_id = $1)) ORDER BY d.id`, sc, x.Admin())
	if err != nil {
		return nil, err
	}
	servers := []map[string]any{}
	for _, v := range s.App.Servers() {
		st := v.Status()
		m := map[string]any{"id": v.ID, "name": v.Name, "kind": v.Kind, "version": v.Version, "url": v.PublicURL, "online": st.Online}
		if x.Admin() {
			m["problem"] = st.Problem
		}
		servers = append(servers, m)
	}
	return map[string]any{
		"account":  map[string]any{"id": x.ID, "name": x.Name, "admin": x.Admin(), "all": sc == 0, "person": x.Person, "local": x.Local, "totp": x.TOTP, "prefs": prefs},
		"settings": map[string]any{"setUp": set.SetUp, "timeZone": set.TimeZone, "dayStart": set.DayStart, "weekStart": set.WeekStart, "weekend": set.Weekend, "clock24": set.Clock24, "finishedPct": set.FinishedPct, "minSeconds": set.MinSeconds, "mergeHours": set.MergeHours},
		"people":   people, "libraries": libs, "devices": devs, "servers": servers,
		"versions": s.versions(ctx, sc), "epoch": s.App.Epoch(), "live": s.liveFor(x), "now": time.Now().Unix(), "version": config.Version,
	}, nil
}

func (s *Server) liveFor(x Who) []core.Live {
	out, sc := []core.Live{}, x.Scope()
	for _, l := range s.App.Live() {
		if sc != 0 && l.Person != sc {
			continue
		}
		if !x.Admin() {
			l.IP = ""
		}
		out = append(out, l)
	}
	return out
}

/* ---------- live updates ---------- */

func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	x := who(r)
	if !s.open.enter("events:"+x.handle(), 40) {
		fail(w, errMany.status, errMany.msg, errMany.code)
		return
	}
	defer s.open.leave("events:" + x.handle())
	rc := http.NewResponseController(w)
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Accel-Buffering", "no") // for nginx
	rc.SetWriteDeadline(time.Time{})
	in := s.App.Bus.Join()
	defer s.App.Bus.Leave(in)
	send := func(name string, v any) bool {
		b, _ := json.Marshal(v)
		rc.SetWriteDeadline(time.Now().Add(15 * time.Second))
		if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", name, b); err != nil {
			return false
		}
		return rc.Flush() == nil
	}
	now := s.liveFor(x)
	if !send("live", now) {
		return
	}
	shown := len(now)
	beat := time.NewTicker(25 * time.Second)
	defer beat.Stop()
	check := time.Now()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-beat.C:
			// A long connection must end when the account loses its access.
			if time.Since(check) > time.Minute {
				check = time.Now()
				if y, ok := s.whois(nil, r); !ok || y.Role != x.Role || y.Scope() != x.Scope() {
					send("signin", nil)
					return
				}
			}
			if !send("beat", time.Now().Unix()) {
				return
			}
		case e := <-in:
			var ok = true
			switch e.Name {
			case "live":
				// Someone who only sees their own plays must not notice either that
				// others are watching.
				if now := s.liveFor(x); len(now) > 0 || shown > 0 || x.Scope() == 0 {
					shown, ok = len(now), send("live", now)
				}
			case "play":
				if b := s.onePlay(r.Context(), x.Scope(), e.Data.(int64)); b != nil {
					ok = send("play", b)
				}
			case "task":
				if x.Admin() {
					ok = send("task", e.Data)
				}
			case "server":
				d := e.Data.(core.Status)
				if !x.Admin() {
					d.Problem = ""
				}
				ok = send("server", d)
			default:
				ok = send(e.Name, e.Data)
			}
			if !ok {
				return
			}
		}
	}
}

func (s *Server) onePlay(ctx context.Context, scope int, play int64) json.RawMessage {
	b, err := s.DB.JSON(ctx, `SELECT CASE WHEN count(*) = 0 THEN NULL ELSE `+playColumns+` END FROM (`+playRows+` AND p.id = $2) q`, scope, play)
	if err != nil || string(b) == "null" {
		return nil
	}
	return b
}

/* ---------- one title, one play ---------- */

func (s *Server) title(r *http.Request) (any, error) {
	ctx, t, sc := r.Context(), id(r, "id"), who(r).Scope()
	one, err := s.DB.One(ctx, `
		SELECT i.id, i.kind, i.type, i.name, i.by_name AS by, i.year, i.premiered, i.overview, i.runtime_s AS runtime, i.genres, i.studios, i.tags, i.age_rating AS rating, i.score, i.critics, i.imdb, i.tmdb, i.tvdb,
			CASE WHEN $2 THEN i.path ELSE '' END AS path, i.size_bytes AS size, i.bitrate, i.container, i.video, i.audio, i.channels, i.width, i.height, i.hdr, i.audio_langs AS audio_langs, i.sub_langs, i.versions, left(i.backdrop_tag, 8) AS backdrop,
			extract(epoch FROM i.added_at)::bigint AS added, extract(epoch FROM i.removed_at)::bigint AS removed, l.name AS library, i.library_id, s.name AS server, i.remote_id
		FROM items i JOIN servers s ON s.id = i.server_id LEFT JOIN libraries l ON l.id = i.library_id WHERE i.id = $1 AND ($2 OR coalesce(l.tracked, true))`, t, who(r).Admin())
	if err != nil {
		return nil, err
	}
	parts, err := s.DB.List(ctx, `
		SELECT i.id, i.season_no AS s, i.episode_no AS e, i.name AS n, i.runtime_s AS l, i.size_bytes AS z, extract(epoch FROM i.added_at)::bigint AS a, picture(i.width, i.height) AS q, i.removed_at IS NOT NULL AS gone,
			(SELECT coalesce(json_agg(DISTINCT x.p), '[]') FROM (SELECT st.person_id AS p FROM item_state st JOIN people u ON u.id = st.person_id WHERE st.item_id = i.id AND st.played AND u.tracked AND ($2 = 0 OR st.person_id = $2)
				UNION SELECT p.person_id FROM plays p JOIN people u ON u.id = p.person_id WHERE p.item_id = i.id AND p.finished AND u.tracked AND ($2 = 0 OR p.person_id = $2)) x) AS seen,
			(SELECT count(*) FROM plays p JOIN people u ON u.id = p.person_id WHERE p.item_id = i.id AND p.ended_at IS NOT NULL AND u.tracked AND ($2 = 0 OR p.person_id = $2)) AS plays,
			(SELECT extract(epoch FROM max(p.started_at))::bigint FROM plays p JOIN people u ON u.id = p.person_id WHERE p.item_id = i.id AND u.tracked AND ($2 = 0 OR p.person_id = $2)) AS last
		FROM items i WHERE i.top_id = $1 AND i.id <> $1 AND i.type IN ('episode', 'track') ORDER BY i.season_no NULLS LAST, i.episode_no NULLS LAST, i.name`, t, sc)
	if err != nil {
		return nil, err
	}
	return map[string]any{"title": one, "parts": parts}, nil
}

func (s *Server) play(r *http.Request) (any, error) {
	x := who(r)
	return s.DB.One(r.Context(), `SELECT id, title, episode, person, person_id, item_id, top_id, extract(epoch FROM started_at)::bigint AS started, extract(epoch FROM ended_at)::bigint AS ended, watched_s AS watched, paused_s AS paused, runtime_s AS runtime, position_s AS position, pct, finished, again,
		method, reasons, away, CASE WHEN $3 THEN ip ELSE '' END AS ip, stream, source, device, client, library FROM play_list WHERE id = $1 AND ($2 = 0 OR person_id = $2) AND ($3 OR tracked)`, id(r, "id"), x.Scope(), x.Admin())
}

// marks tells when plays were paused, went on or skipped. Only those that were
// seen live have them.
func (s *Server) marks(r *http.Request) (any, error) {
	x := who(r)
	var ids []int64
	for _, v := range strings.Split(clip(r.URL.Query().Get("ids"), 8000), ",") {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			ids = append(ids, n)
		}
	}
	return s.DB.JSON(r.Context(), `SELECT coalesce(json_object_agg(p.id, p.marks), '{}') FROM plays p JOIN play_list v ON v.id = p.id
		WHERE p.id = ANY($1) AND p.marks <> '[]' AND ($2 = 0 OR p.person_id = $2) AND ($3 OR v.tracked)`, ids, x.Scope(), x.Admin())
}

// goTo sends the browser to the page of this title in Jellyfin or Emby.
func (s *Server) goTo(w http.ResponseWriter, r *http.Request) {
	var server int
	var remote string
	err := s.DB.QueryRow(r.Context(), `SELECT i.server_id, i.remote_id FROM items i LEFT JOIN libraries l ON l.id = i.library_id WHERE i.id = $1 AND ($2 OR coalesce(l.tracked, true))`, id(r, "id"), who(r).Admin()).Scan(&server, &remote)
	v := s.App.Server(server)
	if err != nil || v == nil {
		http.Redirect(w, r, s.base+"/", http.StatusFound)
		return
	}
	http.Redirect(w, r, jelly.Link(v.Kind, v.PublicURL, v.RemoteID, remote), http.StatusFound)
}

// findEpisodes looks for words in the names of episodes and tracks. Titles are
// searched in the browser.
func (s *Server) findEpisodes(r *http.Request) (any, error) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len([]rune(q)) < 3 {
		return json.RawMessage("[]"), nil
	}
	return s.DB.List(r.Context(), `SELECT i.id, i.top_id AS title, i.name, i.season_no AS s, i.episode_no AS e, i.type FROM items i LEFT JOIN libraries l ON l.id = i.library_id
		WHERE i.type IN ('episode', 'track') AND i.removed_at IS NULL AND coalesce(l.tracked, true) AND plain(i.name) LIKE '%' || plain($1) || '%' ORDER BY plain(i.name) LIKE plain($1) || '%' DESC, length(i.name) LIMIT 8`, strings.NewReplacer("%", "", "_", "", `\`, "").Replace(clip(q, 80)))
}

func atoi(s string) int { n, _ := strconv.Atoi(s); return n }

var epCode = regexp.MustCompile(`(?i)\bs?(\d{1,3})\s*[ex]\s*(\d{1,4})\b`)

// findPlayable looks for one movie, episode or track, to link plays to it.
// "dark s1e3" finds the third episode of the first season of Dark.
func (s *Server) findPlayable(r *http.Request) (any, error) {
	q := strings.NewReplacer("%", "", "_", "", `\`, "").Replace(clip(strings.TrimSpace(r.URL.Query().Get("q")), 80))
	season, episode := -1, -1
	if m := epCode.FindStringSubmatchIndex(q); m != nil {
		season, episode = atoi(q[m[2]:m[3]]), atoi(q[m[4]:m[5]])
		q = strings.TrimSpace(q[:m[0]] + " " + q[m[1]:])
	}
	if len([]rune(q)) < 2 {
		return json.RawMessage("[]"), nil
	}
	return s.DB.List(r.Context(), `SELECT i.id, i.name, i.type, i.year, i.season_no AS s, i.episode_no AS e, coalesce(t.name, '') AS top FROM items i LEFT JOIN items t ON t.id = i.top_id AND t.id <> i.id
		WHERE i.type IN ('movie', 'episode', 'track', 'video', 'book') AND i.removed_at IS NULL AND ($2 < 0 OR (i.season_no = $2 AND i.episode_no = $3))
			AND (plain(i.name) LIKE '%' || plain($1) || '%' OR plain(coalesce(t.name, '')) LIKE '%' || plain($1) || '%')
		ORDER BY plain(i.name) LIKE plain($1) || '%' DESC, i.type <> 'movie', length(i.name), i.season_no, i.episode_no LIMIT 12`, q, season, episode)
}

// files counts what the library is made of, for Insights and Playback.
func (s *Server) files(w http.ResponseWriter, r *http.Request) {
	v := s.versions(r.Context(), who(r).Scope())
	s.pack(w, r, "files|"+v.library+time.Now().Format("|2006-01-02"), func(ctx context.Context) (json.RawMessage, error) {
		return s.DB.JSON(ctx, `
			WITH f AS (SELECT i.* FROM items i JOIN libraries l ON l.id = i.library_id WHERE i.type IN ('movie', 'episode', 'track', 'video', 'book') AND i.removed_at IS NULL AND l.tracked),
			m AS (SELECT generate_series(date_trunc('month', greatest((SELECT min(added_at) FROM f), now() - interval '10 years')), now(), interval '1 month') AS m)
			SELECT json_build_object(
				'picture', (SELECT coalesce(json_agg(x), '[]') FROM (SELECT library_id AS lib, picture(width, height) AS k, count(*) AS n, sum(size_bytes) AS z FROM f WHERE width > 0 GROUP BY 1, 2) x),
				'video', (SELECT coalesce(json_agg(x), '[]') FROM (SELECT library_id AS lib, video AS k, count(*) AS n, sum(size_bytes) AS z FROM f WHERE video <> '' GROUP BY 1, 2) x),
				'audio', (SELECT coalesce(json_agg(x), '[]') FROM (SELECT library_id AS lib, audio AS k, count(*) AS n, sum(size_bytes) AS z FROM f WHERE audio <> '' GROUP BY 1, 2) x),
				'hdr', (SELECT coalesce(json_agg(x), '[]') FROM (SELECT library_id AS lib, CASE WHEN hdr = '' THEN 'SDR' ELSE hdr END AS k, count(*) AS n, sum(size_bytes) AS z FROM f WHERE width > 0 GROUP BY 1, 2) x),
				'container', (SELECT coalesce(json_agg(x), '[]') FROM (SELECT library_id AS lib, container AS k, count(*) AS n, sum(size_bytes) AS z FROM f WHERE container <> '' GROUP BY 1, 2) x),
				'growth', (SELECT coalesce(json_agg(x), '[]') FROM (SELECT extract(epoch FROM m.m + interval '1 month')::bigint AS m, l.id AS lib, count(i.id) AS n, coalesce(sum(i.size_bytes), 0) AS z
					FROM m CROSS JOIN libraries l LEFT JOIN items i ON i.library_id = l.id AND i.type IN ('movie', 'episode', 'track', 'video', 'book') AND i.added_at < m.m + interval '1 month' AND (i.removed_at IS NULL OR i.removed_at >= m.m + interval '1 month')
					WHERE l.tracked AND l.removed_at IS NULL GROUP BY 1, 2 ORDER BY 1) x),
				'days', (SELECT coalesce(json_agg(x), '[]') FROM (SELECT extract(epoch FROM day)::bigint AS d, library_id AS lib, titles AS t, files AS n, size_bytes AS z FROM library_days WHERE day > now() - interval '400 days' ORDER BY day) x))`)
	})
}

func collect[T any](rows pgx.Rows, err error) ([]T, error) {
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[T])
}
