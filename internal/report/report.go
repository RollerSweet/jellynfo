// Package report turns a description of a report into numbers, and the numbers
// into a page, a PDF, a picture or a table. People can only choose from the
// fields listed here, so a report can never run its own database query.
package report

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"jellynfo/internal/core"
	"jellynfo/internal/store"
)

type Engine struct {
	App *core.App
	DB  *store.DB
}

func New(a *core.App) *Engine { return &Engine{App: a, DB: a.DB} }

type Spec struct {
	Title  string  `json:"title"`
	Range  Range   `json:"range"`
	Blocks []Block `json:"blocks"`
}

type Range struct {
	Kind string `json:"kind"` // days week month year all dates
	Days int    `json:"days,omitempty"`
	From string `json:"from,omitempty"`
	To   string `json:"to,omitempty"`
}

type Block struct {
	Type    string   `json:"type"` // heading text number chart table posters
	Title   string   `json:"title,omitempty"`
	Text    string   `json:"text,omitempty"`
	Data    string   `json:"data,omitempty"`
	By      string   `json:"by,omitempty"`
	Measure string   `json:"measure,omitempty"`
	Shape   string   `json:"shape,omitempty"` // bars columns line
	Columns []string `json:"columns,omitempty"`
	Sort    string   `json:"sort,omitempty"`
	Up      bool     `json:"up,omitempty"` // smallest first
	Limit   int      `json:"limit,omitempty"`
	Filter  Filter   `json:"filter"`
}

type Filter struct {
	People    []int    `json:"people,omitempty"`
	Libraries []int    `json:"libraries,omitempty"`
	Kinds     []string `json:"kinds,omitempty"`
	Methods   []string `json:"methods,omitempty"`
	State     string   `json:"state,omitempty"` // finished unfinished again
	Place     string   `json:"place,omitempty"` // home away
}

/* ---------- what can be chosen ---------- */

// Field is one column or one way to group. Kind tells how to write the value.
type Field struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	Kind string `json:"kind"` // text number hours bytes percent time date yes
	sql  string
}

type dataset struct {
	Key      string  `json:"key"`
	Name     string  `json:"name"`
	Columns  []Field `json:"columns"`
	Groups   []Field `json:"groups"`
	Measures []Field `json:"measures"`
	from     string
	sort     string
}

const kindName = `CASE %s WHEN 'movie' THEN 'Movies' WHEN 'show' THEN 'Shows' WHEN 'music' THEN 'Music' ELSE 'Other' END`
const methodName = `CASE p.method WHEN 'direct' THEN 'Direct play' WHEN 'remux' THEN 'Direct stream' ELSE 'Transcode' END`

var playMeasures = []Field{
	{"hours", "Time watched", "hours", "coalesce(sum(p.watched_s), 0) / 3600.0"}, {"plays", "Plays", "number", "count(*)"}, {"people", "People", "number", "count(DISTINCT p.person_id)"}, {"titles", "Different titles", "number", "count(DISTINCT coalesce(p.top_id::text, p.title))"},
	{"finished", "Finished", "percent", "100.0 * count(*) FILTER (WHERE p.finished) / nullif(count(*) FILTER (WHERE p.finished OR p.runtime_s > 0), 0)"}, {"transcoded", "Transcoded", "percent", "100.0 * count(*) FILTER (WHERE p.method = 'transcode') / nullif(count(*), 0)"},
}

// The day of a play starts at the hour chosen in the settings; %[1]d is that hour.
const day = `(p.started_at - make_interval(hours => $3::int))`

