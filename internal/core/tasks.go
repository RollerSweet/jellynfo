package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"sync"
	"time"

	"jellynfo/internal/store"
)

// Task is a job that runs on a schedule or when someone presses "Run now".
type Task struct {
	Key, Name, About string
	Do               func(context.Context, *Run) error
}

// Run is one execution. What it logs is kept, so problems can be looked up later.
type Run struct {
	id       int64
	task     string
	cancel   context.CancelFunc
	began    time.Time
	t        *Tasks
	mu       sync.Mutex
	log      strings.Builder
	summary  string
	progress float64
	told     time.Time
}

func (r *Run) Logf(f string, v ...any) {
	s := fmt.Sprintf(f, v...)
	r.mu.Lock()
	if r.log.Len() < 200_000 {
		r.log.WriteString(time.Now().In(r.t.app.DB.Settings().Location()).Format("15:04:05 "))
		r.log.WriteString(s)
		r.log.WriteByte('\n')
	}
	r.mu.Unlock()
	slog.Info(s, "task", r.task)
}

// Progress is a number from 0 to 1.
func (r *Run) Progress(p float64) {
	r.mu.Lock()
	r.progress = math.Min(1, p)
	tell := time.Since(r.told) > 700*time.Millisecond
	if tell {
		r.told = time.Now()
	}
	r.mu.Unlock()
	if tell {
		r.t.app.Bus.Send("task", r.t.one(r.task))
	}
}

func (r *Run) Sum(f string, v ...any) {
	r.mu.Lock()
	r.summary = fmt.Sprintf(f, v...)
	r.mu.Unlock()
}

type Tasks struct {
	app     *App
	mu      sync.Mutex
	list    []*Task
	running map[string]*Run
	last    map[string]time.Time
	good    map[string]time.Time
	wg      sync.WaitGroup
}

var ErrBusy = errors.New("this task is already running")

func newTasks(a *App) *Tasks {
	t := &Tasks{app: a, running: map[string]*Run{}, last: map[string]time.Time{}, good: map[string]time.Time{}}
	t.list = []*Task{
		{"sync", "Full sync", "Reads every library, person and watch state from your server", func(ctx context.Context, r *Run) error { return a.syncAll(ctx, r, true) }},
		{"quick", "Quick sync", "Reads only what changed since the last sync", func(ctx context.Context, r *Run) error { return a.syncAll(ctx, r, false) }},
		{"plugin", "Playback Reporting import", "Copies plays from the Playback Reporting plugin, if your server has it", a.importPlugin},
		{"backup", "Backup", "Saves everything in one file in the data folder", func(ctx context.Context, r *Run) error { _, err := a.Backup(ctx, r, "auto"); return err }},
		{"cleanup", "Housekeeping", "Removes old logs and sign-ins that have ended", a.cleanup},
		{"update", "Update check", "Asks GitHub whether there is a newer version", a.checkUpdate},
		{"import", "Import", "Copies the history of another app", nil},
		{"restore", "Restore", "Puts a backup back", nil},
	}
	return t
}

func (t *Tasks) find(key string) *Task {
	for _, x := range t.list {
		if x.Key == key {
			return x
		}
	}
	return nil
}

// Run starts a task in the background.
func (t *Tasks) Run(key, reason string) error {
	x := t.find(key)
	if x == nil || x.Do == nil {
		return errors.New("there is no such task")
	}
	return t.RunFunc(key, reason, x.Do)
}

