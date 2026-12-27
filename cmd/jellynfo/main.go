// Jellynfo shows who watched what, when and how on your Jellyfin or Emby server.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata" // the image has no files besides this program

	"jellynfo/internal/config"
	"jellynfo/internal/core"
	"jellynfo/internal/jelly"
	"jellynfo/internal/report"
	"jellynfo/internal/store"
	"jellynfo/internal/vault"
	"jellynfo/internal/web"
)

const usage = `Jellynfo %s

  jellynfo                          start the app
  jellynfo reset-password [NAME]    make a new temporary password, also when you lost your second step
  jellynfo accept-new-key           go on after SECRET_KEY was changed or lost
  jellynfo backup                   save everything in one file
  jellynfo restore FILE             put a backup back
  jellynfo healthcheck | version

With Docker Compose, for example:  docker compose exec app /jellynfo reset-password
`

func main() {
	cmd, args := "serve", os.Args[1:]
	if len(args) > 0 {
		cmd, args = args[0], args[1:]
	}
	switch cmd {
	case "version", "--version", "-v":
		fmt.Println(config.Version)
	case "healthcheck":
		healthcheck()
	case "serve", "reset-password", "accept-new-key", "backup", "restore":
		if err := run(cmd, args); err != nil {
			fmt.Fprintf(os.Stderr, "\nJellynfo stopped: %s\n\n", err)
			os.Exit(1)
		}
	default:
		fmt.Printf(usage, config.Version)
		if cmd != "help" && cmd != "--help" && cmd != "-h" {
			os.Exit(2)
		}
	}
}

func healthcheck() {
	c := http.Client{Timeout: 4 * time.Second}
	res, err := c.Get("http://127.0.0.1:" + config.Port() + "/healthz")
	if err != nil {
		fmt.Println("no answer")
		os.Exit(1)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		fmt.Println("status", res.StatusCode)
		os.Exit(1)
	}
}

func run(cmd string, args []string) error {
	cfg, err := config.Load(dropRoot)
	if err != nil {
		return err
	}
	startLog(cfg.LogLevel)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if cmd == "serve" {
		slog.Info("Jellynfo "+config.Version, "data", cfg.DataDir, "database", cfg.DBHost, "key", cfg.KeySource)
		for _, n := range cfg.Notes {
			slog.Info(n)
		}
	}
	v, err := vault.New(cfg.SecretKey)
	if err != nil {
		return err
	}
	db, err := store.Open(ctx, cfg.DBURL)
	if err != nil {
		return err
	}
	defer db.Close()
	app := core.NewApp(cfg, db, v)

	if cmd == "accept-new-key" {
		return acceptKey(ctx, app)
	}
	if err := checkKey(ctx, app); err != nil {
		return err
	}
	switch cmd {
	case "reset-password":
		name := cfg.AdminName
		if len(args) > 0 {
			name = strings.Join(args, " ")
		}
		return resetPassword(ctx, app, name)
	case "backup":
		name, err := app.Backup(ctx, nil, "manual")
		if err == nil {
			fmt.Println("Saved", filepath.Join(cfg.DataDir, "backups", name))
		}
		return err
	case "restore":
		return restore(ctx, app, args)
	}
	return serve(ctx, app)
}

