// Package core is the part of Jellynfo that never sleeps: it watches what is
// playing, keeps the library up to date, runs the tasks and sends the alerts.
package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"jellynfo/internal/config"
	"jellynfo/internal/jelly"
	"jellynfo/internal/store"
	"jellynfo/internal/vault"
)

type App struct {
	Cfg     *config.Config
	DB      *store.DB
	Vault   *vault.Vault
	Bus     *Bus
	Started time.Time
	Tasks   *Tasks

	ctx     context.Context
	mu      sync.RWMutex
	servers map[int]*Server
	stop    map[int]context.CancelFunc
	wg      sync.WaitGroup

	// Epoch changes whenever plays or titles change in a way that browsers
	// can't follow play by play, for example after an import.
	epoch  atomic.Int64
	latest atomic.Pointer[Release]
	alerts chan alert

	// SendReports is set by the report package. It sends what is due.
	SendReports func(ctx context.Context, now time.Time)
}

func NewApp(cfg *config.Config, db *store.DB, v *vault.Vault) *App {
	a := &App{Cfg: cfg, DB: db, Vault: v, Bus: newBus(), Started: time.Now(), servers: map[int]*Server{}, stop: map[int]context.CancelFunc{}, alerts: make(chan alert, 256)}
	a.epoch.Store(time.Now().Unix())
	a.Tasks = newTasks(a)
	return a
}

// Start loads the servers and begins to watch them. It returns at once.
func (a *App) Start(ctx context.Context) error {
	a.ctx = ctx
	for _, l := range []string{"tmp/upload-*", "backups/*.part"} { // cut off by a restart
		old, _ := filepath.Glob(filepath.Join(a.Cfg.DataDir, l))
		for _, f := range old {
			os.Remove(f)
		}
	}
	if _, err := a.DB.Exec(ctx, `UPDATE task_runs SET status = 'stopped', ended_at = now(), summary = 'Jellynfo was restarted' WHERE status = 'running'`); err != nil {
		return err
	}
	rows, err := a.DB.Query(ctx, `SELECT id FROM servers ORDER BY id`)
	if err != nil {
		return err
	}
	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return err
		}
		ids = append(ids, id)
	}
	rows.Close()
	for _, id := range ids {
		if err := a.LoadServer(ctx, id); err != nil {
			slog.Error("Can't use a server", "server", id, "error", err)
		}
	}
	a.wg.Add(2)
	go func() { defer a.wg.Done(); a.sendAlerts(ctx) }()
	go func() { defer a.wg.Done(); a.Tasks.schedule(ctx) }()
	return nil
}

// Wait returns when every background job has put its work away.
func (a *App) Wait() {
	done := make(chan struct{})
	go func() { a.wg.Wait(); a.Tasks.wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(8 * time.Second):
	}
}

/* ---------- media servers ---------- */

type Server struct {
	ID          int
	Kind        string
	Name        string
	URL         string
	PublicURL   string
	RemoteID    string
	Version     string
	Insecure    bool
	AllowSignIn bool
	Client      *jelly.Client

	mu      sync.Mutex
	online  bool
	failure string
	fails   int
	live    map[string]*play
	views   []Live
	checked time.Time
}

// Status is what the browser sees about a server.
type Status struct {
	ID      int    `json:"id"`
	Online  bool   `json:"online"`
	Problem string `json:"problem,omitempty"`
}

func (s *Server) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return Status{s.ID, s.online, s.failure}
}

func tokenPurpose(remoteID string) string { return "server:" + remoteID }

// SealToken encrypts a server's key for the database.
func (a *App) SealToken(remoteID, token string) []byte {
	return a.Vault.Seal(tokenPurpose(remoteID), token)
}

// LoadServer (re)starts the watch on one server after it was added or changed.
func (a *App) LoadServer(ctx context.Context, id int) error {
	a.UnloadServer(id)
	s := &Server{ID: id, live: map[string]*play{}, online: true}
	var enc []byte
	err := a.DB.QueryRow(ctx, `SELECT kind, name, url, public_url, remote_id, version, insecure_tls, allow_sign_in, token_enc FROM servers WHERE id = $1`, id).
		Scan(&s.Kind, &s.Name, &s.URL, &s.PublicURL, &s.RemoteID, &s.Version, &s.Insecure, &s.AllowSignIn, &enc)
	if err != nil {
		return err
	}
	token, err := a.Vault.Open(tokenPurpose(s.RemoteID), enc)
	if err != nil {
		s.online, s.failure = false, "There is no key for this server that Jellynfo can read. Enter one again."
	}
	s.Client = jelly.New(s.Kind, s.URL, token, s.Insecure, config.Version)
	if err := s.restore(ctx, a); err != nil {
		return err
	}
	wctx, cancel := context.WithCancel(a.ctx)
	a.mu.Lock()
	a.servers[id], a.stop[id] = s, cancel
	a.mu.Unlock()
	if token != "" {
		a.wg.Add(1)
		go func() { defer a.wg.Done(); a.watch(wctx, s) }()
	}
	return nil
}