func (t *Tasks) RunFunc(key, reason string, do func(context.Context, *Run) error) error {
	a := t.app
	t.mu.Lock()
	if t.running[key] != nil || (key == "quick" && t.running["sync"] != nil) {
		t.mu.Unlock()
		return ErrBusy
	}
	ctx, cancel := context.WithCancel(a.ctx)
	r := &Run{task: key, cancel: cancel, began: time.Now(), t: t}
	t.running[key], t.last[key] = r, r.began
	t.wg.Add(1)
	t.mu.Unlock()

	if err := a.DB.QueryRow(ctx, `INSERT INTO task_runs (task, reason) VALUES ($1, $2) RETURNING id`, key, reason).Scan(&r.id); err != nil {
		t.mu.Lock()
		delete(t.running, key)
		t.mu.Unlock()
		t.wg.Done()
		cancel()
		return err
	}
	a.Bus.Send("task", t.one(key))
	go func() {
		defer t.wg.Done()
		defer cancel()
		err := func() (err error) {
			defer func() {
				if x := recover(); x != nil {
					err = fmt.Errorf("unexpected problem: %v", x)
				}
			}()
			return do(ctx, r)
		}()
		status := "done"
		switch {
		case ctx.Err() != nil:
			status = "stopped"
			r.Sum("Stopped before it was finished")
		case err != nil:
			status = "failed"
			m := err.Error()
			r.Sum("%s", strings.ToUpper(m[:1])+m[1:])
			r.Logf("Failed: %s", m)
			slog.Error("Task failed", "task", key, "error", err)
		}
		end, done := context.WithTimeout(context.Background(), 5*time.Second)
		defer done()
		r.mu.Lock()
		log, sum := r.log.String(), r.summary
		r.mu.Unlock()
		if status == "done" && key == "quick" && sum == "" {
			// Quick syncs that found nothing would only fill the list.
			a.DB.Exec(end, `DELETE FROM task_runs WHERE id = $1`, r.id)
		} else {
			a.DB.Exec(end, `UPDATE task_runs SET ended_at = now(), status = $2, summary = $3, log = $4 WHERE id = $1`, r.id, status, sum, log)
		}
		t.mu.Lock()
		delete(t.running, key)
		if status == "done" {
			t.good[key] = time.Now()
		}
		t.mu.Unlock()
		a.Bus.Send("task", t.one(key))
		if status == "failed" {
			a.Alert(Alert{Event: "task.failed", Title: t.find(key).Name + " failed", Text: sum, Data: map[string]any{"task": key}})
		} else if status == "done" && key == "sync" {
			a.Alert(Alert{Event: "sync.completed", Title: "Full sync finished", Text: sum, Data: map[string]any{"task": key, "seconds": int(time.Since(r.began).Seconds())}})
		}
	}()
	return nil
}

func (t *Tasks) Stop(key string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if r := t.running[key]; r != nil {
		r.cancel()
		return true
	}
	return false
}

// TaskState is what the Tasks page shows.
type TaskState struct {
	Key      string  `json:"key"`
	Name     string  `json:"name"`
	About    string  `json:"about"`
	Running  bool    `json:"running"`
	Progress float64 `json:"progress"`
	Manual   bool    `json:"manual"` // can be started with a button
	Next     int64   `json:"next,omitempty"`
	Last     int64   `json:"last,omitempty"` // when it last went well, since Jellynfo started
}

func (t *Tasks) one(key string) TaskState {
	x := t.find(key)
	s := TaskState{Key: key, Name: x.Name, About: x.About, Manual: x.Do != nil}
	t.mu.Lock()
	r := t.running[key]
	last := t.last[key]
	if g := t.good[key]; !g.IsZero() {
		s.Last = g.Unix()
	}
	t.mu.Unlock()
	if r != nil {
		r.mu.Lock()
		s.Running, s.Progress = true, r.progress
		r.mu.Unlock()
	}
	if n := due(key, last, time.Now(), t.app.DB.Settings()); !n.IsZero() {
		s.Next = n.Unix()
	}
	return s
}

func (t *Tasks) All() []TaskState {
	l := make([]TaskState, 0, len(t.list))
	for _, x := range t.list {
		l = append(l, t.one(x.Key))
	}
	return l
}

// due tells when a task should run next, or the zero time when it is off.
func due(key string, last, now time.Time, s store.Settings) time.Time {
	loc := s.Location()
	daily := func(at string) time.Time {
		c, err := time.Parse("15:04", at)
		if err != nil {
			return time.Time{}
		}
		n := now.In(loc)
		d := time.Date(n.Year(), n.Month(), n.Day(), c.Hour(), c.Minute(), 0, 0, loc)
		if last.Before(d.AddDate(0, 0, -1)) && !last.IsZero() {
			return d.AddDate(0, 0, -1) // missed while the app was off
		}
		if !last.Before(d) {
			return d.AddDate(0, 0, 1)
		}
		return d
	}
	every := func(d time.Duration) time.Time {
		if d <= 0 {
			return time.Time{}
		}
		if last.IsZero() {
			return now.Add(time.Minute)
		}
		return last.Add(d)
	}
	switch key {
	case "sync":
		return daily(s.SyncAt)
	case "quick":
		return every(time.Duration(s.SyncEvery) * time.Minute)
	case "plugin":
		return every(time.Duration(s.PluginEvery) * time.Hour)
	case "backup":
		return daily(s.BackupAt)
	case "cleanup":
		return daily("05:20")
	case "update":
		if s.UpdateCheck {
			return every(24 * time.Hour)
		}
	}
	return time.Time{}
}

