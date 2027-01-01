package web

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"jellynfo/internal/config"
	"jellynfo/internal/core"
	"jellynfo/internal/jelly"
	"jellynfo/internal/store"
	"jellynfo/internal/vault"
)

func (s *Server) routes(m *http.ServeMux) {
	h := func(p string, l level, f http.HandlerFunc) { m.HandleFunc(p, s.need(l, f)) }
	j := func(p string, l level, f func(*http.Request) (any, error)) { h(p, l, s.answer(f)) }

	m.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		c, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		if err := s.DB.Ping(c); err != nil {
			http.Error(w, "the database does not answer", http.StatusServiceUnavailable)
			return
		}
		io.WriteString(w, "ok\n")
	})

	h("GET /api/start", anyone, s.start)
	h("POST /api/signin", anyone, s.signIn)
	h("POST /api/signout", starting, s.signOut)
	h("POST /api/forget", anyone, s.forget)
	h("POST /api/me/first-password", starting, s.firstPassword)

	j("GET /api/me", signedIn, s.me)
	j("PUT /api/me/prefs", signedIn, s.savePrefs)
	h("POST /api/me/password", signedIn, s.changePassword)
	j("POST /api/me/confirm", signedIn, s.confirmMe)
	j("GET /api/me/confirmed", careful, func(*http.Request) (any, error) { return nil, nil })
	j("POST /api/me/totp", signedIn, s.totpStart)
	j("POST /api/me/totp/confirm", signedIn, s.totpConfirm)
	j("POST /api/me/totp/off", signedIn, s.totpOff)
	j("GET /api/me/sessions", signedIn, s.sessions)
	j("DELETE /api/me/sessions/{id}", signedIn, s.endSession)

	h("GET /api/data/titles", signedIn, s.titles)
	h("GET /api/data/states", signedIn, s.states)
	h("GET /api/data/files", signedIn, s.files)
	h("GET /api/data/plays/{year}", signedIn, s.plays)
	h("GET /api/events", signedIn, s.events)
	j("GET /api/title/{id}", signedIn, s.title)
	j("GET /api/play/{id}", signedIn, s.play)
	j("GET /api/marks", signedIn, s.marks)
	j("GET /api/find", signedIn, s.findEpisodes)
	h("GET /api/export/history.csv", signedIn, s.exportCSV)
	h("GET /go/{id}", signedIn, s.goTo)
	h("GET /img/{type}/{id}", signedIn, s.image)
	h("GET /img/person/{id}", signedIn, s.face)

	j("POST /api/servers/check", adminsOnly, s.serverCheck)
	j("POST /api/servers/quick", adminsOnly, s.quickStart)
	j("POST /api/servers/quick/{ref}", adminsOnly, s.quickState)
	j("POST /api/servers", adminsOnly, s.serverAdd)
	j("GET /api/servers", adminsOnly, s.serverList)
	j("PATCH /api/servers/{id}", adminsOnly, s.serverEdit)
	j("DELETE /api/servers/{id}", careful, s.serverDrop)
	j("PATCH /api/people/{id}", adminsOnly, s.personEdit)
	j("PATCH /api/libraries/{id}", adminsOnly, s.libraryEdit)
	j("DELETE /api/libraries/{id}", adminsOnly, s.libraryDrop)
	j("PATCH /api/devices/{id}", adminsOnly, s.deviceEdit)
	j("POST /api/plays/delete", adminsOnly, s.playsDrop)
	j("GET /api/plays/unlinked", adminsOnly, s.unlinked)
	j("GET /api/find/playable", adminsOnly, s.findPlayable)
	j("POST /api/plays/relink", adminsOnly, s.relink)
	j("POST /api/titles/{id}/refresh", adminsOnly, s.titleRefresh)
	j("DELETE /api/titles/{id}", adminsOnly, s.titleDrop)
	j("GET /api/geo/{ip}", adminsOnly, s.locate)

	j("GET /api/settings", adminsOnly, s.settings)
	j("PUT /api/settings", adminsOnly, s.settingsSave)
	j("GET /api/tasks", adminsOnly, func(*http.Request) (any, error) { return s.App.Tasks.All(), nil })
	j("POST /api/tasks/{key}/run", adminsOnly, s.taskRun)
	j("POST /api/tasks/{key}/stop", adminsOnly, s.taskStop)
	j("GET /api/tasks/runs", adminsOnly, s.taskRuns)
	j("GET /api/tasks/runs/{id}", adminsOnly, s.taskLog)
	j("POST /api/import/jellystat", adminsOnly, s.importLive)
	h("POST /api/upload/jellystat", adminsOnly, s.upload(s.importFile))
	j("GET /api/backups", adminsOnly, func(*http.Request) (any, error) { return s.App.Backups(), nil })
	j("POST /api/backups", adminsOnly, s.backupNow)
	h("GET /api/backups/{name}", careful, s.backupGet)
	j("POST /api/backups/{name}/restore", adminsOnly, s.backupRestore)
	j("DELETE /api/backups/{name}", careful, s.backupDrop)
	h("POST /api/upload/backup", adminsOnly, s.upload(s.backupUpload))

	j("GET /api/webhooks", adminsOnly, s.hooks)
	j("POST /api/webhooks", careful, s.hookSave)
	j("PUT /api/webhooks/{id}", adminsOnly, s.hookSave)
	j("DELETE /api/webhooks/{id}", adminsOnly, s.drop("webhooks"))
	j("POST /api/webhooks/{id}/test", adminsOnly, s.hookTest)
	j("GET /api/keys", adminsOnly, s.keys)
	j("POST /api/keys", careful, s.keyAdd)
	j("DELETE /api/keys/{id}", adminsOnly, s.drop("api_keys"))
	j("GET /api/accounts", adminsOnly, s.accounts)
	j("POST /api/accounts", careful, s.accountAdd)
	j("PATCH /api/accounts/{id}", careful, s.accountEdit)
	j("POST /api/accounts/{id}/password", careful, s.accountPassword)
	j("DELETE /api/accounts/{id}", careful, s.accountDrop)
	j("GET /api/audit", adminsOnly, s.auditList)
	j("GET /api/about", signedIn, s.about)

	j("GET /api/reports/fields", signedIn, func(*http.Request) (any, error) { return s.Reports.Fields(), nil })
	j("GET /api/reports", signedIn, s.reports)
	j("POST /api/reports", adminsOnly, s.reportSave)
	j("PUT /api/reports/{id}", adminsOnly, s.reportSave)
	j("DELETE /api/reports/{id}", adminsOnly, s.drop("reports"))
	j("POST /api/reports/preview", signedIn, s.reportPreview)
	h("GET /api/reports/{id}/export/{format}", signedIn, s.reportExport)
	j("GET /api/schedules", adminsOnly, s.schedules)
	j("POST /api/schedules", adminsOnly, s.scheduleSave)
	j("PUT /api/schedules/{id}", adminsOnly, s.scheduleSave)
	j("DELETE /api/schedules/{id}", adminsOnly, s.drop("report_schedules"))
	j("POST /api/schedules/{id}/send", adminsOnly, s.scheduleSend)

	// For other programs, with an API key. The addresses stay the same.
	j("GET /api/v1/live", reading, func(r *http.Request) (any, error) { return s.v1Live(r) })
	j("GET /api/v1/summary", reading, s.v1Summary)
	j("GET /api/v1/history", reading, s.v1History)
	j("GET /api/v1/titles", reading, s.v1Titles)
	j("GET /api/v1/people", reading, s.v1People)
	j("GET /api/v1/libraries", reading, s.v1Libraries)
	j("POST /api/v1/tasks/{key}", acting, s.v1Task)

	m.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		fail(w, http.StatusNotFound, "There is nothing at this address")
	})
	m.Handle("/", s.static)
}