var sets = []dataset{
	{Key: "plays", Name: "Plays", from: "play_list p", sort: "started",
		Columns: []Field{{"started", "When", "time", "p.started_at"}, {"person", "Who", "text", "p.person"}, {"title", "Title", "text", "p.title"}, {"episode", "Episode", "text", "CASE WHEN p.season_no IS NOT NULL THEN 'S' || p.season_no || ' E' || coalesce(p.episode_no, 0) || ' ' ELSE '' END || p.episode"},
			{"kind", "Kind", "text", fmt.Sprintf(kindName, "p.kind")}, {"library", "Library", "text", "p.library"}, {"hours", "Watched for", "hours", "p.watched_s / 3600.0"}, {"percent", "How far", "percent", "CASE WHEN p.runtime_s > 0 THEN p.pct END"}, {"finished", "Finished", "yes", "CASE WHEN p.finished OR p.runtime_s > 0 THEN p.finished END"}, {"again", "Watched again", "yes", "p.again"},
			{"method", "Playback", "text", methodName}, {"why", "Why transcoded", "text", "array_to_string(p.reasons, ', ')"}, {"device", "Device", "text", "p.device"}, {"client", "App", "text", "p.client"}, {"away", "Away from home", "yes", "p.away"},
			{"video", "Video", "text", "p.stream->>'video'"}, {"audio", "Audio", "text", "p.stream->>'audio'"}, {"bitrate", "Bitrate, Mbps", "number", "round(((p.stream->>'bitrate')::numeric / 1e6), 1)"}},
		Groups: []Field{{"day", "Day", "date", day + "::date"}, {"week", "Week", "date", "(date_trunc('week', " + day + " + interval '{shift} days') - interval '{shift} days')::date"}, {"month", "Month", "month", "date_trunc('month', " + day + ")::date"}, {"hour", "Hour of the day", "hour", "extract(hour FROM p.started_at)::int"},
			{"weekday", "Day of the week", "weekday", "extract(isodow FROM " + day + ")::int"}, {"person", "Person", "text", "p.person"}, {"title", "Title", "text", "p.title"}, {"kind", "Kind", "text", fmt.Sprintf(kindName, "p.kind")}, {"library", "Library", "text", "coalesce(p.library, 'No library')"}, {"genre", "Genre", "text", "g.genre"},
			{"device", "Device", "text", "p.device"}, {"client", "App", "text", "p.client"}, {"method", "Playback", "text", methodName}, {"reason", "Why transcoded", "text", "r.reason"}, {"year", "Year of release", "text", "p.year::text"}, {"away", "Home or away", "text", "CASE WHEN p.away THEN 'Away' ELSE 'At home' END"}, {"video", "Video", "text", "coalesce(nullif(p.stream->>'video', ''), 'Unknown')"}},
		Measures: playMeasures},
	{Key: "titles", Name: "Titles", sort: "added",
		from: `(SELECT i.*, l.name AS library, coalesce(f.size, i.size_bytes) AS size, coalesce(f.files, 1) AS files, coalesce(x.plays, 0) AS plays, coalesce(x.people, 0) AS people, coalesce(x.watched, 0) AS watched, greatest(x.last, s.last) AS last
			FROM items i LEFT JOIN libraries l ON l.id = i.library_id
			LEFT JOIN (SELECT top_id, sum(size_bytes) AS size, count(*) AS files FROM items WHERE type IN ('episode', 'track') AND removed_at IS NULL GROUP BY top_id) f ON f.top_id = i.id
			LEFT JOIN (SELECT top_id, count(*) AS plays, count(DISTINCT person_id) AS people, sum(watched_s) AS watched, max(started_at) AS last FROM play_list WHERE tracked AND started_at >= $1 AND started_at < $2 GROUP BY top_id) x ON x.top_id = i.id
			LEFT JOIN (SELECT coalesce(c.top_id, c.id) AS top_id, max(z.last_at) AS last FROM item_state z JOIN items c ON c.id = z.item_id JOIN people u ON u.id = z.person_id WHERE u.tracked GROUP BY 1) s ON s.top_id = i.id
			WHERE i.type IN ('movie', 'series', 'album', 'video', 'book') AND i.removed_at IS NULL AND coalesce(l.tracked, true)) p`,
		Columns: []Field{{"name", "Title", "text", "p.name"}, {"year", "Year", "plain", "p.year"}, {"kind", "Kind", "text", fmt.Sprintf(kindName, "p.kind")}, {"library", "Library", "text", "p.library"}, {"genres", "Genres", "text", "array_to_string(p.genres, ', ')"}, {"added", "Added", "day", "p.added_at"}, {"last", "Last played", "day", "p.last"},
			{"plays", "Plays", "number", "p.plays"}, {"people", "People", "number", "p.people"}, {"hours", "Time watched", "hours", "p.watched / 3600.0"}, {"size", "Size", "bytes", "p.size"}, {"files", "Files", "number", "p.files"}, {"length", "Length", "hours", "p.runtime_s / 3600.0"}, {"score", "Score", "number", "p.score"}, {"picture", "Picture", "text", "picture(p.width, p.height)"}, {"video", "Video", "text", "p.video"}},
		Groups:   []Field{{"kind", "Kind", "text", fmt.Sprintf(kindName, "p.kind")}, {"library", "Library", "text", "p.library"}, {"genre", "Genre", "text", "g.genre"}, {"decade", "Decade", "text", "(p.year / 10 * 10)::text || 's'"}, {"added", "Month added", "month", "date_trunc('month', p.added_at)::date"}, {"picture", "Picture", "text", "coalesce(nullif(picture(p.width, p.height), ''), 'Unknown')"}, {"video", "Video codec", "text", "coalesce(nullif(p.video, ''), 'Unknown')"}},
		Measures: []Field{{"titles", "Titles", "number", "count(*)"}, {"size", "Size", "bytes", "coalesce(sum(p.size), 0)"}, {"files", "Files", "number", "coalesce(sum(p.files), 0)"}, {"unplayed", "Never played", "number", "count(*) FILTER (WHERE p.last IS NULL)"}}},
	{Key: "people", Name: "People", sort: "hours",
		from: `(SELECT u.id, u.name, count(x.id) AS plays, coalesce(sum(x.watched_s), 0) AS watched, count(x.id) FILTER (WHERE x.kind = 'movie') AS movies, count(x.id) FILTER (WHERE x.kind = 'show') AS episodes, count(x.id) FILTER (WHERE x.kind = 'music') AS tracks,
			100.0 * count(x.id) FILTER (WHERE x.finished) / nullif(count(x.id) FILTER (WHERE x.finished OR x.runtime_s > 0), 0) AS finished, 100.0 * count(x.id) FILTER (WHERE x.method = 'transcode') / nullif(count(x.id), 0) AS transcoded, max(x.started_at) AS last, u.id AS person_id, 'all' AS kind, NULL::int AS library_id
			FROM people u LEFT JOIN play_list x ON x.person_id = u.id AND x.tracked AND x.started_at >= $1 AND x.started_at < $2 WHERE u.tracked AND u.removed_at IS NULL GROUP BY u.id) p`,
		Columns: []Field{{"name", "Person", "text", "p.name"}, {"hours", "Time watched", "hours", "p.watched / 3600.0"}, {"plays", "Plays", "number", "p.plays"}, {"movies", "Movies", "number", "p.movies"}, {"episodes", "Episodes", "number", "p.episodes"}, {"tracks", "Tracks", "number", "p.tracks"}, {"finished", "Finished", "percent", "p.finished"}, {"transcoded", "Transcoded", "percent", "p.transcoded"}, {"last", "Last seen", "day", "p.last"}}},
	{Key: "libraries", Name: "Libraries", sort: "size",
		from: `(SELECT l.id, l.name, l.id AS library_id, count(i.id) FILTER (WHERE i.type IN ('movie', 'series', 'album', 'video', 'book')) AS titles, count(i.id) FILTER (WHERE i.type IN ('movie', 'episode', 'track', 'video', 'book')) AS files, coalesce(sum(i.size_bytes), 0) AS size,
			(SELECT count(*) FROM play_list x WHERE x.library_id = l.id AND x.tracked AND x.started_at >= $1 AND x.started_at < $2) AS plays, (SELECT coalesce(sum(watched_s), 0) FROM play_list x WHERE x.library_id = l.id AND x.tracked AND x.started_at >= $1 AND x.started_at < $2) AS watched, NULL::int AS person_id, 'all' AS kind
			FROM libraries l LEFT JOIN items i ON i.library_id = l.id AND i.removed_at IS NULL WHERE l.tracked AND l.removed_at IS NULL GROUP BY l.id) p`,
		Columns: []Field{{"name", "Library", "text", "p.name"}, {"titles", "Titles", "number", "p.titles"}, {"files", "Files", "number", "p.files"}, {"size", "Size", "bytes", "p.size"}, {"plays", "Plays", "number", "p.plays"}, {"hours", "Time watched", "hours", "p.watched / 3600.0"}}},
	{Key: "genres", Name: "Genres", sort: "hours",
		from: `(SELECT g.genre AS name, count(DISTINCT p.top_id) AS titles, count(*) AS plays, sum(p.watched_s) AS watched, count(DISTINCT p.person_id) AS people, 100.0 * count(*) FILTER (WHERE p.finished) / nullif(count(*) FILTER (WHERE p.finished OR p.runtime_s > 0), 0) AS finished, NULL::int AS person_id, 'all' AS kind, NULL::int AS library_id
			FROM play_list p CROSS JOIN LATERAL unnest(p.genres) g(genre) WHERE p.tracked AND p.started_at >= $1 AND p.started_at < $2 GROUP BY 1) p`,
		Columns: []Field{{"name", "Genre", "text", "p.name"}, {"hours", "Time watched", "hours", "p.watched / 3600.0"}, {"plays", "Plays", "number", "p.plays"}, {"titles", "Titles", "number", "p.titles"}, {"people", "People", "number", "p.people"}, {"finished", "Finished", "percent", "p.finished"}}},
}

