// Package store talks to PostgreSQL: the connection pool, the upgrades of the
// database, and the settings people can change in the app.
package store

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrations embed.FS

type DB struct {
	*pgxpool.Pool
	mu  sync.RWMutex
	set Settings
}

// Open waits until the database answers, then brings its tables up to date.
func Open(ctx context.Context, url string) (*DB, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, errors.New("the database settings are not valid")
	}
	db := &DB{set: Defaults()}
	cfg.MaxConns = 8
	cfg.MinConns = 1
	cfg.MaxConnIdleTime = 5 * time.Minute
	cfg.ConnConfig.ConnectTimeout = 5 * time.Second
	cfg.ConnConfig.RuntimeParams["application_name"] = "jellynfo"
	cfg.ConnConfig.RuntimeParams["statement_timeout"] = "120000"
	// Each connection works in the owner's time zone, so "today" means their today.
	cfg.PrepareConn = func(ctx context.Context, c *pgx.Conn) (bool, error) {
		want := db.Settings().TimeZone
		if c.PgConn().CustomData()["tz"] == want {
			return true, nil
		}
		if _, err := c.Exec(ctx, "SELECT set_config('TimeZone', $1, false)", want); err != nil {
			return false, err
		}
		c.PgConn().CustomData()["tz"] = want
		return true, nil
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	db.Pool = pool

	var last error
	for try := 0; try < 60; try++ {
		c, cancel := context.WithTimeout(ctx, 5*time.Second)
		last = pool.Ping(c)
		cancel()
		if last == nil {
			break
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		var pe *pgconn.PgError
		if errors.As(last, &pe) && (pe.Code == "28P01" || pe.Code == "28000") {
			return nil, errors.New("the database refused the user name or password. Check POSTGRES_USER and POSTGRES_PASSWORD in .env, then restart both containers")
		}
		if try == 2 {
			slog.Info("Waiting for the database")
		}
		time.Sleep(time.Second)
	}
	if last != nil {
		return nil, fmt.Errorf("the database does not answer: %w", last)
	}
	if err := db.migrate(ctx); err != nil {
		return nil, err
	}
	return db, db.loadSettings(ctx)
}

func (db *DB) migrate(ctx context.Context) error {
	return pgx.BeginFunc(ctx, db.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(5359);
			CREATE TABLE IF NOT EXISTS schema_version (version int PRIMARY KEY, at timestamptz NOT NULL DEFAULT now())`); err != nil {
			return err
		}
		var have int
		if err := tx.QueryRow(ctx, `SELECT coalesce(max(version), 0) FROM schema_version`).Scan(&have); err != nil {
			return err
		}
		files, _ := fs.Glob(migrations, "migrations/*.sql")
		if have > len(files) {
			return fmt.Errorf("this database was made by a newer Jellynfo (step %d, this version knows %d). Use the newer version", have, len(files))
		}
		for i, f := range files[have:] {
			b, _ := migrations.ReadFile(f)
			if _, err := tx.Exec(ctx, string(b)); err != nil {
				return fmt.Errorf("updating the database (%s): %w", strings.TrimPrefix(f, "migrations/"), err)
			}
			if _, err := tx.Exec(ctx, `INSERT INTO schema_version (version) VALUES ($1)`, have+i+1); err != nil {
				return err
			}
			slog.Info("Database updated", "step", have+i+1)
		}
		return nil
	})
}

// SchemaVersion is the number of upgrade files this build knows.
func SchemaVersion() int {
	files, _ := fs.Glob(migrations, "migrations/*.sql")
	return len(files)
}

// JSON runs a query that returns one JSON value and hands it on untouched.
func (db *DB) JSON(ctx context.Context, sql string, args ...any) (json.RawMessage, error) {
	var b []byte
	if err := db.QueryRow(ctx, sql, args...).Scan(&b); err != nil {
		return nil, err
	}
	if b == nil {
		return json.RawMessage("null"), nil
	}
	return b, nil
}

// List wraps a query so that its rows come back as one JSON array.
func (db *DB) List(ctx context.Context, sql string, args ...any) (json.RawMessage, error) {
	return db.JSON(ctx, "SELECT coalesce(json_agg(one_row), '[]'::json) FROM ("+sql+") one_row", args...)
}

// One wraps a query that returns a single row.
func (db *DB) One(ctx context.Context, sql string, args ...any) (json.RawMessage, error) {
	return db.JSON(ctx, "SELECT row_to_json(one_row) FROM ("+sql+") one_row", args...)
}

/* ---------- settings ---------- */

// Settings are the choices people make in the app, not in .env.
type Settings struct {
	SetUp       bool     `json:"setUp"`       // the first-run steps are done
	TimeZone    string   `json:"timeZone"`    // for days, hours and schedules
	DayStart    int      `json:"dayStart"`    // hour at which a new day begins
	WeekStart   int      `json:"weekStart"`   // 1 Monday, 0 Sunday
	Weekend     int      `json:"weekend"`     // first day of the weekend: 6 Saturday, 5 Friday
	Clock24     bool     `json:"clock24"`     //
	FinishedPct int      `json:"finishedPct"` // watched this far counts as finished
	MinSeconds  int      `json:"minSeconds"`  // shorter plays are not kept
	MergeHours  float64  `json:"mergeHours"`  // resuming within this time continues the same play
	PollActive  int      `json:"pollActive"`  // seconds between checks while something plays
	PollIdle    int      `json:"pollIdle"`    // and while nothing plays
	HomeRanges  []string `json:"homeRanges"`  // addresses that count as home, next to private ones
	PublicURL   string   `json:"publicUrl"`   // the address of Jellynfo, for links in alerts
	SyncAt      string   `json:"syncAt"`      // daily full sync
	SyncEvery   int      `json:"syncEvery"`   // minutes between quick syncs, 0 = off
	BackupAt    string   `json:"backupAt"`    // daily backup, "" = off
	BackupKeep  int      `json:"backupKeep"`  // number of daily backups to keep
	PluginEvery int      `json:"pluginEvery"` // hours between Playback Reporting imports, 0 = off
	UpdateCheck bool     `json:"updateCheck"` // ask GitHub once a day for a newer version
	SessionDays int      `json:"sessionDays"` // sign out after this many days without use
	GeoAccount  string   `json:"geoAccount"`  // MaxMind account number; the key is stored encrypted
	KeepLogDays int      `json:"keepLogDays"` //
}

func Defaults() Settings {
	return Settings{TimeZone: "UTC", DayStart: 6, WeekStart: 1, Weekend: 6, Clock24: true, FinishedPct: 90, MinSeconds: 20, MergeHours: 1,
		PollActive: 3, PollIdle: 8, HomeRanges: []string{}, SyncAt: "04:10", SyncEvery: 15, BackupAt: "03:30", BackupKeep: 7,
		PluginEvery: 0, UpdateCheck: false, SessionDays: 30, KeepLogDays: 60}
}

func (db *DB) Settings() Settings {
	db.mu.RLock()
	defer db.mu.RUnlock()
	return db.set
}

func (db *DB) loadSettings(ctx context.Context) error {
	s := Defaults()
	_, err := db.Get(ctx, "app", &s)
	var wrong *json.UnmarshalTypeError
	if err != nil && !errors.As(err, &wrong) {
		return err
	}
	if err == nil {
		err = s.Validate()
	}
	if err != nil { // for example from a backup that someone changed by hand
		slog.Error("The stored settings are not valid, so the standard ones are used. Look at Settings, General", "problem", err)
		done := s.SetUp
		s = Defaults()
		s.SetUp = done
	}
	db.mu.Lock()
	db.set = s
	db.mu.Unlock()
	return nil
}

// Validate returns a sentence for the person who changed a setting.
func (s *Settings) Validate() error {
	if _, err := time.LoadLocation(s.TimeZone); err != nil || s.TimeZone == "" || s.TimeZone == "Local" {
		return errors.New("choose a time zone from the list")
	}
	in := func(v, lo, hi int, what string) error {
		if v < lo || v > hi {
			return fmt.Errorf("%s must be between %d and %d", what, lo, hi)
		}
		return nil
	}
	for _, e := range []error{
		in(s.DayStart, 0, 12, "The start of the day"), in(s.WeekStart, 0, 6, "The first day of the week"), in(s.Weekend, 0, 6, "The weekend"),
		in(s.FinishedPct, 50, 100, "Finished"), in(s.MinSeconds, 0, 3600, "The shortest play"),
		in(int(s.MergeHours*60), 0, 1440, "The time to continue a play, in minutes,"),
		in(s.PollActive, 1, 60, "The check while something plays"), in(s.PollIdle, 2, 300, "The check while nothing plays"),
		in(s.SyncEvery, 0, 1440, "The quick sync"), in(s.BackupKeep, 1, 365, "The number of backups"),
		in(s.PluginEvery, 0, 168, "The Playback Reporting import"), in(s.SessionDays, 1, 365, "Staying signed in"),
		in(s.KeepLogDays, 7, 3650, "Keeping logs"),
	} {
		if e != nil {
			return e
		}
	}
	for _, t := range []string{s.SyncAt, s.BackupAt} {
		if t == "" {
			continue
		}
		if _, err := time.Parse("15:04", t); err != nil {
			return errors.New("use times such as 04:10")
		}
	}
	return nil
}

// SaveSettings stores the settings and recalculates what depends on them.
func (db *DB) SaveSettings(ctx context.Context, s Settings) error {
	if err := s.Validate(); err != nil {
		return err
	}
	old := db.Settings()
	if err := db.Put(ctx, "app", s); err != nil {
		return err
	}
	db.mu.Lock()
	db.set = s
	db.mu.Unlock()
	if old.FinishedPct != s.FinishedPct {
		if _, err := db.Exec(ctx, `UPDATE plays SET finished = pct >= $1 WHERE finished <> (pct >= $1)`, s.FinishedPct); err != nil {
			return err
		}
		return db.MarkRepeats(ctx)
	}
	return nil
}

// MarkRepeats works out again which plays were a repeat for that person. Live
// plays keep a mark they already have: it can come from the media server, which
// remembers plays from before Jellynfo.
func (db *DB) MarkRepeats(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		UPDATE plays p SET again = q.again
		FROM (SELECT id, coalesce(bool_or(finished) OVER (PARTITION BY person_id, item_id ORDER BY started_at, id
		                 ROWS BETWEEN UNBOUNDED PRECEDING AND 1 PRECEDING), false) OR (source = 'live' AND again) AS again
		      FROM plays WHERE item_id IS NOT NULL) q
		WHERE q.id = p.id AND p.again <> q.again`)
	return err
}

// Get reads one stored value. It returns false when there is none.
func (db *DB) Get(ctx context.Context, key string, into any) (bool, error) {
	var b []byte
	err := db.QueryRow(ctx, `SELECT value FROM settings WHERE key = $1`, key).Scan(&b)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, json.Unmarshal(b, into)
}

func (db *DB) Put(ctx context.Context, key string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `INSERT INTO settings (key, value) VALUES ($1, $2::jsonb) ON CONFLICT (key) DO UPDATE SET value = excluded.value`, key, string(b))
	return err
}

func (db *DB) Drop(ctx context.Context, key string) error {
	_, err := db.Exec(ctx, `DELETE FROM settings WHERE key = $1`, key)
	return err
}

// Location is the time zone of the settings.
func (s Settings) Location() *time.Location {
	l, err := time.LoadLocation(s.TimeZone)
	if err != nil {
		return time.UTC
	}
	return l
}

// Day returns the viewing day of a moment: before DayStart it is still yesterday.
func (s Settings) Day(t time.Time) time.Time {
	l := t.In(s.Location()).Add(-time.Duration(s.DayStart) * time.Hour)
	return time.Date(l.Year(), l.Month(), l.Day(), 0, 0, 0, 0, time.UTC)
}

// SameName tells whether an error means "this name is taken".
func SameName(err error) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && pe.Code == "23505"
}

// NoSuch tells whether an error means "the other thing does not exist", for
// example a person that was removed in the meantime.
func NoSuch(err error) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && pe.Code == "23503"
}

// Int reads a whole number from text, or 0.
func Int(s string) int { n, _ := strconv.Atoi(s); return n }

// Reload reads the settings again, after a restore.
func (db *DB) Reload(ctx context.Context) error { return db.loadSettings(ctx) }