func (s *Server) note(r *http.Request, action, detail string) {
	x := who(r)
	s.App.Audit(r.Context(), x.Account(), x.Name, action, detail, ipOf(r))
}

func (s *Server) drop(table string) func(*http.Request) (any, error) {
	return func(r *http.Request) (any, error) {
		t, err := s.DB.Exec(r.Context(), `DELETE FROM `+table+` WHERE id = $1`, id(r, "id"))
		if err == nil && t.RowsAffected() == 0 {
			return nil, errMissing
		}
		s.note(r, table+".deleted", r.PathValue("id"))
		return nil, err
	}
}

/* ---------- connecting a server ---------- */

type serverIn struct {
	URL       string  `json:"url"`
	PublicURL *string `json:"publicUrl"`
	Insecure  *bool   `json:"insecure"`
	Key       string  `json:"key"`
	Name      string  `json:"name"`
	Password  string  `json:"password"`
	Ref       string  `json:"ref"`
	SignIn    *bool   `json:"allowSignIn"`
}

func (in serverIn) insecure() bool { return in.Insecure != nil && *in.Insecure }

func (s *Server) detect(ctx context.Context, in serverIn) (*jelly.Client, jelly.Info, error) {
	u, err := jelly.CleanURL(in.URL)
	if err != nil {
		return nil, jelly.Info{}, bad("%s", err)
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	c, info, err := jelly.Detect(ctx, u, in.insecure(), config.Version)
	if err != nil {
		return nil, info, oops{status: http.StatusBadGateway, msg: jelly.Plain(err)}
	}
	return c, info, nil
}

func (s *Server) serverCheck(r *http.Request) (any, error) {
	var in serverIn
	if err := body(r, &in); err != nil {
		return nil, err
	}
	c, info, err := s.detect(r.Context(), in)
	if err != nil {
		return nil, err
	}
	return map[string]any{"kind": c.Kind, "name": info.ServerName, "version": info.Version, "url": c.Base}, nil
}

func (s *Server) publicURL(in serverIn) (string, error) {
	if in.PublicURL == nil || strings.TrimSpace(*in.PublicURL) == "" {
		return "", nil
	}
	u, err := jelly.CleanURL(*in.PublicURL)
	if err != nil {
		return "", bad("The address for links is not a web address")
	}
	return u, nil
}

type quickRef struct {
	c      *jelly.Client
	secret string
	in     serverIn
}

func (s *Server) quickStart(r *http.Request) (any, error) {
	var in serverIn
	if err := body(r, &in); err != nil {
		return nil, err
	}
	c, _, err := s.detect(r.Context(), in)
	if err != nil {
		return nil, err
	}
	if c.Kind != jelly.Jellyfin {
		return nil, bad("Only Jellyfin has Quick Connect. Use a password or an API key")
	}
	q, err := c.QuickStart(r.Context())
	if err != nil {
		return nil, bad("Quick Connect is switched off on this server. Use a password or an API key")
	}
	ref := vault.Token(18)
	s.quick.put("quick:"+ref, quickRef{c, q.Secret, in}, 10*time.Minute)
	return map[string]string{"ref": ref, "code": q.Code}, nil
}

func (s *Server) quickState(r *http.Request) (any, error) {
	k := "quick:" + r.PathValue("ref")
	q, ok := s.quick.get(k).(quickRef)
	if !ok {
		return nil, bad("This code is no longer valid. Ask for a new one")
	}
	st, err := q.c.QuickState(r.Context(), q.secret)
	if err != nil {
		return nil, oops{status: http.StatusBadGateway, msg: jelly.Plain(err)}
	}
	if !st.Authenticated {
		return map[string]bool{"waiting": true}, nil
	}
	s.quick.drop(k)
	got, err := q.c.QuickFinish(r.Context(), q.secret)
	if err != nil {
		return nil, oops{status: http.StatusBadGateway, msg: jelly.Plain(err)}
	}
	return s.finishSignIn(r, q.c, got, q.in)
}

// finishSignIn swaps an administrator's session for a key of our own, so the
// password is used once and never stored.
func (s *Server) finishSignIn(r *http.Request, c *jelly.Client, got jelly.SignIn, in serverIn) (any, error) {
	c.Token = got.AccessToken
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		x := *c
		x.Token = got.AccessToken
		x.SignOut(ctx)
	}()
	if !got.User.Policy.IsAdministrator {
		return nil, bad("%s is not an administrator on this server. Jellynfo needs one to read the sessions of everyone", got.User.Name)
	}
	key, err := c.OwnKey(r.Context())
	if err != nil {
		return nil, oops{status: http.StatusBadGateway, msg: "The server did not make an API key. " + jelly.Plain(err)}
	}
	return s.connect(r, c, key, true, in)
}

func (s *Server) connect(r *http.Request, c *jelly.Client, key string, owned bool, in serverIn) (any, error) {
	pub, err := s.publicURL(in)
	if err != nil {
		return nil, err
	}
	n, err := s.App.Connect(r.Context(), core.Connection{Kind: c.Kind, URL: c.Base, PublicURL: pub, Token: key, Insecure: in.insecure(), Owned: owned})
	if err != nil {
		return nil, bad("%s", err)
	}
	s.note(r, "server.connected", c.Base)
	return map[string]int{"id": n}, nil
}

func (s *Server) serverAdd(r *http.Request) (any, error) {
	var in serverIn
	if err := body(r, &in); err != nil {
		return nil, err
	}
	c, _, err := s.detect(r.Context(), in)
	if err != nil {
		return nil, err
	}
	if in.Key != "" {
		return s.connect(r, c, strings.TrimSpace(in.Key), false, in)
	}
	if in.Name == "" {
		return nil, bad("Enter an API key, or the name and password of an administrator")
	}
	got, err := c.SignIn(r.Context(), in.Name, in.Password)
	if err != nil {
		if jelly.Refused(err) {
			return nil, bad("The server did not accept this name and password")
		}
		return nil, oops{status: http.StatusBadGateway, msg: jelly.Plain(err)}
	}
	return s.finishSignIn(r, c, got, in)
}