// Fields is the menu of the report builder.
func (e *Engine) Fields() any { return sets }

func find(l []Field, key string) *Field {
	for i := range l {
		if l[i].Key == key {
			return &l[i]
		}
	}
	return nil
}

func setOf(key string) *dataset {
	for i := range sets {
		if sets[i].Key == key {
			return &sets[i]
		}
	}
	return nil
}

/* ---------- from a description to numbers ---------- */

type Result struct {
	Title  string    `json:"title"`
	Period string    `json:"period"`
	From   time.Time `json:"from"`
	To     time.Time `json:"to"`
	Made   time.Time `json:"made"`
	Blocks []Out     `json:"blocks"`
}

type Out struct {
	Type    string   `json:"type"`
	Title   string   `json:"title,omitempty"`
	Text    string   `json:"text,omitempty"`
	Shape   string   `json:"shape,omitempty"`
	Kind    string   `json:"kind,omitempty"`  // of the measure
	By      string   `json:"by,omitempty"`    // kind of the group
	Name    string   `json:"name,omitempty"`  // of the measure
	Value   any      `json:"value,omitempty"` // of a number
	Shown   string   `json:"shown,omitempty"` // the number, written out
	Columns []Field  `json:"columns,omitempty"`
	Rows    [][]any  `json:"rows,omitempty"`
	Posters []Poster `json:"posters,omitempty"`
	Problem string   `json:"problem,omitempty"`
}