func (t *Tasks) schedule(ctx context.Context) {
	a := t.app
	rows, err := a.DB.Query(ctx, `SELECT task, max(started_at) FROM task_runs GROUP BY task`)
	if err == nil {
		t.mu.Lock()
		for rows.Next() {
			var k string
			var at time.Time
			if rows.Scan(&k, &at) == nil && at.After(t.last[k]) {
				t.last[k] = at
			}
		}
		t.mu.Unlock()
		rows.Close()
	}
	started := time.Now()
	t.mu.Lock()
	for _, k := range []string{"sync", "backup", "cleanup"} {
		if t.last[k].IsZero() { // a new installation: wait for the first scheduled time
			t.last[k] = started
		}
	}
	t.mu.Unlock()
	tick := time.NewTicker(20 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-tick.C:
			if now.Sub(started) < 45*time.Second {
				continue // let the servers answer first
			}
			set := a.DB.Settings()
			for _, x := range t.list {
				if x.Do == nil || (len(a.Servers()) == 0 && (x.Key == "sync" || x.Key == "quick" || x.Key == "plugin")) {
					continue
				}
				t.mu.Lock()
				last := t.last[x.Key]
				t.mu.Unlock()
				if n := due(x.Key, last, now, set); !n.IsZero() && !now.Before(n) {
					if err := t.Run(x.Key, "schedule"); err != nil && !errors.Is(err, ErrBusy) {
						slog.Error("Can't start a task", "task", x.Key, "error", err)
					}
				}
			}
			a.scheduledMessages(ctx, now)
		}
	}
}

/* ---------- the tasks themselves ---------- */

func (a *App) syncAll(ctx context.Context, r *Run, full bool) error {
	l := a.Servers()
	if len(l) == 0 {
		return errors.New("no server is connected yet")
	}
	var failed []string
	news, began := 0, time.Now()
	for _, s := range l {
		if st := s.Status(); !st.Online && !full {
			continue
		}
		n, err := a.syncServer(ctx, r, s, full)
		news += n
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			failed = append(failed, err.Error())
			r.Logf("%s", err)
		}
	}
	if len(failed) > 0 {
		return errors.New(strings.Join(failed, "; "))
	}
	if full {
		var titles int
		a.DB.QueryRow(ctx, `SELECT count(*) FROM items WHERE type IN ('movie','series','album','video','book') AND removed_at IS NULL`).Scan(&titles)
		r.Sum("%s in %s, %d new", plural(titles, "title", "titles"), short(time.Since(began)), news)
	} else if news > 0 {
		r.Sum("%s", plural(news, "new file", "new files"))
	}
	return nil
}

func (a *App) cleanup(ctx context.Context, r *Run) error {
	set := a.DB.Settings()
	keep := time.Now().AddDate(0, 0, -set.KeepLogDays)
	var total int64
	for _, q := range []string{
		`DELETE FROM sessions WHERE expires_at < now() AND $1::timestamptz IS NOT NULL`,
		`DELETE FROM task_runs WHERE started_at < $1`,
		`DELETE FROM audit WHERE at < $1::timestamptz - interval '300 days'`,
		`DELETE FROM places WHERE at < now() - interval '20 days' AND $1::timestamptz IS NOT NULL`,
	} {
		t, err := a.DB.Exec(ctx, q, keep)
		if err != nil {
			return err
		}
		total += t.RowsAffected()
	}
	r.Sum("%s removed", plural(int(total), "old row", "old rows"))
	return nil
}

func short(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%d s", max(1, int(d.Seconds())))
	}
	return fmt.Sprintf("%d min %d s", int(d.Minutes()), int(d.Seconds())%60)
}

/* ---------- alerts and reports that go out at a set time ---------- */

type stamps map[string]string