func (s *Server) serverList(r *http.Request) (any, error) {
	out := []map[string]any{}
	for _, v := range s.App.Servers() {
		st := v.Status()
		var synced *int64
		var owned bool
		s.DB.QueryRow(r.Context(), `SELECT extract(epoch FROM synced_at)::bigint, token_owned FROM servers WHERE id = $1`, v.ID).Scan(&synced, &owned)
		out = append(out, map[string]any{"id": v.ID, "name": v.Name, "kind": v.Kind, "version": v.Version, "url": v.URL, "publicUrl": v.PublicURL, "insecure": v.Insecure, "allowSignIn": v.AllowSignIn, "online": st.Online, "problem": st.Problem, "synced": synced, "owned": owned})
	}
	return out, nil
}

func (s *Server) serverEdit(r *http.Request) (any, error) {
	var in serverIn
	if err := body(r, &in); err != nil {
		return nil, err
	}
	v := s.App.Server(id(r, "id"))
	if v == nil {
		return nil, errMissing
	}
	u, pub, ins, sign := v.URL, v.PublicURL, v.Insecure, v.AllowSignIn
	var err error
	if in.URL != "" {
		if u, err = jelly.CleanURL(in.URL); err != nil {
			return nil, bad("%s", err)
		}
	}
	if in.Insecure != nil {
		ins = *in.Insecure
	}
	if in.PublicURL != nil {
		if pub, err = s.publicURL(in); err != nil {
			return nil, err
		}
		if pub == "" {
			pub = u
		}
	}
	if in.SignIn != nil {
		sign = *in.SignIn
	}
	token := v.Client.Token
	if in.Key != "" {
		token = strings.TrimSpace(in.Key)
	}
	if (u != v.URL || ins && !v.Insecure) && in.Key == "" && !who(r).Sure() {
		return nil, errSure // the stored key is about to go somewhere else
	}
	if u != v.URL || in.Key != "" || ins != v.Insecure {
		// The stored key only ever goes to the server it belongs to.
		pubInfo, err := jelly.New(v.Kind, u, "", ins, config.Version).Public(r.Context())
		if err != nil {
			return nil, oops{status: http.StatusBadGateway, msg: jelly.Plain(err)}
		}
		if pubInfo.ID != v.RemoteID {
			return nil, bad("Another server answers at this address (%s). Add it as a new server instead", pubInfo.ServerName)
		}
		if _, err := jelly.New(v.Kind, u, token, ins, config.Version).Admin(r.Context()); err != nil {
			return nil, oops{status: http.StatusBadGateway, msg: jelly.Plain(err)}
		}
	}
	if _, err := s.DB.Exec(r.Context(), `UPDATE servers SET url = $2, public_url = $3, insecure_tls = $4, allow_sign_in = $5, token_enc = $6 WHERE id = $1`, v.ID, u, pub, ins, sign, s.App.SealToken(v.RemoteID, token)); err != nil {
		return nil, err
	}
	s.note(r, "server.changed", v.Name)
	return nil, s.App.LoadServer(r.Context(), v.ID)
}

func (s *Server) serverDrop(r *http.Request) (any, error) {
	v := s.App.Server(id(r, "id"))
	if v == nil {
		return nil, errMissing
	}
	s.App.UnloadServer(v.ID)
	if _, err := s.DB.Exec(r.Context(), `DELETE FROM servers WHERE id = $1`, v.ID); err != nil {
		return nil, err
	}
	s.note(r, "server.removed", v.Name)
	s.App.Changed()
	return nil, nil
}

/* ---------- people, libraries, devices, plays, titles ---------- */

func (s *Server) personEdit(r *http.Request) (any, error) {
	var in struct{ Tracked bool }
	if err := body(r, &in); err != nil {
		return nil, err
	}
	t, err := s.DB.Exec(r.Context(), `UPDATE people SET tracked = $2 WHERE id = $1`, id(r, "id"), in.Tracked)
	if err == nil && t.RowsAffected() == 0 {
		return nil, errMissing
	}
	s.App.Changed()
	return nil, err
}

func (s *Server) libraryEdit(r *http.Request) (any, error) {
	var in struct{ Tracked bool }
	if err := body(r, &in); err != nil {
		return nil, err
	}
	t, err := s.DB.Exec(r.Context(), `UPDATE libraries SET tracked = $2 WHERE id = $1`, id(r, "id"), in.Tracked)
	if err == nil && t.RowsAffected() == 0 {
		return nil, errMissing
	}
	s.App.Changed()
	return nil, err
}

// libraryDrop forgets a library that is no longer on the server, or the titles
// in it that are gone. ?plays=1 also deletes what was watched from it.
func (s *Server) libraryDrop(r *http.Request) (any, error) {
	ctx, n := r.Context(), id(r, "id")
	if r.URL.Query().Get("plays") == "1" {
		if _, err := s.DB.Exec(ctx, `DELETE FROM plays WHERE item_id IN (SELECT id FROM items WHERE library_id = $1 AND removed_at IS NOT NULL)`, n); err != nil {
			return nil, err
		}
	} else if err := s.keepNames(ctx, `library_id = $1 AND removed_at IS NOT NULL`, n); err != nil {
		return nil, err
	}
	t, err := s.DB.Exec(ctx, `DELETE FROM items WHERE library_id = $1 AND removed_at IS NOT NULL`, n)
	if err != nil {
		return nil, err
	}
	if _, err := s.DB.Exec(ctx, `DELETE FROM libraries WHERE id = $1 AND removed_at IS NOT NULL`, n); err != nil {
		return nil, err
	}
	s.note(r, "library.cleaned", fmt.Sprintf("%d removed titles", t.RowsAffected()))
	s.App.Changed()
	return map[string]int64{"titles": t.RowsAffected()}, nil
}

// keepNames writes the names of titles into their plays before the titles go.
func (s *Server) keepNames(ctx context.Context, where string, arg any) error {
	_, err := s.DB.Exec(ctx, `UPDATE plays p SET item_name = i.name, top_name = coalesce(t.name, i.name), runtime_s = greatest(p.runtime_s, i.runtime_s), remote_item = '' FROM (SELECT * FROM items WHERE `+where+`) i LEFT JOIN items t ON t.id = i.top_id WHERE p.item_id = i.id`, arg)
	return err
}