type Poster struct {
	ID    int64   `json:"id"`
	Name  string  `json:"name"`
	Hours float64 `json:"hours"`
	Plays int     `json:"plays"`
}

const maxBlocks = 40

var (
	errSpec = errors.New("this report is not complete")
	errOwn  = errors.New("this part shows everyone, and your account only sees its own history")
	errLong = errors.New("this takes too long. Choose a shorter period or fewer parts")
)

const longest = 45 * time.Second // for one report

func (e *Engine) span(r Range) (from, to time.Time, words string, err error) {
	s := e.DB.Settings()
	loc := s.Location()
	at := func(d time.Time) time.Time { return time.Date(d.Year(), d.Month(), d.Day(), s.DayStart, 0, 0, 0, loc) }
	today := s.Day(time.Now())
	to = at(today.AddDate(0, 0, 1))
	const f = "2 January 2006"
	switch r.Kind {
	case "week": // the last complete week
		m := today.AddDate(0, 0, -(int(today.Weekday())-s.WeekStart+7)%7)
		from, to = at(m.AddDate(0, 0, -7)), at(m)
		words = m.AddDate(0, 0, -7).Format(f) + " to " + m.AddDate(0, 0, -1).Format(f)
	case "month": // the last complete month
		m := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC)
		from, to, words = at(m.AddDate(0, -1, 0)), at(m), m.AddDate(0, -1, 0).Format("January 2006")
	case "year":
		from, words = at(time.Date(today.Year(), 1, 1, 0, 0, 0, 0, time.UTC)), today.Format("2006")
	case "all":
		from, words = time.Date(1990, 1, 1, 0, 0, 0, 0, loc), "Everything so far"
	case "dates":
		a, e1 := time.Parse("2006-01-02", r.From)
		b, e2 := time.Parse("2006-01-02", r.To)
		if e1 != nil || e2 != nil || b.Before(a) {
			return from, to, "", errors.New("choose a first and a last day")
		}
		from, to, words = at(a), at(b.AddDate(0, 0, 1)), a.Format(f)+" to "+b.Format(f)
	default:
		n := min(max(r.Days, 1), 3650)
		if r.Days == 0 {
			n = 30
		}
		from, words = at(today.AddDate(0, 0, 1-n)), fmt.Sprintf("The last %d days", n)
	}
	return
}

