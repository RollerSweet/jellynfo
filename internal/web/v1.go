package web

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"jellynfo/internal/core"
	"jellynfo/internal/store"
)

// The API for other programs, such as a dashboard. It needs an API key in the
// X-Api-Key header.

func (s *Server) v1Live(r *http.Request) (any, error) {
	names, err := s.names(r)
	if err != nil {
		return nil, err
	}
	out := []map[string]any{}
	for _, l := range s.liveFor(who(r)) {
		pct := 0
		if l.Runtime > 0 {
			pct = min(100, l.Position*100/l.Runtime)
		}
		out = append(out, map[string]any{"person": names.people[l.Person], "title": l.Top, "episode": map[bool]string{true: l.Name, false: ""}[l.Top != l.Name], "code": core.EpisodeCode(l.Season, l.Episode), "kind": l.Kind, "device": names.devices[l.Device],
			"paused": l.Paused, "percent": pct, "minutesLeft": max(0, l.Runtime-l.Position) / 60, "method": l.Method, "reasons": l.Reasons, "away": l.Away, "stream": l.Stream})
	}
	return map[string]any{"count": len(out), "streams": out}, nil
}

type nameLists struct{ people, devices map[int]string }

func (s *Server) names(r *http.Request) (nameLists, error) {
	n := nameLists{map[int]string{}, map[int]string{}}
	rows, err := s.DB.Query(r.Context(), `SELECT 'p', id, name FROM people UNION ALL SELECT 'd', id, coalesce(nullif(own_name, ''), name) FROM devices`)
	if err != nil {
		return n, err
	}
	defer rows.Close()
	for rows.Next() {
		var k, name string
		var id int
		if err := rows.Scan(&k, &id, &name); err != nil {
			return n, err
		}
		if k == "p" {
			n.people[id] = name
		} else {
			n.devices[id] = name
		}
	}
	return n, rows.Err()
}

// span reads ?days=30 or ?from=2026-01-01&to=2026-12-31.
func (s *Server) span(r *http.Request) (from, to time.Time, err error) {
	set, q := s.DB.Settings(), r.URL.Query()
	loc := set.Location()
	day := func(d time.Time) time.Time {
		return time.Date(d.Year(), d.Month(), d.Day(), set.DayStart, 0, 0, 0, loc)
	}
	to = day(set.Day(time.Now()).AddDate(0, 0, 1))
	from = to.AddDate(0, 0, -30)
	if n := store.Int(q.Get("days")); n > 0 {
		from = to.AddDate(0, 0, -min(n, 20000))
	}
	if v := q.Get("from"); v != "" {
		d, e := time.Parse("2006-01-02", v)
		if e != nil {
			return from, to, bad("Use dates such as 2026-01-31")
		}
		from = day(d)
	}
	if v := q.Get("to"); v != "" {
		d, e := time.Parse("2006-01-02", v)
		if e != nil {
			return from, to, bad("Use dates such as 2026-01-31")
		}
		to = day(d.AddDate(0, 0, 1))
	}
	return
}

func (s *Server) v1Summary(r *http.Request) (any, error) {
	from, to, err := s.span(r)
	if err != nil {
		return nil, err
	}
	sum, err := s.App.Summary(r.Context(), from, to)
	if err != nil {
		return nil, err
	}
	b, _ := json.Marshal(sum)
	var m map[string]any
	json.Unmarshal(b, &m)
	lib, err := s.DB.One(r.Context(), `SELECT count(*) FILTER (WHERE type = 'movie') AS movies, count(*) FILTER (WHERE type = 'series') AS shows, count(*) FILTER (WHERE type = 'episode') AS episodes, count(*) FILTER (WHERE type = 'album') AS albums, count(*) FILTER (WHERE type = 'track') AS tracks, coalesce(sum(size_bytes), 0) AS bytes FROM items WHERE removed_at IS NULL`)
	m["library"], m["live"], m["from"], m["to"] = lib, len(s.App.Live()), from.Format(time.RFC3339), to.Format(time.RFC3339)
	return m, err
}