func (s *Server) deviceEdit(r *http.Request) (any, error) {
	var in struct{ Name, Shape string }
	if err := body(r, &in); err != nil {
		return nil, err
	}
	switch in.Shape {
	case "tv", "phone", "tablet", "laptop", "speaker":
	default:
		return nil, bad("Choose what kind of device this is")
	}
	t, err := s.DB.Exec(r.Context(), `UPDATE devices SET own_name = CASE WHEN $2 = name THEN '' ELSE $2 END, shape = $3 WHERE id = $1`, id(r, "id"), clip(strings.TrimSpace(in.Name), 80), in.Shape)
	if err == nil && t.RowsAffected() == 0 {
		return nil, errMissing
	}
	s.App.Changed()
	return nil, err
}

func (s *Server) playsDrop(r *http.Request) (any, error) {
	var in struct{ IDs []int64 }
	if err := body(r, &in); err != nil {
		return nil, err
	}
	if len(in.IDs) == 0 || len(in.IDs) > 20000 {
		return nil, bad("Choose what to delete")
	}
	t, err := s.DB.Exec(r.Context(), `DELETE FROM plays WHERE id = ANY($1) AND ended_at IS NOT NULL`, in.IDs)
	if err != nil {
		return nil, err
	}
	if err := s.DB.MarkRepeats(r.Context()); err != nil {
		return nil, err
	}
	s.note(r, "plays.deleted", fmt.Sprintf("%d plays", t.RowsAffected()))
	s.App.Changed()
	return map[string]int64{"deleted": t.RowsAffected()}, nil
}

// unlinked lists what was played but is not in the library: titles that were
// replaced by another file, or came with an import. With a suggestion for each.
func (s *Server) unlinked(r *http.Request) (any, error) {
	return s.DB.List(r.Context(), `
		WITH u AS (
			SELECT coalesce(p.item_id, 0) AS item, max(coalesce(i.name, p.item_name)) AS name, max(coalesce(t.name, p.top_name)) AS top, max(p.kind) AS kind, max(i.season_no) AS season, max(i.episode_no) AS episode,
				count(*) AS plays, extract(epoch FROM max(p.started_at))::bigint AS last, max(p.server_id) AS server
			FROM plays p LEFT JOIN items i ON i.id = p.item_id LEFT JOIN items t ON t.id = i.top_id
			WHERE p.ended_at IS NOT NULL AND (p.item_id IS NULL OR i.removed_at IS NOT NULL) GROUP BY coalesce(p.item_id, 0), CASE WHEN p.item_id IS NULL THEN p.top_name || '|' || p.item_name ELSE '' END ORDER BY count(*) DESC LIMIT 300)
		SELECT u.*, (SELECT json_build_object('id', n.id, 'name', n.name, 'year', n.year) FROM items n LEFT JOIN items nt ON nt.id = n.top_id
			WHERE n.server_id = u.server AND n.removed_at IS NULL AND ((u.kind = 'show' AND n.type = 'episode' AND n.season_no = u.season AND n.episode_no = u.episode AND plain(nt.name) = plain(u.top)) OR (u.kind <> 'show' AND n.type IN ('movie', 'track', 'video') AND plain(n.name) = plain(u.name))) LIMIT 1) AS suggestion
		FROM u`)
}

// relink moves the plays of a missing title to one that is in the library.
func (s *Server) relink(r *http.Request) (any, error) {
	var in struct {
		From      int64
		Name, Top string
		To        int64
	}
	if err := body(r, &in); err != nil {
		return nil, err
	}
	ctx := r.Context()
	var kind string
	if err := s.DB.QueryRow(ctx, `SELECT kind FROM items WHERE id = $1 AND type NOT IN ('series', 'season', 'album')`, in.To).Scan(&kind); err != nil {
		return nil, bad("Choose a movie, an episode or a track to link to")
	}
	t, err := s.DB.Exec(ctx, `UPDATE plays p SET item_id = n.id, remote_item = n.remote_id, kind = n.kind, runtime_s = n.runtime_s, pct = CASE WHEN n.runtime_s > 0 THEN least(100, greatest(p.position_s, p.watched_s) * 100.0 / n.runtime_s) ELSE p.pct END,
			finished = n.runtime_s > 0 AND greatest(p.position_s, p.watched_s) * 100.0 / n.runtime_s >= $5
		FROM items n WHERE n.id = $1 AND (($2 > 0 AND p.item_id = $2) OR ($2 = 0 AND p.item_id IS NULL AND p.item_name = $3 AND p.top_name = $4))`, in.To, in.From, in.Name, in.Top, s.DB.Settings().FinishedPct)
	if err != nil {
		return nil, err
	}
	if err := s.DB.MarkRepeats(ctx); err != nil {
		return nil, err
	}
	s.note(r, "plays.linked", fmt.Sprintf("%d plays", t.RowsAffected()))
	s.App.Changed()
	return map[string]int64{"plays": t.RowsAffected()}, nil
}

func (s *Server) titleRefresh(r *http.Request) (any, error) {
	var server int
	var remote string
	if err := s.DB.QueryRow(r.Context(), `SELECT server_id, remote_id FROM items WHERE id = $1`, id(r, "id")).Scan(&server, &remote); err != nil {
		return nil, err
	}
	v := s.App.Server(server)
	if v == nil {
		return nil, errMissing
	}
	if err := s.App.FetchItem(r.Context(), v, remote); err != nil {
		var je *jelly.Error
		if errors.As(err, &je) && je.Status == 404 {
			return nil, bad("%s no longer has this title", v.Name)
		}
		return nil, oops{status: http.StatusBadGateway, msg: jelly.Plain(err)}
	}
	s.App.Changed()
	return nil, nil
}

// titleDrop forgets a title that is no longer on the server. It can't delete
// anything from the server itself.
func (s *Server) titleDrop(r *http.Request) (any, error) {
	ctx, n := r.Context(), id(r, "id")
	var name string
	if err := s.DB.QueryRow(ctx, `SELECT name FROM items WHERE id = $1 AND removed_at IS NOT NULL`, n).Scan(&name); err != nil {
		return nil, bad("Only titles that are no longer on the server can be removed here")
	}
	if r.URL.Query().Get("plays") == "1" {
		if _, err := s.DB.Exec(ctx, `DELETE FROM plays WHERE item_id IN (SELECT id FROM items WHERE id = $1 OR top_id = $1)`, n); err != nil {
			return nil, err
		}
	} else if err := s.keepNames(ctx, `id = $1 OR top_id = $1`, n); err != nil {
		return nil, err
	}
	if _, err := s.DB.Exec(ctx, `DELETE FROM items WHERE id = $1 OR top_id = $1`, n); err != nil {
		return nil, err
	}
	s.note(r, "title.removed", name)
	s.App.Changed()
	return nil, nil
}