// where builds the conditions. Every value goes to the database as a parameter.
func (f Filter) where(set string, scope int, args *[]any) string {
	var w []string
	add := func(sql string, v any) {
		*args = append(*args, v)
		w = append(w, fmt.Sprintf(sql, len(*args)))
	}
	if set == "plays" {
		w = append(w, "p.started_at >= $1 AND p.started_at < $2 AND p.ended_at IS NOT NULL AND p.tracked")
		if scope != 0 {
			add("p.person_id = $%d", scope)
		}
		if len(f.People) > 0 {
			add("p.person_id = ANY($%d)", f.People)
		}
		if len(f.Methods) > 0 {
			add("p.method = ANY($%d)", f.Methods)
		}
		switch f.State {
		case "finished":
			w = append(w, "p.finished")
		case "unfinished":
			w = append(w, "NOT p.finished AND p.runtime_s > 0")
		case "again":
			w = append(w, "p.again")
		}
		switch f.Place {
		case "home":
			w = append(w, "NOT p.away")
		case "away":
			w = append(w, "p.away")
		}
	}
	if set == "people" && scope != 0 {
		add("p.person_id = $%d", scope)
	}
	if set == "plays" || set == "titles" {
		if len(f.Kinds) > 0 {
			add("p.kind = ANY($%d)", f.Kinds)
		}
	}
	if set != "people" && set != "genres" && len(f.Libraries) > 0 {
		add("p.library_id = ANY($%d)", f.Libraries)
	}
	if len(w) == 0 {
		return "true"
	}
	return strings.Join(w, " AND ")
}

// Run works out every block. scope limits the plays to one person; 0 is everyone.
func (e *Engine) Run(ctx context.Context, s Spec, scope int) (*Result, error) {
	if len(s.Blocks) > maxBlocks {
		return nil, fmt.Errorf("a report can have up to %d parts", maxBlocks)
	}
	from, to, words, err := e.span(s.Range)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, longest)
	defer cancel()
	r := &Result{Title: s.Title, Period: words, From: from, To: to, Made: time.Now()}
	for _, b := range s.Blocks {
		o, err := e.block(ctx, b, from, to, scope)
		if ctx.Err() != nil {
			return nil, errLong
		}
		if err != nil {
			o = Out{Type: b.Type, Title: b.Title, Problem: err.Error()}
			if !errors.Is(err, errSpec) && !errors.Is(err, errOwn) { // what the database says is for the log only
				slog.Warn("A part of a report failed", "report", s.Title, "error", err)
				o.Problem = "this part could not be worked out. The log has the reason"
			}
		}
		r.Blocks = append(r.Blocks, o)
	}
	return r, nil
}