func serve(ctx context.Context, app *core.App) error {
	cfg := app.Cfg
	password, err := firstAccount(ctx, app)
	if err != nil {
		return err
	}
	if set := app.DB.Settings(); !set.SetUp && cfg.TimeZone != "" && cfg.TimeZone != set.TimeZone {
		set.TimeZone = cfg.TimeZone
		if err := app.DB.SaveSettings(ctx, set); err != nil {
			return err
		}
	}
	rep := report.New(app)
	app.SendReports = rep.SendDue

	l, err := net.Listen("tcp", cfg.Listen)
	if err != nil {
		return err
	}
	if err := app.Start(ctx); err != nil {
		return err
	}
	srv := &http.Server{
		Handler:           web.New(app, rep),
		BaseContext:       func(net.Listener) context.Context { return ctx }, // ends the live connections at shutdown
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      120 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    32 << 10,
		ErrorLog:          slog.NewLogLogger(slog.Default().Handler(), slog.LevelDebug),
	}
	failed := make(chan error, 1)
	go func() { failed <- srv.Serve(l) }()
	slog.Info("Ready", "listening", cfg.Listen, "path", cfg.BasePath+"/")
	if password != "" {
		box("First sign-in", "Name       "+cfg.AdminName, "Password   "+password, "", "You choose your own password right after you sign in.", "This one stops working then.")
	}
	go connectFromEnv(ctx, app)

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	slog.Info("Stopping")
	end, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(end)
	app.Wait()
	return nil
}

func startLog(level string) {
	var l slog.Level
	if l.UnmarshalText([]byte(level)) != nil {
		l = slog.LevelInfo
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: l, ReplaceAttr: func(g []string, a slog.Attr) slog.Attr {
		if len(g) == 0 && a.Key == slog.TimeKey {
			a.Value = slog.StringValue(a.Value.Time().Format("2006-01-02 15:04:05"))
		}
		return a
	}})))
}

func box(title string, lines ...string) {
	const w = 60
	var b strings.Builder
	b.WriteString("\n┌" + strings.Repeat("─", w) + "┐\n")
	for _, l := range append([]string{title, ""}, lines...) {
		fmt.Fprintf(&b, "│  %-*s│\n", w-2, l)
	}
	b.WriteString("└" + strings.Repeat("─", w) + "┘\n\n")
	fmt.Print(b.String())
}

/* ---------- accounts ---------- */