func (s *Server) locate(r *http.Request) (any, error) {
	p, err := s.App.Locate(r.Context(), r.PathValue("ip"))
	if errors.Is(err, core.ErrNoGeo) {
		return nil, oops{status: http.StatusConflict, msg: err.Error()}
	}
	if err != nil {
		return nil, bad("%s", err)
	}
	return p, nil
}

/* ---------- settings and tasks ---------- */

func (s *Server) settings(r *http.Request) (any, error) {
	set := s.DB.Settings()
	b, _ := json.Marshal(set)
	var m map[string]any
	json.Unmarshal(b, &m)
	acc, key := s.App.GeoKeys(r.Context())
	m["geoAccount"], m["geoReady"] = acc, acc != "" && key != ""
	m["canCheckUpdates"] = core.UpdateRepo != ""
	return m, nil
}

func (s *Server) settingsSave(r *http.Request) (any, error) {
	set := s.DB.Settings()
	var in struct {
		GeoKey *string `json:"geoKey"`
	}
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") || json.Unmarshal(raw, &set) != nil || json.Unmarshal(raw, &in) != nil {
		return nil, bad("The request is not complete")
	}
	if set.PublicURL != "" {
		if set.PublicURL, err = jelly.CleanURL(set.PublicURL); err != nil {
			return nil, bad("The address of Jellynfo is not a web address")
		}
	}
	for i, x := range set.HomeRanges {
		p, err := config.ParsePrefix(x)
		if err != nil {
			return nil, bad("%q is not an address or a range such as 203.0.113.0/24", x)
		}
		set.HomeRanges[i] = p.String()
	}
	old := s.DB.Settings()
	if err := s.DB.SaveSettings(r.Context(), set); err != nil {
		return nil, bad("%s", err)
	}
	if in.GeoKey != nil {
		if err := s.App.SaveGeoKey(r.Context(), strings.TrimSpace(*in.GeoKey)); err != nil {
			return nil, err
		}
	}
	if old.FinishedPct != set.FinishedPct || old.TimeZone != set.TimeZone || old.DayStart != set.DayStart {
		s.App.Changed()
	}
	s.note(r, "settings.changed", "")
	return s.settings(r)
}

func (s *Server) taskRun(r *http.Request) (any, error) {
	k := r.PathValue("key")
	if err := s.App.Tasks.Run(k, "by "+who(r).Name); err != nil {
		if errors.Is(err, core.ErrBusy) {
			return nil, err
		}
		return nil, bad("%s", err)
	}
	return nil, nil
}

func (s *Server) taskStop(r *http.Request) (any, error) {
	if !s.App.Tasks.Stop(r.PathValue("key")) {
		return nil, bad("This task is not running")
	}
	return nil, nil
}

func (s *Server) taskRuns(r *http.Request) (any, error) {
	return s.DB.List(r.Context(), `SELECT id, task, reason, status, summary, extract(epoch FROM started_at)::bigint AS started, extract(epoch FROM ended_at)::bigint AS ended FROM task_runs WHERE $1 = '' OR task = $1 ORDER BY started_at DESC LIMIT 60`, r.URL.Query().Get("task"))
}

func (s *Server) taskLog(r *http.Request) (any, error) {
	return s.DB.One(r.Context(), `SELECT id, task, reason, status, summary, log, extract(epoch FROM started_at)::bigint AS started, extract(epoch FROM ended_at)::bigint AS ended FROM task_runs WHERE id = $1`, id(r, "id"))
}

/* ---------- imports and backups ---------- */

func (s *Server) importServer(n int) (*core.Server, error) {
	if n == 0 {
		if l := s.App.Servers(); len(l) == 1 {
			return l[0], nil
		}
	}
	if v := s.App.Server(n); v != nil {
		return v, nil
	}
	return nil, bad("Choose which server this history belongs to")
}

func (s *Server) importLive(r *http.Request) (any, error) {
	var in struct {
		Server   int
		URL, Key string
	}
	if err := body(r, &in); err != nil {
		return nil, err
	}
	v, err := s.importServer(in.Server)
	if err != nil {
		return nil, err
	}
	u, err := jelly.CleanURL(in.URL)
	if err != nil {
		return nil, bad("Enter the address of Jellystat, for example http://10.0.0.10:3000")
	}
	if in.Key = strings.TrimSpace(in.Key); in.Key == "" {
		return nil, bad("Enter an API key. You can make one in Jellystat under Settings, API Key")
	}
	s.note(r, "import", "Jellystat")
	return nil, s.App.Tasks.RunFunc("import", "by "+who(r).Name, func(ctx context.Context, run *core.Run) error {
		return s.App.ImportJellystatLive(ctx, run, v, u, in.Key)
	})
}

const maxUpload = 4 << 30

// receive stores an uploaded file in the data folder. The name of the upload is
// never used.
func (s *Server) receive(w http.ResponseWriter, r *http.Request, end string) (string, error) {
	http.NewResponseController(w).SetReadDeadline(time.Now().Add(2 * time.Hour))
	dir := filepath.Join(s.App.Cfg.DataDir, "tmp")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	f, err := os.CreateTemp(dir, "upload-*"+end)
	if err != nil {
		return "", err
	}
	defer f.Close()
	n, err := io.Copy(f, io.LimitReader(r.Body, maxUpload+1))
	if err == nil && n > maxUpload {
		err = bad("This file is larger than 4 GB")
	}
	if err == nil && n == 0 {
		err = bad("The file is empty")
	}
	if err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

func (s *Server) upload(f func(http.ResponseWriter, *http.Request) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.answer(func(r *http.Request) (any, error) { return f(w, r) })(w, r)
	}
}

func (s *Server) importFile(w http.ResponseWriter, r *http.Request) (any, error) {
	n, _ := strconv.Atoi(r.URL.Query().Get("server"))
	v, err := s.importServer(n)
	if err != nil {
		return nil, err
	}
	p, err := s.receive(w, r, ".json")
	if err != nil {
		return nil, err
	}
	s.note(r, "import", "Jellystat backup file")
	err = s.App.Tasks.RunFunc("import", "by "+who(r).Name, func(ctx context.Context, run *core.Run) error {
		defer os.Remove(p)
		return s.App.ImportJellystatFile(ctx, run, v, p)
	})
	if err != nil {
		os.Remove(p)
	}
	return nil, err
}

func (s *Server) backupNow(r *http.Request) (any, error) {
	s.note(r, "backup", "")
	return nil, s.App.Tasks.RunFunc("backup", "by "+who(r).Name, func(ctx context.Context, run *core.Run) error {
		_, err := s.App.Backup(ctx, run, "manual")
		return err
	})
}