func (a *App) UnloadServer(id int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if c := a.stop[id]; c != nil {
		c()
	}
	delete(a.stop, id)
	delete(a.servers, id)
}

func (a *App) Server(id int) *Server {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.servers[id]
}

func (a *App) Servers() []*Server {
	a.mu.RLock()
	defer a.mu.RUnlock()
	l := make([]*Server, 0, len(a.servers))
	for _, s := range a.servers {
		l = append(l, s)
	}
	sort.Slice(l, func(i, j int) bool { return l[i].ID < l[j].ID })
	return l
}

// Connection is everything needed to add a server.
type Connection struct {
	Kind, URL, PublicURL, Token string
	Insecure, Owned             bool
}

// Connect checks a key, stores the server and starts the first sync. When the
// server is known already, its address and key are replaced.
func (a *App) Connect(ctx context.Context, n Connection) (int, error) {
	c := jelly.New(n.Kind, n.URL, n.Token, n.Insecure, config.Version)
	info, err := c.Admin(ctx)
	if err != nil {
		if jelly.Refused(err) {
			return 0, errors.New("the server refused this key. It needs a key made by an administrator")
		}
		return 0, errors.New(jelly.Plain(err))
	}
	if n.PublicURL == "" {
		n.PublicURL = n.URL
	}
	var id int
	err = a.DB.QueryRow(ctx, `
		INSERT INTO servers (kind, name, url, public_url, remote_id, version, token_enc, token_owned, insecure_tls)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (remote_id) DO UPDATE SET url = excluded.url, public_url = excluded.public_url, version = excluded.version,
			token_enc = excluded.token_enc, token_owned = excluded.token_owned, insecure_tls = excluded.insecure_tls
		RETURNING id`, n.Kind, info.ServerName, n.URL, n.PublicURL, info.ID, info.Version, a.SealToken(info.ID, n.Token), n.Owned, n.Insecure).Scan(&id)
	if err != nil {
		return 0, err
	}
	if err := a.LoadServer(ctx, id); err != nil {
		return 0, err
	}
	slog.Info("Server connected", "name", info.ServerName, "version", info.Version)
	a.Tasks.Run("sync", "connected")
	a.Changed()
	return id, nil
}

/* ---------- what counts as home ---------- */

func (a *App) away(ip string) bool {
	ad, err := netip.ParseAddr(ip)
	if err != nil {
		return false
	}
	ad = ad.Unmap()
	if ad.IsPrivate() || ad.IsLoopback() || ad.IsLinkLocalUnicast() || ad.IsUnspecified() {
		return false
	}
	for _, r := range a.DB.Settings().HomeRanges {
		if p, err := config.ParsePrefix(r); err == nil && p.Contains(ad) {
			return false
		}
	}
	return true
}

/* ---------- telling the browsers ---------- */

type Event struct {
	Name string
	Data any
}

type Bus struct {
	mu   sync.Mutex
	subs map[chan Event]struct{}
}

func newBus() *Bus { return &Bus{subs: map[chan Event]struct{}{}} }

func (b *Bus) Join() chan Event {
	c := make(chan Event, 32)
	b.mu.Lock()
	b.subs[c] = struct{}{}
	b.mu.Unlock()
	return c
}

func (b *Bus) Leave(c chan Event) {
	b.mu.Lock()
	delete(b.subs, c)
	b.mu.Unlock()
}

// Send never waits. A browser that is too slow misses an event and catches up
// with the next one.
func (b *Bus) Send(name string, data any) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for c := range b.subs {
		select {
		case c <- Event{name, data}:
		default:
		}
	}
}

func (b *Bus) Count() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.subs)
}

// Changed tells every browser to fetch the history and the library again.
func (a *App) Changed() {
	a.epoch.Add(1)
	a.Bus.Send("changed", map[string]int64{"epoch": a.epoch.Load()})
}

func (a *App) Epoch() int64 { return a.epoch.Load() }

/* ---------- small helpers ---------- */

// Audit writes a line in the activity log. id is the number of the account, or 0
// when it is not known.
func (a *App) Audit(ctx context.Context, id int, account, action, detail, ip string) {
	if _, err := a.DB.Exec(ctx, `INSERT INTO audit (account_id, account, action, detail, ip) VALUES ((SELECT id FROM accounts WHERE id = $1), $2, $3, $4, $5)`, id, account, action, detail, ip); err != nil {
		slog.Error("Can't write to the security log", "error", err)
	}
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

func mustJSON(v any) string { b, _ := json.Marshal(v); return string(b) }