func (a *App) scheduledMessages(ctx context.Context, now time.Time) {
	set := a.DB.Settings()
	n := now.In(set.Location())
	if a.SendReports != nil {
		a.SendReports(ctx, n)
	}
	if n.Hour() < 8 {
		return
	}
	var sent stamps
	a.DB.Get(ctx, "summaries", &sent)
	if sent == nil {
		sent = stamps{}
	}
	due := func(key, stamp, event string, from, to time.Time, title string) {
		if sent[key] == stamp {
			return
		}
		isNew := sent[key] == ""
		sent[key] = stamp
		a.DB.Put(ctx, "summaries", sent)
		if !isNew { // not for the period before Jellynfo was installed
			a.sendSummary(ctx, event, title, from, to)
		}
	}
	today := time.Date(n.Year(), n.Month(), n.Day(), set.DayStart, 0, 0, 0, set.Location())
	back := (int(n.Weekday()) - set.WeekStart + 7) % 7
	week := today.AddDate(0, 0, -back)
	due("week", week.Format("2006-01-02"), "summary.week", week.AddDate(0, 0, -7), week, "Last week on "+a.serverNames())
	month := time.Date(n.Year(), n.Month(), 1, set.DayStart, 0, 0, 0, set.Location())
	due("month", month.Format("2006-01"), "summary.month", month.AddDate(0, -1, 0), month, month.AddDate(0, -1, 0).Format("January 2006")+" on "+a.serverNames())
}

func (a *App) serverNames() string {
	var l []string
	for _, s := range a.Servers() {
		l = append(l, s.Name)
	}
	return first(strings.Join(l, " and "), "your server")
}

// Summary counts what was watched between two moments.
type Summary struct {
	Plays    int              `json:"plays"`
	Minutes  int              `json:"minutes"`
	People   int              `json:"people"`
	Movies   int              `json:"movies"`
	Episodes int              `json:"episodes"`
	Tracks   int              `json:"tracks"`
	Top      []map[string]any `json:"top"`
	Watchers []map[string]any `json:"watchers"`
}

func (a *App) Summary(ctx context.Context, from, to time.Time) (Summary, error) {
	var s Summary
	b, err := a.DB.JSON(ctx, `
		WITH p AS (SELECT * FROM play_list WHERE started_at >= $1 AND started_at < $2 AND tracked)
		SELECT json_build_object('plays', count(*), 'minutes', coalesce(sum(watched_s), 0) / 60, 'people', count(DISTINCT person_id),
			'movies', count(*) FILTER (WHERE kind = 'movie'), 'episodes', count(*) FILTER (WHERE kind = 'show'), 'tracks', count(*) FILTER (WHERE kind = 'music'),
			'top', (SELECT coalesce(json_agg(t), '[]') FROM (SELECT title, kind, count(*) AS plays, sum(watched_s) / 60 AS minutes FROM p GROUP BY title, kind ORDER BY sum(watched_s) DESC LIMIT 5) t),
			'watchers', (SELECT coalesce(json_agg(w), '[]') FROM (SELECT person, sum(watched_s) / 60 AS minutes FROM p GROUP BY person ORDER BY sum(watched_s) DESC LIMIT 5) w))
		FROM p`, from, to)
	if err != nil {
		return s, err
	}
	return s, json.Unmarshal(b, &s)
}

func (a *App) sendSummary(ctx context.Context, event, title string, from, to time.Time) {
	s, err := a.Summary(ctx, from, to)
	if err != nil {
		slog.Error("Can't make the summary", "error", err)
		return
	}
	a.Alert(Alert{Event: event, Title: title, Text: summaryText(s), Link: a.DB.Settings().PublicURL, Data: map[string]any{"summary": s, "from": from.Format("2006-01-02"), "to": to.AddDate(0, 0, -1).Format("2006-01-02")}})
}

func summaryText(s Summary) string {
	if s.Plays == 0 {
		return "Nothing was played."
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s watched for %s: %s, %s and %s.", plural(s.People, "person", "people"), hours(s.Minutes), plural(s.Movies, "movie", "movies"), plural(s.Episodes, "episode", "episodes"), plural(s.Tracks, "track", "tracks"))
	b.WriteString("\n\nMost watched")
	for i, t := range s.Top {
		fmt.Fprintf(&b, "\n%d. %v, %s", i+1, t["title"], hours(num(t["minutes"])))
	}
	b.WriteString("\n\nWho watched most")
	for i, t := range s.Watchers {
		fmt.Fprintf(&b, "\n%d. %v, %s", i+1, t["person"], hours(num(t["minutes"])))
	}
	return b.String()
}

func num(v any) int { f, _ := v.(float64); return int(f) }

func hours(min int) string {
	if min < 60 {
		return fmt.Sprintf("%d min", min)
	}
	if m := min % 60; m > 0 && min < 6000 {
		return fmt.Sprintf("%d h %d min", min/60, m)
	}
	return fmt.Sprintf("%d h", min/60)
}