// firstAccount makes sure that someone can sign in. As long as the first
// administrator has not chosen a password, every start makes a new temporary
// one. Only its hash is stored, so the log is the only place where it is.
func firstAccount(ctx context.Context, app *core.App) (string, error) {
	var ready bool
	if err := app.DB.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM accounts WHERE role = 'admin' AND pass_hash IS NOT NULL AND NOT temporary AND NOT disabled)`).Scan(&ready); err != nil || ready {
		return "", err
	}
	return temporary(ctx, app, app.Cfg.AdminName)
}

func temporary(ctx context.Context, app *core.App, name string) (string, error) {
	pw := vault.Readable(4, 5)
	var id int
	if err := app.DB.QueryRow(ctx, `INSERT INTO accounts (name, role, pass_hash, temporary) VALUES ($1, 'admin', $2, true)
		ON CONFLICT (lower(name)) WHERE server_id IS NULL DO UPDATE SET pass_hash = excluded.pass_hash, role = 'admin', temporary = true, disabled = false, totp_enc = NULL, totp_backup = '{}' RETURNING id`, name, vault.HashPassword(pw)).Scan(&id); err != nil {
		return "", err
	}
	// Whoever came in with an earlier temporary password has to use the new one.
	_, err := app.DB.Exec(ctx, `DELETE FROM sessions WHERE account_id = $1`, id)
	return pw, err
}

func resetPassword(ctx context.Context, app *core.App, name string) error {
	var id int
	if err := app.DB.QueryRow(ctx, `SELECT id FROM accounts WHERE lower(name) = lower($1) AND server_id IS NULL`, name).Scan(&id); err != nil {
		return fmt.Errorf("there is no account with the name %q. Accounts that use a media server password are changed there", name)
	}
	pw := vault.Readable(4, 5)
	if _, err := app.DB.Exec(ctx, `UPDATE accounts SET pass_hash = $2, temporary = true, disabled = false, totp_enc = NULL, totp_backup = '{}' WHERE id = $1`, id, vault.HashPassword(pw)); err != nil {
		return err
	}
	if _, err := app.DB.Exec(ctx, `DELETE FROM sessions WHERE account_id = $1`, id); err != nil {
		return err
	}
	app.Audit(ctx, id, name, "password.reset", "on the server", "")
	box("New temporary password", "Name       "+name, "Password   "+pw, "", "You choose your own password right after you sign in.", "Two-step sign-in is off for this account now.")
	return nil
}

/* ---------- the encryption key ---------- */

func checkKey(ctx context.Context, app *core.App) error {
	var have string
	if ok, err := app.DB.Get(ctx, "key-check", &have); err != nil {
		return err
	} else if !ok {
		return app.DB.Put(ctx, "key-check", app.KeyCheck())
	}
	if have == app.KeyCheck() {
		return nil
	}
	return errors.New(`SECRET_KEY is not the key that this database was made with.

  Put the old key back in .env. If it was never set there, leave SECRET_KEY
  empty: Jellynfo then uses the key in its data folder.

  Is the old key lost? Your history is safe, only stored secrets are gone:
      docker compose run --rm app accept-new-key
  After that, connect your server and your alerts again.`)
}

func acceptKey(ctx context.Context, app *core.App) error {
	for _, q := range []string{`DELETE FROM sessions`, `DELETE FROM api_keys`, `UPDATE accounts SET totp_enc = NULL, totp_backup = '{}'`, `UPDATE webhooks SET enabled = false`, `DELETE FROM settings WHERE key = 'geo'`} {
		if _, err := app.DB.Exec(ctx, q); err != nil {
			return err
		}
	}
	if err := app.DB.Put(ctx, "key-check", app.KeyCheck()); err != nil {
		return err
	}
	app.Audit(ctx, 0, "server", "key.replaced", "", "")
	fmt.Println("The new key is in use. Start Jellynfo and connect your server again. Two-step sign-in is off, and API keys have to be made again.")
	return nil
}

/* ---------- other commands ---------- */

func restore(ctx context.Context, app *core.App, args []string) error {
	if len(args) != 1 {
		return errors.New("tell which backup: jellynfo restore FILE")
	}
	p := args[0]
	if q, err := app.BackupPath(filepath.Base(p)); err == nil && !strings.Contains(p, "/") {
		p = q
	}
	at, _, err := core.ReadHead(p)
	if err != nil {
		return err
	}
	if _, err := app.Backup(ctx, nil, "before"); err != nil {
		return err
	}
	if err := app.RestoreOffline(ctx, p); err != nil {
		return err
	}
	if err := app.DB.Put(ctx, "key-check", app.KeyCheck()); err != nil {
		return err
	}
	fmt.Printf("The backup of %s is back. Restart Jellynfo now: docker compose restart app\n", at.In(app.DB.Settings().Location()).Format("2 January 2006 15:04"))
	return nil
}

// connectFromEnv connects the server from .env, once, while there is none.
func connectFromEnv(ctx context.Context, app *core.App) {
	cfg := app.Cfg
	if cfg.JellyfinURL == "" || cfg.JellyfinAPIKey == "" || len(app.Servers()) > 0 {
		return
	}
	base, err := jelly.CleanURL(cfg.JellyfinURL)
	if err != nil {
		slog.Error("JELLYFIN_URL is not a web address")
		return
	}
	public := ""
	if cfg.JellyfinPublicURL != "" {
		if public, err = jelly.CleanURL(cfg.JellyfinPublicURL); err != nil {
			slog.Error("JELLYFIN_PUBLIC_URL is not a web address")
		}
	}
	for try := range 20 { // the media server may still be starting
		c, _, err := jelly.Detect(ctx, base, false, config.Version)
		if err == nil {
			if _, err = app.Connect(ctx, core.Connection{Kind: c.Kind, URL: c.Base, PublicURL: public, Token: cfg.JellyfinAPIKey}); err != nil {
				slog.Error("Can't connect the server from .env", "error", err)
			}
			return
		}
		if try == 0 {
			slog.Warn("The server from .env does not answer yet", "error", jelly.Plain(err))
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(15 * time.Second):
		}
	}
}