func (s *Server) backupGet(w http.ResponseWriter, r *http.Request) {
	p, err := s.App.BackupPath(r.PathValue("name"))
	if err != nil {
		fail(w, http.StatusNotFound, err.Error())
		return
	}
	s.note(r, "backup.downloaded", r.PathValue("name"))
	http.NewResponseController(w).SetWriteDeadline(time.Time{})
	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+r.PathValue("name")+`"`)
	http.ServeFile(w, r, p)
}

func (s *Server) backupRestore(r *http.Request) (any, error) {
	x := who(r)
	p, err := s.App.BackupPath(r.PathValue("name"))
	if err != nil {
		return nil, bad("%s", err)
	}
	var in struct{ Password string }
	if err := body(r, &in); err != nil {
		return nil, err
	}
	if err := s.confirm(r, x, in.Password); err != nil {
		return nil, err
	}
	keep := &core.Keeper{Name: x.Name, IP: ipOf(r), Token: x.token, Expires: x.expires}
	var hash *string
	var totp []byte
	if err := s.DB.QueryRow(r.Context(), `SELECT pass_hash, totp_enc, totp_step, totp_backup FROM accounts WHERE id = $1`, x.ID).Scan(&hash, &totp, &keep.Step, &keep.Codes); err != nil {
		return nil, err
	}
	if hash == nil {
		return nil, bad("Your account uses the password of your media server. Restore with an account that has its own password")
	}
	keep.Hash = *hash
	if totp != nil {
		if keep.TOTP, err = s.Vault.Open(core.TOTPPurpose(x.ID), totp); err != nil {
			return nil, err
		}
	}
	return nil, s.App.Tasks.RunFunc("restore", "by "+x.Name, func(ctx context.Context, run *core.Run) error {
		// First a copy of what is there now, in case this was the wrong file.
		if _, err := s.App.Backup(ctx, run, "before"); err != nil {
			return err
		}
		return s.App.Restore(ctx, run, p, keep)
	})
}

func (s *Server) backupDrop(r *http.Request) (any, error) {
	p, err := s.App.BackupPath(r.PathValue("name"))
	if err != nil {
		return nil, errMissing
	}
	s.note(r, "backup.deleted", r.PathValue("name"))
	return nil, os.Remove(p)
}

func (s *Server) backupUpload(w http.ResponseWriter, r *http.Request) (any, error) {
	p, err := s.receive(w, r, ".gz")
	if err != nil {
		return nil, err
	}
	at, _, err := core.ReadHead(p)
	if err != nil {
		os.Remove(p)
		return nil, bad("%s", err)
	}
	dir := filepath.Join(s.App.Cfg.DataDir, "backups")
	os.MkdirAll(dir, 0o700)
	name := "jellynfo-" + at.In(s.DB.Settings().Location()).Format("20060102-150405") + "-upload.jsonl.gz"
	s.note(r, "backup.uploaded", name)
	return map[string]string{"name": name}, os.Rename(p, filepath.Join(dir, name))
}

/* ---------- alerts ---------- */

type hookIn struct {
	Name     string            `json:"name"`
	Kind     string            `json:"kind"`
	Events   []string          `json:"events"`
	Server   *int              `json:"server"`
	URL      *string           `json:"url"`
	Token    *string           `json:"token"`
	Chat     *string           `json:"chat"`
	Secret   *string           `json:"secret"`
	Headers  map[string]string `json:"headers"`
	Template string            `json:"template"`
	Options  map[string]any    `json:"options"`
	Enabled  bool              `json:"enabled"`
}

func (s *Server) hooks(r *http.Request) (any, error) {
	l, err := s.DB.List(r.Context(), `SELECT id, name, kind, events, server_id AS server, hint, template, options, enabled, extract(epoch FROM sent_at)::bigint AS sent, status, error, failures FROM webhooks ORDER BY id`)
	return map[string]any{"list": l, "events": core.AlertEvents}, err
}

func (s *Server) hookSave(r *http.Request) (any, error) {
	var in hookIn
	if err := body(r, &in); err != nil {
		return nil, err
	}
	ctx, n := r.Context(), 0
	var sec, old core.HookSecret
	if r.Method == http.MethodPut {
		n = id(r, "id")
		var enc []byte
		var kind string
		if err := s.DB.QueryRow(ctx, `SELECT kind, secret_enc FROM webhooks WHERE id = $1`, n).Scan(&kind, &enc); err != nil {
			return nil, err
		}
		sec, _ = s.App.OpenHook(enc) // parts that are left out stay as they are
		if in.Kind != kind || in.URL != nil && elsewhere(sec.URL, *in.URL) {
			if !who(r).Sure() {
				return nil, errSure
			}
			old, sec = sec, core.HookSecret{} // a stored token is only for the place it was entered for
		}
	}
	set := func(to *string, from *string) {
		if from != nil {
			*to = strings.TrimSpace(*from)
		}
	}
	set(&sec.URL, in.URL)
	set(&sec.Token, in.Token)
	set(&sec.Chat, in.Chat)
	set(&sec.Secret, in.Secret)
	if in.Headers != nil {
		sec.Headers = in.Headers
	}
	hint := ""
	switch in.Kind {
	case "telegram", "pushover":
		if sec.Token == "" || sec.Chat == "" {
			return nil, bad("Enter the token and who should get the messages")
		}
		hint = map[string]string{"telegram": "api.telegram.org", "pushover": "api.pushover.net"}[in.Kind]
		sec.URL = ""
	case "generic", "discord", "slack", "ntfy", "gotify":
		u, err := url.Parse(sec.URL)
		if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
			return nil, bad("Enter the full address, starting with http:// or https://")
		}
		hint = u.Host
		if in.Kind == "gotify" && sec.Token == "" {
			return nil, bad("Gotify needs an application token")
		}
	default:
		return nil, bad("Choose where to send the messages")
	}
	if in.Name = clip(strings.TrimSpace(in.Name), 80); in.Name == "" {
		in.Name = hint
	}
	if in.Options == nil {
		in.Options = map[string]any{}
	}
	known := map[string]bool{}
	for _, e := range core.AlertEvents {
		known[e["key"]] = true
	}
	ev := []string{}
	for _, e := range in.Events {
		if known[e] {
			ev = append(ev, e)
		}
	}
	opt, _ := json.Marshal(in.Options)
	var err error
	if n == 0 {
		err = s.DB.QueryRow(ctx, `INSERT INTO webhooks (name, kind, events, server_id, secret_enc, hint, template, options, enabled) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id`,
			in.Name, in.Kind, ev, in.Server, s.App.SealHook(sec), hint, in.Template, string(opt), in.Enabled).Scan(&n)
	} else {
		_, err = s.DB.Exec(ctx, `UPDATE webhooks SET name = $2, kind = $3, events = $4, server_id = $5, secret_enc = $6, hint = $7, template = $8, options = $9, enabled = $10 WHERE id = $1`,
			n, in.Name, in.Kind, ev, in.Server, s.App.SealHook(sec), hint, in.Template, string(opt), in.Enabled)
	}
	s.note(r, "webhook.saved", in.Name)
	lost := old.Token != "" && sec.Token == "" || old.Secret != "" && sec.Secret == "" || len(old.Headers) > 0 && len(sec.Headers) == 0
	return map[string]any{"id": n, "lost": lost}, err
}