func (e *Engine) block(ctx context.Context, b Block, from, to time.Time, scope int) (Out, error) {
	o := Out{Type: b.Type, Title: b.Title}
	switch b.Type {
	case "heading", "text":
		o.Text = b.Text
		return o, nil
	case "posters":
		return e.posters(ctx, b, o, from, to, scope)
	}
	d := setOf(b.Data)
	if d == nil {
		return o, errSpec
	}
	if scope != 0 && (d.Key == "libraries" || d.Key == "genres" || d.Key == "titles") {
		return o, errOwn
	}
	args := []any{from, to, e.DB.Settings().DayStart}
	table := d.from
	cond := b.Filter.where(d.Key, scope, &args)
	use := func(sql string) {
		if strings.Contains(sql, "g.genre") && !strings.Contains(table, ") g(genre) ") {
			table += " CROSS JOIN LATERAL unnest(p.genres) g(genre) "
		}
		if strings.Contains(sql, "r.reason") {
			table += " CROSS JOIN LATERAL unnest(p.reasons) r(reason) "
		}
	}
	// Postgres wants every parameter to be used; this keeps the numbering simple.
	const all = ` AND $1::timestamptz IS NOT NULL AND $2::timestamptz IS NOT NULL AND $3::int IS NOT NULL`
	switch b.Type {
	case "number", "chart":
		m := find(d.Measures, b.Measure)
		if m == nil {
			return o, errSpec
		}
		o.Kind, o.Name = m.Kind, m.Name
		if b.Type == "number" {
			var v *float64
			if err := e.DB.QueryRow(ctx, `SELECT (`+m.sql+`)::float8 FROM `+table+` WHERE `+cond+all, args...).Scan(&v); err != nil {
				return o, err
			}
			if v == nil {
				v = new(float64)
			}
			o.Value, o.Shown = *v, Write(m.Kind, *v, e.DB.Settings())
			return o, nil
		}
		g := find(d.Groups, b.By)
		if g == nil {
			return o, errSpec
		}
		o.By, o.Shape = g.Kind, b.Shape
		use(g.sql)
		// Postgres starts its weeks on Monday
		by := strings.ReplaceAll(g.sql, "{shift}", fmt.Sprint((8-e.DB.Settings().WeekStart)%7))
		timed := g.Kind == "date" || g.Kind == "month" || g.Kind == "hour" || g.Kind == "weekday"
		if o.Shape == "" {
			o.Shape = map[bool]string{true: "columns", false: "bars"}[timed]
		}
		limit, order := min(max(b.Limit, 0), 60), "2 DESC NULLS LAST, 1"
		if limit == 0 {
			limit = 10
		}
		if timed {
			limit, order = 400, "1"
		}
		q := `SELECT (` + by + `)::text AS k, (` + m.sql + `)::float8 AS v FROM ` + table + ` WHERE ` + cond + all + ` AND (` + by + `) IS NOT NULL GROUP BY 1`
		if g.Kind == "hour" || g.Kind == "weekday" {
			q = `SELECT k, v FROM (` + q + `) q ORDER BY k::int`
		} else {
			q += ` ORDER BY ` + order
		}
		rows, err := e.DB.Query(ctx, q+fmt.Sprintf(" LIMIT %d", limit), args...)
		if err != nil {
			return o, err
		}
		defer rows.Close()
		for rows.Next() {
			var k string
			var v *float64
			if err := rows.Scan(&k, &v); err != nil {
				return o, err
			}
			if v == nil {
				v = new(float64)
			}
			o.Rows = append(o.Rows, []any{k, *v})
		}
		if err := rows.Err(); err != nil {
			return o, err
		}
		o.Rows = fillGaps(o.Rows, g.Key, g.Kind, from, to, e.DB.Settings())
		return o, nil
	case "table":
		var cols []string
		keys := b.Columns
		if len(keys) == 0 {
			for _, c := range d.Columns[:min(6, len(d.Columns))] {
				keys = append(keys, c.Key)
			}
		}
		for _, k := range keys {
			f := find(d.Columns, k)
			if f == nil {
				return o, errSpec
			}
			x := f.sql
			switch f.Kind {
			case "time", "day":
				x = `extract(epoch FROM ` + x + `)::float8`
			case "number", "hours", "percent", "bytes", "plain":
				x = `(` + x + `)::float8`
			}
			o.Columns = append(o.Columns, *f)
			cols = append(cols, x)
		}
		srt := find(d.Columns, first(b.Sort, d.sort))
		if srt == nil {
			return o, errSpec
		}
		dir := " DESC NULLS LAST"
		if b.Up {
			dir = " ASC NULLS LAST"
		}
		limit := min(max(b.Limit, 0), 1000)
		if limit == 0 {
			limit = 20
		}
		var js []byte
		if err := e.DB.QueryRow(ctx, `SELECT coalesce(json_agg(q.r), '[]') FROM (SELECT json_build_array(`+strings.Join(cols, ", ")+`) AS r FROM `+table+` WHERE `+cond+all+` ORDER BY `+srt.sql+dir+fmt.Sprintf(" LIMIT %d) q", limit), args...).Scan(&js); err != nil {
			return o, err
		}
		return o, json.Unmarshal(js, &o.Rows)
	}
	return o, errSpec
}

func (e *Engine) posters(ctx context.Context, b Block, o Out, from, to time.Time, scope int) (Out, error) {
	args := []any{from, to}
	cond := b.Filter.where("plays", scope, &args)
	limit := min(max(b.Limit, 1), 24)
	if b.Limit == 0 {
		limit = 6
	}
	order := map[string]string{"": "sum(p.watched_s) DESC", "hours": "sum(p.watched_s) DESC", "plays": "count(*) DESC", "last": "max(p.started_at) DESC"}[b.Sort]
	if order == "" {
		return o, errSpec
	}
	rows, err := e.DB.Query(ctx, `SELECT p.top_id, max(p.title), sum(p.watched_s) / 3600.0::float8, count(*)::int FROM play_list p WHERE p.top_id IS NOT NULL AND `+cond+` GROUP BY p.top_id ORDER BY `+order+fmt.Sprintf(" LIMIT %d", limit), args...)
	if err != nil {
		return o, err
	}
	defer rows.Close()
	for rows.Next() {
		var p Poster
		if err := rows.Scan(&p.ID, &p.Name, &p.Hours, &p.Plays); err != nil {
			return o, err
		}
		o.Posters = append(o.Posters, p)
	}
	return o, rows.Err()
}