func (s *Server) v1History(r *http.Request) (any, error) {
	from, to, err := s.span(r)
	if err != nil {
		return nil, err
	}
	q := r.URL.Query()
	limit := min(max(store.Int(q.Get("limit")), 0), 1000)
	if limit == 0 {
		limit = 50
	}
	const where = ` FROM play_list WHERE ended_at IS NOT NULL AND tracked AND started_at >= $1 AND started_at < $2 AND ($3 = '' OR lower(person) = lower($3)) AND ($4 = '' OR kind = $4) AND ($5 = '' OR title ILIKE '%' || $5 || '%') AND ($6 = '' OR method = $6)`
	args := []any{from, to, q.Get("person"), q.Get("kind"), strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(q.Get("title")), q.Get("method")}
	var n int
	if err := s.DB.QueryRow(r.Context(), `SELECT count(*)`+where, args...).Scan(&n); err != nil {
		return nil, err
	}
	l, err := s.DB.List(r.Context(), `SELECT id, started_at AS started, ended_at AS ended, person, title, episode, season_no AS season, episode_no AS number, kind, library, year, watched_s AS seconds, CASE WHEN runtime_s > 0 THEN round(pct) END AS percent, CASE WHEN finished OR runtime_s > 0 THEN finished END AS finished, again, method, reasons, device, client, away`+where+` ORDER BY started_at DESC LIMIT $7 OFFSET $8`,
		append(args, limit, max(0, store.Int(q.Get("offset"))))...)
	return map[string]any{"total": n, "plays": l}, err
}

func (s *Server) v1Titles(r *http.Request) (any, error) {
	q := r.URL.Query()
	limit := min(max(store.Int(q.Get("limit")), 0), 5000)
	if limit == 0 {
		limit = 100
	}
	order := map[string]string{"": "added DESC NULLS LAST", "added": "added DESC NULLS LAST", "name": "name", "plays": "plays DESC", "last": `"lastPlayed" DESC NULLS LAST`, "size": "bytes DESC"}[q.Get("sort")]
	if order == "" {
		return nil, bad("Sort by added, name, plays, last or size")
	}
	return s.DB.List(r.Context(), `
		SELECT i.id, i.name, i.year, i.kind, l.name AS library, i.genres, i.added_at AS added, coalesce(f.bytes, i.size_bytes) AS bytes, coalesce(p.plays, 0) AS plays, coalesce(p.people, 0) AS people,
			greatest(p.last, st.last) AS "lastPlayed"
		FROM items i LEFT JOIN libraries l ON l.id = i.library_id
		LEFT JOIN LATERAL (SELECT sum(size_bytes) AS bytes FROM items c WHERE c.top_id = i.id AND c.id <> i.id AND c.removed_at IS NULL) f ON true
		LEFT JOIN LATERAL (SELECT count(*) AS plays, count(DISTINCT person_id) AS people, max(started_at) AS last FROM plays x JOIN items c ON c.id = x.item_id JOIN people u ON u.id = x.person_id WHERE c.top_id = i.id AND u.tracked) p ON true
		LEFT JOIN LATERAL (SELECT max(last_at) AS last FROM item_state x JOIN items c ON c.id = x.item_id JOIN people u ON u.id = x.person_id WHERE c.top_id = i.id AND u.tracked) st ON true
		WHERE i.type IN ('movie', 'series', 'album', 'video', 'book') AND i.removed_at IS NULL AND coalesce(l.tracked, true) AND ($1 = '' OR i.kind = $1) ORDER BY `+order+` LIMIT $2 OFFSET $3`, q.Get("kind"), limit, max(0, store.Int(q.Get("offset"))))
}

func (s *Server) v1People(r *http.Request) (any, error) {
	from, to, err := s.span(r)
	if err != nil {
		return nil, err
	}
	return s.DB.List(r.Context(), `SELECT u.id, u.name, count(p.id) AS plays, coalesce(sum(p.watched_s), 0) / 60 AS minutes, count(p.id) FILTER (WHERE p.kind = 'movie') AS movies, count(p.id) FILTER (WHERE p.kind = 'show') AS episodes, max(p.started_at) AS last
		FROM people u LEFT JOIN play_list p ON p.person_id = u.id AND p.ended_at IS NOT NULL AND p.tracked AND p.started_at >= $1 AND p.started_at < $2 WHERE u.tracked AND u.removed_at IS NULL GROUP BY u.id ORDER BY minutes DESC, u.name`, from, to)
}

func (s *Server) v1Libraries(r *http.Request) (any, error) {
	return s.DB.List(r.Context(), `SELECT l.id, l.name, l.kind, count(i.id) FILTER (WHERE i.type IN ('movie', 'series', 'album', 'video', 'book')) AS titles, count(i.id) FILTER (WHERE i.type IN ('movie', 'episode', 'track', 'video', 'book')) AS files, coalesce(sum(i.size_bytes), 0) AS bytes
		FROM libraries l LEFT JOIN items i ON i.library_id = l.id AND i.removed_at IS NULL WHERE l.tracked AND l.removed_at IS NULL GROUP BY l.id ORDER BY l.id`)
}

// v1Task starts one of the regular tasks. Everything else that changes
// something needs a person who is signed in.
func (s *Server) v1Task(r *http.Request) (any, error) {
	switch key := r.PathValue("key"); key {
	case "sync", "quick", "plugin", "backup":
		return map[string]any{"started": key}, s.App.Tasks.Run(key, "by "+who(r).Name)
	}
	return nil, bad("choose sync, quick, plugin or backup")
}