// elsewhere tells whether an address leads to another place than before, or to
// the same one without encryption.
func elsewhere(from, to string) bool {
	a, err1 := url.Parse(strings.TrimSpace(from))
	b, err2 := url.Parse(strings.TrimSpace(to))
	return err1 != nil || err2 != nil || !strings.EqualFold(a.Host, b.Host) || (a.Scheme == "https" && b.Scheme != "https")
}

func (s *Server) hookTest(r *http.Request) (any, error) {
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	err := s.App.AlertTo(ctx, id(r, "id"), core.Alert{Event: "test", Title: "Jellynfo can reach you", Text: "This is a test message. Alerts will look like this.", Link: s.DB.Settings().PublicURL, Data: map[string]any{"person": "Sam", "title": "Heat", "percent": 100, "minutes": 170}}, nil)
	if err != nil {
		return nil, bad("%s", err)
	}
	return nil, nil
}

/* ---------- keys and accounts ---------- */

func (s *Server) keys(r *http.Request) (any, error) {
	return s.DB.List(r.Context(), `SELECT k.id, k.name, k.hint, k.role, a.name AS by, a.role = 'admin' AND NOT a.disabled AS works, extract(epoch FROM k.created_at)::bigint AS created, extract(epoch FROM k.used_at)::bigint AS used, extract(epoch FROM k.expires_at)::bigint AS expires
		FROM api_keys k JOIN accounts a ON a.id = k.account_id ORDER BY k.id`)
}

func (s *Server) keyAdd(r *http.Request) (any, error) {
	var in struct {
		Name, Role string
		Days       int
	}
	if err := body(r, &in); err != nil {
		return nil, err
	}
	if in.Name = clip(strings.TrimSpace(in.Name), 80); in.Name == "" {
		return nil, bad("Give the key a name, so you know later what it is for")
	}
	if in.Role != "admin" {
		in.Role = "viewer"
	}
	var until *time.Time
	if in.Days > 0 {
		t := time.Now().AddDate(0, 0, min(in.Days, 3650))
		until = &t
	}
	k := "jnf_" + vault.Token(32)
	if _, err := s.DB.Exec(r.Context(), `INSERT INTO api_keys (name, key_hash, hint, role, expires_at, account_id) VALUES ($1, $2, $3, $4, $5, $6)`, in.Name, s.Vault.MAC("api-key", k), k[:8], in.Role, until, who(r).ID); err != nil {
		return nil, err
	}
	s.note(r, "key.made", in.Name)
	return map[string]string{"key": k}, nil
}

func (s *Server) accounts(r *http.Request) (any, error) {
	return s.DB.List(r.Context(), `SELECT a.id, a.name, a.role, a.sees_all AS "seesAll", a.temporary, a.disabled, a.person_id AS person, a.totp_enc IS NOT NULL AS totp, a.server_id AS server, extract(epoch FROM a.signed_in_at)::bigint AS seen, a.id = $1 AS me FROM accounts a ORDER BY a.server_id NULLS FIRST, a.id`, who(r).ID)
}

func (s *Server) accountAdd(r *http.Request) (any, error) {
	var in struct {
		Name, Role string
		SeesAll    bool
		Person     *int
	}
	if err := body(r, &in); err != nil {
		return nil, err
	}
	if in.Name = clip(strings.TrimSpace(in.Name), 80); len([]rune(in.Name)) < 2 {
		return nil, bad("Enter a name with at least two characters")
	}
	if in.Role != "admin" {
		in.Role = "viewer"
	}
	if in.Person != nil && *in.Person == 0 {
		in.Person = nil
	}
	pw := vault.Readable(4, 4)
	if _, err := s.DB.Exec(r.Context(), `INSERT INTO accounts (name, role, sees_all, person_id, pass_hash, temporary) VALUES ($1, $2, $3, $4, $5, true)`, in.Name, in.Role, in.SeesAll, in.Person, vault.HashPassword(pw)); err != nil {
		if store.SameName(err) {
			return nil, bad("There is an account with this name already")
		}
		return nil, err
	}
	s.note(r, "account.made", in.Name)
	return map[string]string{"password": pw}, nil
}

// changeAccounts makes one change at a time, and takes it back when no
// administrator with a password would be left. So two of them can't remove each
// other at the same moment, and nobody locks everyone out.
func (s *Server) changeAccounts(ctx context.Context, f func(tx pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, s.DB.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(5360)`); err != nil {
			return err
		}
		if err := f(tx); err != nil {
			return err
		}
		var left bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM accounts WHERE role = 'admin' AND NOT disabled AND pass_hash IS NOT NULL)`).Scan(&left); err != nil {
			return err
		}
		if !left {
			return bad("This is the only administrator with a password. Make another one first")
		}
		return nil
	})
}

func (s *Server) accountEdit(r *http.Request) (any, error) {
	var in struct {
		Role     *string
		SeesAll  *bool
		Person   *int
		Disabled *bool
		TOTPOff  bool
	}
	if err := body(r, &in); err != nil {
		return nil, err
	}
	if in.Role != nil && *in.Role != "admin" && *in.Role != "viewer" {
		return nil, bad("Choose administrator or viewer")
	}
	ctx, n := r.Context(), id(r, "id")
	var name string
	err := s.changeAccounts(ctx, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `UPDATE accounts SET role = coalesce($2, role), sees_all = coalesce($3, sees_all), person_id = CASE WHEN $4::int IS NULL THEN person_id WHEN $4 = 0 THEN NULL ELSE $4 END, disabled = coalesce($5, disabled),
				totp_enc = CASE WHEN $6 THEN NULL ELSE totp_enc END, totp_backup = CASE WHEN $6 THEN '{}' ELSE totp_backup END WHERE id = $1 RETURNING name`, n, in.Role, in.SeesAll, in.Person, in.Disabled, in.TOTPOff).Scan(&name); err != nil {
			return err
		}
		if in.Disabled == nil || !*in.Disabled {
			return nil
		}
		_, err := tx.Exec(ctx, `DELETE FROM sessions WHERE account_id = $1`, n)
		return err
	})
	if err != nil {
		return nil, err
	}
	s.note(r, "account.changed", name)
	return nil, nil
}