// fillGaps adds the days, months or hours in which nothing happened. Without
// them a chart would hide the quiet times.
func fillGaps(rows [][]any, key, kind string, from, to time.Time, s store.Settings) [][]any {
	have := map[string]any{}
	for _, r := range rows {
		have[r[0].(string)] = r[1]
	}
	var out [][]any
	add := func(k string) {
		v := have[k]
		if v == nil {
			v = 0.0
		}
		out = append(out, []any{k, v})
	}
	switch kind {
	case "hour":
		for h := range 24 {
			add(fmt.Sprint(h))
		}
	case "weekday":
		for i := range 7 {
			d := (s.WeekStart+i)%7 + 0
			if d == 0 {
				d = 7
			}
			add(fmt.Sprint(d))
		}
	case "date", "month":
		if len(rows) == 0 {
			return rows
		}
		a, _ := time.Parse("2006-01-02", rows[0][0].(string))
		end := s.Day(to.Add(-time.Minute))
		if first := s.Day(from); first.After(a.AddDate(0, 0, -1)) || from.Year() > 1995 {
			a = first
		}
		if key == "week" {
			a = a.AddDate(0, 0, -(int(a.Weekday())-s.WeekStart+7)%7)
		}
		if kind == "month" {
			a = time.Date(a.Year(), a.Month(), 1, 0, 0, 0, 0, time.UTC)
		}
		for n := 0; !a.After(end) && n < 800; n++ {
			add(a.Format("2006-01-02"))
			switch {
			case kind == "month":
				a = a.AddDate(0, 1, 0)
			case key == "week":
				a = a.AddDate(0, 0, 7)
			default:
				a = a.AddDate(0, 0, 1)
			}
		}
	default:
		return rows
	}
	return out
}

/* ---------- writing values ---------- */

// Write turns a value into text for people.
func Write(kind string, v any, s store.Settings) string {
	if v == nil {
		return "–"
	}
	f, isNum := v.(float64)
	switch kind {
	case "hours":
		m := int(f*60 + .5)
		switch {
		case m == 0 && f > 0:
			return "< 1 min"
		case m < 60:
			return fmt.Sprintf("%d min", m)
		case m >= 6000 || m%60 == 0:
			return Thousands(float64(m/60)) + " h"
		}
		return fmt.Sprintf("%d h %02d m", m/60, m%60)
	case "bytes":
		switch {
		case f >= 1e12:
			return fmt.Sprintf("%.1f TB", f/1e12)
		case f >= 1e9:
			return fmt.Sprintf("%.0f GB", f/1e9)
		}
		return fmt.Sprintf("%.0f MB", f/1e6)
	case "percent":
		return fmt.Sprintf("%.0f%%", f)
	case "number":
		return Thousands(f)
	case "plain":
		return fmt.Sprintf("%.0f", f)
	case "yes":
		if v == true {
			return "Yes"
		}
		return "No"
	case "time", "day":
		if isNum {
			t := time.Unix(int64(f), 0).In(s.Location())
			if kind == "day" {
				return t.Format("2 Jan 2006")
			}
			if s.Clock24 {
				return t.Format("2 Jan 2006 15:04")
			}
			return t.Format("2 Jan 2006 3:04 PM")
		}
	}
	return fmt.Sprint(v)
}

// Label writes the name of a group.
func Label(kind, k string, s store.Settings) string {
	switch kind {
	case "date":
		if t, err := time.Parse("2006-01-02", k); err == nil {
			return t.Format("2 Jan")
		}
	case "month":
		if t, err := time.Parse("2006-01-02", k); err == nil {
			return t.Format("Jan 06")
		}
	case "hour":
		h := store.Int(k)
		if s.Clock24 {
			return fmt.Sprintf("%02d:00", h)
		}
		return time.Date(2000, 1, 1, h, 0, 0, 0, time.UTC).Format("3 PM")
	case "weekday":
		return time.Weekday(store.Int(k) % 7).String()[:3]
	}
	return k
}

func Thousands(f float64) string {
	if f != float64(int64(f)) && f < 1000 {
		return strings.TrimSuffix(fmt.Sprintf("%.1f", f), ".0")
	}
	s := fmt.Sprintf("%d", int64(f+.5))
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func first(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