func (s *Server) accountPassword(r *http.Request) (any, error) {
	ctx, n := r.Context(), id(r, "id")
	if n == who(r).ID {
		return nil, bad("Change your own password under Security")
	}
	pw := vault.Readable(4, 4)
	var name string
	if err := s.DB.QueryRow(ctx, `UPDATE accounts SET pass_hash = $2, temporary = true WHERE id = $1 AND server_id IS NULL RETURNING name`, n, vault.HashPassword(pw)).Scan(&name); err != nil {
		return nil, err
	}
	if _, err := s.DB.Exec(ctx, `DELETE FROM sessions WHERE account_id = $1`, n); err != nil {
		return nil, err
	}
	s.note(r, "account.password", name)
	return map[string]string{"password": pw}, nil
}

func (s *Server) accountDrop(r *http.Request) (any, error) {
	ctx, n := r.Context(), id(r, "id")
	var name string
	if err := s.changeAccounts(ctx, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `DELETE FROM accounts WHERE id = $1 RETURNING name`, n).Scan(&name)
	}); err != nil {
		return nil, err
	}
	s.note(r, "account.deleted", name)
	return nil, nil
}

func (s *Server) auditList(r *http.Request) (any, error) {
	q := r.URL.Query()
	const mine = `(action LIKE 'signin%' OR action LIKE 'password%' OR action LIKE 'totp%' OR action LIKE 'confirm%')`
	where := map[string]string{"": "true", "in": mine, "no": "action LIKE '%.failed'", "ch": "NOT " + mine}[q.Get("show")]
	if where == "" {
		return nil, bad("Choose in, no or ch")
	}
	before, err := strconv.ParseInt(q.Get("before"), 10, 64)
	if err != nil {
		before = math.MaxInt64
	}
	return s.DB.List(r.Context(), `SELECT id, extract(epoch FROM at)::bigint AS at, account, action, detail, ip FROM audit WHERE id < $1 AND `+where+` ORDER BY id DESC LIMIT 50`, before)
}

/* ---------- about ---------- */

func (s *Server) about(r *http.Request) (any, error) {
	x := who(r)
	out := map[string]any{"version": config.Version, "started": s.App.Started.Unix(), "latest": s.App.Latest(), "canCheckUpdates": core.UpdateRepo != ""}
	counts, err := s.DB.One(r.Context(), `SELECT p.plays, p.since, (SELECT count(*) FROM items i LEFT JOIN libraries l ON l.id = i.library_id WHERE i.removed_at IS NULL AND ($2 OR coalesce(l.tracked, true))) AS items,
			CASE WHEN $1 = 0 THEN (SELECT count(*) FROM people WHERE removed_at IS NULL AND ($2 OR tracked)) END AS people,
			CASE WHEN $2 THEN pg_database_size(current_database()) END AS size, CASE WHEN $2 THEN split_part(current_setting('server_version'), ' ', 1) END AS postgres
		FROM (SELECT count(*) AS plays, extract(epoch FROM min(started_at))::bigint AS since FROM play_list WHERE ($1 = 0 OR person_id = $1) AND ($2 OR tracked)) p`, x.Scope(), x.Admin())
	if err != nil {
		return nil, err
	}
	out["counts"] = counts
	if x.Admin() {
		out["go"] = runtime.Version()
		s.shared(r)
		if p := s.unknown.Load(); p != nil {
			out["proxy"] = *p
		}
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		out["memory"], out["watching"] = m.Sys-m.HeapReleased, s.App.Bus.Count()
		out["keyFrom"] = s.App.Cfg.KeySource
		if l := s.App.Backups(); len(l) > 0 {
			out["backup"] = l[0].At
		}
	}
	return out, nil
}

/* ---------- history as a spreadsheet ---------- */

type csvRow struct {
	at    time.Time
	id    int64
	cells [18]string
}

// csvPart reads the next plays, from new to old. It asks for a few thousand at
// a time, so a slow download never holds a database connection.
func (s *Server) csvPart(ctx context.Context, x Who, before csvRow) ([]csvRow, error) {
	rows, err := s.DB.Query(ctx, `SELECT started_at, id, to_char(started_at AT TIME ZONE $3, 'YYYY-MM-DD HH24:MI'), to_char(ended_at AT TIME ZONE $3, 'YYYY-MM-DD HH24:MI'), person, title, coalesce(season_no::text, ''), coalesce(episode_no::text, ''), episode, kind, coalesce(library, ''), round(watched_s / 60.0)::text, CASE WHEN runtime_s > 0 THEN round(pct)::text ELSE '' END, CASE WHEN finished THEN 'yes' WHEN runtime_s > 0 THEN 'no' ELSE '' END, method, array_to_string(reasons, ' '), device, client, CASE WHEN away THEN 'yes' ELSE 'no' END, CASE WHEN $2 THEN ip ELSE '' END
		FROM play_list WHERE ended_at IS NOT NULL AND tracked AND ($1 = 0 OR person_id = $1) AND (started_at, id) < ($4, $5) ORDER BY started_at DESC, id DESC LIMIT 2000`, x.Scope(), x.Admin(), s.DB.Settings().Location().String(), before.at, before.id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (p csvRow, err error) {
		to := []any{&p.at, &p.id}
		for i := range p.cells {
			to = append(to, &p.cells[i])
		}
		return p, row.Scan(to...)
	})
}

func (s *Server) exportCSV(w http.ResponseWriter, r *http.Request) {
	ctx, x := r.Context(), who(r)
	leave, err := s.sheets.enter(ctx, x.handle())
	if err != nil {
		s.problem(w, r, err)
		return
	}
	defer leave()
	part, err := s.csvPart(ctx, x, csvRow{at: time.Now().AddDate(1, 0, 0)})
	if err != nil {
		s.problem(w, r, err)
		return
	}
	slow := http.NewResponseController(w)
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="jellynfo-history.csv"`)
	io.WriteString(w, "\ufeff")
	c := csv.NewWriter(w)
	c.Write([]string{"Started", "Ended", "Person", "Title", "Season", "Episode", "Episode name", "Kind", "Library", "Minutes watched", "Percent", "Finished", "Method", "Why transcoded", "Device", "App", "Away from home", "Address"})
	for len(part) > 0 {
		for _, p := range part {
			for i := range p.cells {
				p.cells[i] = core.SafeCell(p.cells[i])
			}
			c.Write(p.cells[:])
		}
		slow.SetWriteDeadline(time.Now().Add(time.Minute))
		if c.Flush(); c.Error() != nil {
			return
		}
		if part, err = s.csvPart(ctx, x, part[len(part)-1]); err != nil {
			if ctx.Err() == nil {
				slog.Error("The download of the history stopped halfway", "error", err)
			}
			panic(http.ErrAbortHandler) // so that the browser does not take it for a complete file
		}
	}
	c.Flush()
}
