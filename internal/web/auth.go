package web

import (
	"context"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"jellynfo/internal/config"
	"jellynfo/internal/core"
	"jellynfo/internal/jelly"
	"jellynfo/internal/vault"
)

func isNoRows(err error) bool { return errors.Is(err, pgx.ErrNoRows) }

// Who is the account behind a request.
type Who struct {
	ID        int
	Name      string
	Role      string
	SeesAll   bool
	Temporary bool
	Person    *int
	Server    *int
	Local     bool // has its own password in Jellynfo
	TOTP      bool
	Session   int
	token     []byte
	expires   time.Time
	confirmed time.Time // when the password was last entered
	key       bool      // came with an API key
}

func (w Who) Admin() bool { return w.Role == "admin" }

// Sure tells whether the password was entered a short while ago. Someone who
// finds an open browser can look around, but not take over.
func (w Who) Sure() bool { return time.Since(w.confirmed) < 15*time.Minute }

// Account is the number of the account, or 0 for an API key.
func (w Who) Account() int {
	if w.key {
		return 0
	}
	return w.ID
}

func (w Who) handle() string {
	if w.key {
		return "key:" + itoa(w.ID)
	}
	return "account:" + itoa(w.ID)
}

// Scope is the person whose history this account may see: 0 for everyone.
func (w Who) Scope() int {
	if w.Admin() || w.SeesAll {
		return 0
	}
	if w.Person == nil {
		return -1 // nobody
	}
	return *w.Person
}

func who(r *http.Request) Who { w, _ := r.Context().Value(whoKey).(Who); return w }

/* ---------- cookies ---------- */

func (s *Server) cookieName(r *http.Request) string {
	if secure(r) && s.base == "" {
		return "__Host-jellynfo"
	}
	return "jellynfo"
}

func (s *Server) setCookie(w http.ResponseWriter, r *http.Request, token string, until time.Time) {
	c := &http.Cookie{Name: s.cookieName(r), Value: token, Path: s.base + "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: secure(r), Expires: until}
	if token == "" {
		c.MaxAge = -1
	}
	http.SetCookie(w, c)
}

const longest = 180 * 24 * time.Hour // nobody stays signed in longer than this

func (s *Server) startSession(ctx context.Context, w http.ResponseWriter, r *http.Request, account int) error {
	token := vault.Token(32)
	until := time.Now().AddDate(0, 0, s.DB.Settings().SessionDays)
	if _, err := s.DB.Exec(ctx, `INSERT INTO sessions (token_hash, account_id, expires_at, ip, agent) VALUES ($1, $2, $3, $4, $5)`,
		s.Vault.MAC("session", token), account, until, ipOf(r), clip(r.UserAgent(), 300)); err != nil {
		return err
	}
	if _, err := s.DB.Exec(ctx, `UPDATE accounts SET signed_in_at = now() WHERE id = $1`, account); err != nil {
		return err
	}
	if _, err := s.DB.Exec(ctx, `DELETE FROM sessions WHERE account_id = $1 AND id NOT IN (SELECT id FROM sessions WHERE account_id = $1 ORDER BY seen_at DESC, id DESC LIMIT 50)`, account); err != nil {
		return err
	}
	s.setCookie(w, r, token, until)
	return nil
}

// A browser that has signed in to an account once gets a second cookie. It opens
// nothing, but its attempts are counted apart from those of strangers. So nobody
// can keep you out by guessing at your name, also not from behind the same proxy.
const deviceCookie = "jellynfo-device"

func (s *Server) deviceMark(name, id string) string {
	return id + "." + base64.RawURLEncoding.EncodeToString(s.Vault.MAC("device", strings.ToLower(name)+"\x00"+id))
}

func (s *Server) device(r *http.Request, name string) string {
	c, err := r.Cookie(deviceCookie)
	if err != nil || len(c.Value) > 200 {
		return ""
	}
	id, _, _ := strings.Cut(c.Value, ".")
	if subtle.ConstantTimeCompare([]byte(c.Value), []byte(s.deviceMark(name, id))) != 1 {
		return ""
	}
	return id
}

func (s *Server) remember(w http.ResponseWriter, r *http.Request, name string) {
	if s.device(r, name) == "" {
		http.SetCookie(w, &http.Cookie{Name: deviceCookie, Value: s.deviceMark(name, vault.Token(16)), Path: s.base + "/api/signin", HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: secure(r), MaxAge: 400 * 24 * 3600})
	}
}

func clip(s string, n int) string {
	if len(s) > n {
		return strings.ToValidUTF8(s[:n], "")
	}
	return strings.ToValidUTF8(s, "")
}

func apiKey(r *http.Request) string {
	if k := r.Header.Get("X-Api-Key"); k != "" {
		return k
	}
	if k, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
		return k
	}
	return ""
}

// whoseKey finds the owner of an API key. Keys are 32 random bytes, so there is
// no point in guessing them, and nothing to slow down. A key only works as long
// as the administrator who made it is one.
func (s *Server) whoseKey(ctx context.Context, k string) (Who, bool) {
	x := Who{SeesAll: true, key: true}
	var used *time.Time
	err := s.DB.QueryRow(ctx, `SELECT k.id, k.name, k.role, k.used_at FROM api_keys k JOIN accounts a ON a.id = k.account_id
		WHERE k.key_hash = $1 AND (k.expires_at IS NULL OR k.expires_at > now()) AND a.role = 'admin' AND NOT a.disabled`, s.Vault.MAC("api-key", k)).Scan(&x.ID, &x.Name, &x.Role, &used)
	if err != nil {
		return Who{}, false
	}
	if used == nil || time.Since(*used) > time.Minute {
		s.DB.Exec(ctx, `UPDATE api_keys SET used_at = now() WHERE id = $1`, x.ID)
	}
	return x, true
}

// whois finds the account of a request from its cookie. Someone who is blocked
// or removed on the media server loses access here too. Without w it only looks.
func (s *Server) whois(w http.ResponseWriter, r *http.Request) (Who, bool) {
	ctx := r.Context()
	c, err := r.Cookie(s.cookieName(r))
	if err != nil || len(c.Value) < 40 || len(c.Value) > 60 {
		return Who{}, false
	}
	x := Who{token: s.Vault.MAC("session", c.Value)}
	var seen, created time.Time
	err = s.DB.QueryRow(ctx, `
		SELECT a.id, a.name, a.role, a.sees_all, a.temporary, a.person_id, a.server_id, a.pass_hash IS NOT NULL, a.totp_enc IS NOT NULL, s.id, s.seen_at, s.created_at, s.confirmed_at, s.expires_at
		FROM sessions s JOIN accounts a ON a.id = s.account_id LEFT JOIN servers v ON v.id = a.server_id
		WHERE s.token_hash = $1 AND s.expires_at > now() AND NOT a.disabled AND (a.server_id IS NULL OR
			(v.allow_sign_in AND NOT EXISTS (SELECT 1 FROM people p WHERE p.server_id = a.server_id AND p.remote_id = a.remote_id AND (p.disabled OR p.removed_at IS NOT NULL))))`, x.token).
		Scan(&x.ID, &x.Name, &x.Role, &x.SeesAll, &x.Temporary, &x.Person, &x.Server, &x.Local, &x.TOTP, &x.Session, &seen, &created, &x.confirmed, &x.expires)
	if err != nil {
		return Who{}, false
	}
	if time.Since(created) > longest {
		s.DB.Exec(ctx, `DELETE FROM sessions WHERE id = $1`, x.Session)
		return Who{}, false
	}
	if w != nil && time.Since(seen) > 10*time.Minute { // staying active keeps you signed in
		until := time.Now().AddDate(0, 0, s.DB.Settings().SessionDays)
		s.DB.Exec(ctx, `UPDATE sessions SET seen_at = now(), expires_at = $2, ip = $3 WHERE id = $1`, x.Session, until, ipOf(r))
		s.setCookie(w, r, c.Value, until)
	}
	return x, true
}

type level int

const (
	anyone     level = iota // no account needed
	starting                // signed in, maybe still with the temporary password
	signedIn                // a real session
	adminsOnly              //
	careful                 // an administrator who entered the password a short while ago
	reading                 // any API key, or an account that may see everyone
	acting                  // an administrator, or an API key that may start tasks
)

var (
	errSure = oops{http.StatusForbidden, "Enter your password to go on", "confirm"}
	errMany = oops{http.StatusTooManyRequests, "Too many things at the same time. Try again in a moment", "wait"}
)

func (s *Server) need(l level, h http.HandlerFunc) http.HandlerFunc {
	if l == anyone {
		return h
	}
	script := l == reading || l == acting
	return func(w http.ResponseWriter, r *http.Request) {
		var x Who
		var ok bool
		if k := apiKey(r); k != "" && script {
			x, ok = s.whoseKey(r.Context(), k)
		} else if x, ok = s.whois(w, r); !ok && k != "" {
			fail(w, http.StatusForbidden, "An API key only works for the addresses under /api/v1", "key")
			return
		}
		switch {
		case !ok:
			fail(w, http.StatusUnauthorized, "Sign in first", "signin")
		case x.Temporary && l != starting:
			fail(w, http.StatusForbidden, "Choose your own password first", "password")
		case (l == adminsOnly || l == careful || l == acting) && !x.Admin():
			fail(w, http.StatusForbidden, "Only an administrator can do this", "admin")
		case l == reading && x.Scope() != 0:
			fail(w, http.StatusForbidden, "This shows the history of everyone, and your account only sees its own", "admin")
		case l == careful && !x.Sure():
			fail(w, errSure.status, errSure.msg, errSure.code)
		default:
			// What an account sends is held in memory, so only a few at a time.
			if r.Method != http.MethodGet && !strings.HasPrefix(r.URL.Path, "/api/upload/") {
				if !s.open.enter(x.handle(), 12) {
					fail(w, errMany.status, errMany.msg, errMany.code)
					return
				}
				defer s.open.leave(x.handle())
			}
			h(w, r.WithContext(context.WithValue(r.Context(), whoKey, x)))
		}
	}
}

// small reads what someone sends before they are signed in. It has to be short,
// and it has to arrive soon.
func small(w http.ResponseWriter, r *http.Request, into any) error {
	c := http.NewResponseController(w)
	c.SetReadDeadline(time.Now().Add(10 * time.Second))
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	if err := body(r, into); err != nil {
		w.Header().Set("Connection", "close") // don't wait for the rest of it
		return err
	}
	// The connection is still in use: when its time runs out, the request ends.
	c.SetReadDeadline(time.Now().Add(2 * time.Minute))
	return nil
}

// check compares a password with its hash. That takes 46 MB for a moment, so
// only a few people can stand in line for it.
func (s *Server) check(hash, password string) (bool, error) {
	select {
	case s.checks <- struct{}{}:
		defer func() { <-s.checks }()
	default:
		return false, errMany
	}
	if hash == "" {
		vault.CheckNobody(password) // takes as long as a real check
		return false, nil
	}
	return vault.CheckPassword(hash, password), nil
}

/* ---------- signing in ---------- */

// Start tells the page what to show before anyone is signed in.
func (s *Server) start(w http.ResponseWriter, r *http.Request) {
	out := map[string]any{"signedIn": false}
	if x, ok := s.whois(w, r); ok {
		out["signedIn"], out["choosePassword"] = true, x.Temporary
		if x.Temporary {
			out["name"] = x.Name
		}
	} else {
		// nobody has chosen a password yet: say where the first one is
		var first bool
		_ = s.App.DB.QueryRow(r.Context(), `SELECT bool_or(temporary AND lower(name) = 'admin') AND bool_and(temporary OR pass_hash IS NULL) FROM accounts`).Scan(&first)
		out["first"] = first
	}
	list := []map[string]any{}
	for _, v := range s.App.Servers() {
		if v.AllowSignIn {
			list = append(list, map[string]any{"id": v.ID, "name": v.Name, "kind": v.Kind})
		}
	}
	out["servers"] = list
	reply(w, out)
}

func (s *Server) signIn(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name, Password, Code string
		Server               int
	}
	if err := small(w, r, &in); err != nil {
		s.problem(w, r, err)
		return
	}
	in.Name, in.Code = strings.TrimSpace(in.Name), strings.ReplaceAll(strings.TrimSpace(in.Code), " ", "")
	if in.Name == "" || in.Password == "" || len(in.Name) > 200 || len(in.Password) > 1000 || len(in.Code) > 40 {
		fail(w, http.StatusBadRequest, "Enter your name and your password")
		return
	}
	ctx, ip := r.Context(), ipOf(r)
	name := strings.ToLower(in.Name)
	if in.Server > 0 {
		name = itoa(in.Server) + "|" + name
	}
	device := s.device(r, name)
	locks := []lock{perAddress(ip), perName(name)}
	if device != "" {
		locks = []lock{perDevice(device)}
	} else if s.shared(r) {
		locks[0] = perProxy(ip)
	}
	later := func(d time.Duration) {
		w.Header().Set("Retry-After", itoa(int(d.Seconds())+1))
		fail(w, http.StatusTooManyRequests, "Too many attempts. Try again in "+waitText(d), "wait")
	}
	// It counts from here on, and is taken back when everything is right.
	try, wait := s.guard.take(locks...)
	if wait > 0 {
		later(wait)
		return
	}

	var a struct {
		id        int
		name      string
		hash      *string
		totp      []byte
		step      int64
		backup    [][]byte
		disabled  bool
		temporary bool
	}
	refuse := func(why string) {
		// Without an account the name is not written down: people sometimes
		// type their password there.
		s.App.Audit(ctx, a.id, a.name, "signin.failed", why, ip)
		slog.Warn("Sign-in refused", "account", first(a.name, "unknown"), "address", ip, "reason", why)
		fail(w, http.StatusUnauthorized, "The name or the password is not right")
	}

	if in.Server > 0 {
		id, err := s.signInAt(ctx, in.Server, in.Name, in.Password)
		if err != nil {
			var o oops
			if errors.As(err, &o) && o.status != http.StatusUnauthorized {
				try.undo()
				fail(w, o.status, o.msg, o.code)
				return
			}
			refuse("media server account")
			return
		}
		a.id = id
	}
	const q = `SELECT id, name, pass_hash, totp_enc, totp_step, totp_backup, disabled, temporary FROM accounts WHERE `
	var err error
	if a.id != 0 {
		err = s.DB.QueryRow(ctx, q+`id = $1`, a.id).Scan(&a.id, &a.name, &a.hash, &a.totp, &a.step, &a.backup, &a.disabled, &a.temporary)
	} else {
		err = s.DB.QueryRow(ctx, q+`lower(name) = lower($1) AND server_id IS NULL`, in.Name).Scan(&a.id, &a.name, &a.hash, &a.totp, &a.step, &a.backup, &a.disabled, &a.temporary)
	}
	if err != nil && !isNoRows(err) {
		s.problem(w, r, err)
		return
	}
	if in.Server == 0 {
		hash := ""
		if a.hash != nil {
			hash = *a.hash
		}
		right, err := s.check(hash, in.Password)
		if err != nil {
			try.undo()
			s.problem(w, r, err)
			return
		}
		if !right {
			refuse(map[bool]string{true: "wrong password", false: "unknown name"}[hash != ""])
			return
		}
	}
	if a.disabled {
		refuse("account is switched off")
		return
	}
	if a.totp != nil {
		if in.Code == "" {
			try.undo()
			fail(w, http.StatusUnauthorized, "Enter the code from your authenticator app", "code")
			return
		}
		// Six digits can be guessed, a recovery code can't. So those always work,
		// also while someone else is trying.
		var second *attempt
		if len(in.Code) < 8 && device == "" {
			if second, wait = s.guard.take(perCode(a.id)); wait > 0 {
				later(wait)
				return
			}
		}
		if !s.checkCode(ctx, a.id, a.totp, a.step, in.Code) {
			s.App.Audit(ctx, a.id, a.name, "signin.failed", "wrong code", ip)
			if second != nil && second.nth == 3 {
				s.App.Alert(core.Alert{Event: "account.signin", Title: "Someone knows the password of " + a.name, Text: "The password was right, but the code was wrong three times. Address " + ip + ". If this was not you, choose another password.", Data: map[string]any{"account": a.name, "address": ip}})
			}
			fail(w, http.StatusUnauthorized, "This code is not right", "code")
			return
		}
		second.undo()
	}
	try.undo()
	var known bool
	s.DB.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM audit WHERE account_id = $1 AND action = 'signin' AND ip = $2) OR NOT EXISTS (SELECT 1 FROM audit WHERE account_id = $1 AND action = 'signin')`, a.id, ip).Scan(&known)
	if err := s.startSession(ctx, w, r, a.id); err != nil {
		s.problem(w, r, err)
		return
	}
	s.remember(w, r, name)
	s.App.Audit(ctx, a.id, a.name, "signin", clip(r.UserAgent(), 200), ip)
	if !known {
		s.App.Alert(core.Alert{Event: "account.signin", Title: a.name + " signed in from a new address", Text: "Address " + ip, Data: map[string]any{"account": a.name, "address": ip}})
	}
	reply(w, map[string]any{"ok": true, "choosePassword": a.temporary})
}

func first(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func waitText(d time.Duration) string {
	if d < 90*time.Second {
		return itoa(int(d.Seconds())+1) + " seconds"
	}
	return itoa(int(d.Minutes())+1) + " minutes"
}

// signInAt checks a password with the media server. Jellynfo never stores it.
func (s *Server) signInAt(ctx context.Context, server int, name, password string) (int, error) {
	sv := s.App.Server(server)
	if sv == nil || !sv.AllowSignIn {
		return 0, bad("Signing in with this server is switched off")
	}
	select { // a slow media server must not hold up everyone else
	case s.asks <- struct{}{}:
		defer func() { <-s.asks }()
	default:
		return 0, errMany
	}
	c := jelly.New(sv.Kind, sv.URL, "", sv.Insecure, config.Version)
	cx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	got, err := c.SignIn(cx, name, password)
	if err != nil {
		if jelly.Refused(err) {
			return 0, oops{status: http.StatusUnauthorized, msg: "refused"}
		}
		return 0, oops{status: http.StatusBadGateway, msg: sv.Name + " does not answer right now. " + jelly.Plain(err)}
	}
	c.Token = got.AccessToken
	go func() { // the session was only needed for this check
		cx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		c.SignOut(cx)
	}()
	if got.User.Policy.IsDisabled || got.User.ID == "" {
		return 0, oops{status: http.StatusUnauthorized, msg: "refused"}
	}
	// The server just let this person in, which is newer than the last sync.
	if _, err := s.DB.Exec(ctx, `UPDATE people SET disabled = false, removed_at = NULL WHERE server_id = $1 AND remote_id = $2 AND (disabled OR removed_at IS NOT NULL)`, server, got.User.ID); err != nil {
		return 0, err
	}
	var id int
	err = s.DB.QueryRow(ctx, `
		INSERT INTO accounts (name, role, server_id, remote_id, person_id) VALUES ($1, 'viewer', $2, $3, (SELECT id FROM people WHERE server_id = $2 AND remote_id = $3))
		ON CONFLICT (server_id, remote_id) DO UPDATE SET name = excluded.name, person_id = coalesce(excluded.person_id, accounts.person_id) RETURNING id`, got.User.Name, server, got.User.ID).Scan(&id)
	return id, err
}

func (s *Server) checkCode(ctx context.Context, account int, enc []byte, last int64, code string) bool {
	secret, err := s.Vault.Open(core.TOTPPurpose(account), enc)
	if err != nil {
		return false
	}
	if step, ok := vault.CheckTOTP(secret, code, last, time.Now()); ok {
		// The condition makes sure that a code works only once, also when two
		// requests arrive together.
		t, err := s.DB.Exec(ctx, `UPDATE accounts SET totp_step = $2 WHERE id = $1 AND totp_step < $2`, account, step)
		return err == nil && t.RowsAffected() == 1
	}
	h := s.Vault.MAC("backup-code", strings.ToLower(code))
	t, err := s.DB.Exec(ctx, `UPDATE accounts SET totp_backup = array_remove(totp_backup, $2) WHERE id = $1 AND $2 = ANY(totp_backup)`, account, h)
	return err == nil && t.RowsAffected() == 1
}

func (s *Server) signOut(w http.ResponseWriter, r *http.Request) {
	x := who(r)
	s.DB.Exec(r.Context(), `DELETE FROM sessions WHERE id = $1`, x.Session)
	s.setCookie(w, r, "", time.Unix(1, 0))
	reply(w, nil)
}

// forget makes the browser drop the history it kept, so that it does not stay for the next person.
// Chrome can take ten seconds for this, which is why it is not part of signing out.
func (s *Server) forget(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Clear-Site-Data", `"cache"`)
	reply(w, nil)
}

/* ---------- passwords ---------- */

func (s *Server) firstPassword(w http.ResponseWriter, r *http.Request) {
	x := who(r)
	if !x.Temporary {
		fail(w, http.StatusConflict, "You have your own password already")
		return
	}
	var in struct{ Password string }
	if err := small(w, r, &in); err != nil {
		s.problem(w, r, err)
		return
	}
	old, err := s.hashOf(r.Context(), x.ID)
	if err != nil {
		s.problem(w, r, err)
		return
	}
	same, err := s.check(old, in.Password)
	if err != nil {
		s.problem(w, r, err)
		return
	}
	if same {
		fail(w, http.StatusBadRequest, "Choose a new password, not the temporary one")
		return
	}
	s.setPassword(w, r, x, old, in.Password, "password.first")
}

func (s *Server) hashOf(ctx context.Context, account int) (string, error) {
	var h *string
	if err := s.DB.QueryRow(ctx, `SELECT pass_hash FROM accounts WHERE id = $1`, account).Scan(&h); err != nil || h == nil {
		return "", err
	}
	return *h, nil
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) {
	x := who(r)
	var in struct{ Current, Password string }
	if err := body(r, &in); err != nil {
		s.problem(w, r, err)
		return
	}
	if !x.Local {
		fail(w, http.StatusBadRequest, "This account signs in with your media server, so its password is changed there")
		return
	}
	old, err := s.hashOf(r.Context(), x.ID)
	if err == nil {
		err = s.confirm(r, x, in.Current)
	}
	if err != nil {
		s.problem(w, r, err)
		return
	}
	s.setPassword(w, r, x, old, in.Password, "password.changed")
}

// confirm asks for the password again before something sensitive.
func (s *Server) confirm(r *http.Request, x Who, password string) error {
	ctx := r.Context()
	if len(password) > 1000 {
		return bad("This password is too long")
	}
	try, wait := s.guard.take(perConfirm(x.ID))
	if wait > 0 {
		return oops{http.StatusTooManyRequests, "Too many attempts. Try again in " + waitText(wait), "wait"}
	}
	var right bool
	hash, err := s.hashOf(ctx, x.ID)
	switch {
	case err != nil:
	case hash != "":
		right, err = s.check(hash, password)
	case x.Server != nil && password != "":
		var id int
		id, err = s.signInAt(ctx, *x.Server, x.Name, password)
		right = err == nil && id == x.ID
		var o oops
		if errors.As(err, &o) && o.status == http.StatusUnauthorized {
			err = nil
		}
	}
	if err != nil {
		try.undo()
		return err
	}
	if !right {
		s.App.Audit(ctx, x.ID, x.Name, "confirm.failed", "", ipOf(r))
		return oops{status: http.StatusForbidden, msg: "That password is not right"}
	}
	try.undo()
	_, err = s.DB.Exec(ctx, `UPDATE sessions SET confirmed_at = now() WHERE id = $1`, x.Session)
	return err
}

func (s *Server) confirmMe(r *http.Request) (any, error) {
	var in struct{ Password string }
	if err := body(r, &in); err != nil {
		return nil, err
	}
	return nil, s.confirm(r, who(r), in.Password)
}

// setPassword replaces a password. The old hash has to be the one that was
// checked, so a request that was held back can't undo a newer choice.
func (s *Server) setPassword(w http.ResponseWriter, r *http.Request, x Who, old, pw, action string) {
	ctx := r.Context()
	if err := vault.GoodPassword(pw, x.Name); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	t, err := s.DB.Exec(ctx, `UPDATE accounts SET pass_hash = $2, temporary = false WHERE id = $1 AND pass_hash = $3`, x.ID, vault.HashPassword(pw), old)
	if err != nil {
		s.problem(w, r, err)
		return
	}
	if t.RowsAffected() == 0 {
		fail(w, http.StatusConflict, "The password of this account was changed a moment ago. Sign in again")
		return
	}
	// Everyone who was signed in with the old password has to sign in again.
	if _, err := s.DB.Exec(ctx, `DELETE FROM sessions WHERE account_id = $1`, x.ID); err != nil {
		s.problem(w, r, err)
		return
	}
	if err := s.startSession(ctx, w, r, x.ID); err != nil {
		s.problem(w, r, err)
		return
	}
	s.App.Audit(ctx, x.ID, x.Name, action, "", ipOf(r))
	reply(w, nil)
}

/* ---------- two-step sign-in ---------- */

func (s *Server) totpStart(r *http.Request) (any, error) {
	x := who(r)
	if !x.Local {
		return nil, bad("This account signs in with your media server")
	}
	if x.TOTP {
		return nil, bad("Two-step sign-in is on already")
	}
	secret := vault.NewTOTP()
	// It only takes effect after a first code proves that the app has it.
	s.quick.put("totp:"+itoa(x.ID), secret, 15*time.Minute)
	u := url.URL{Scheme: "otpauth", Host: "totp", Path: "/Jellynfo:" + x.Name}
	u.RawQuery = url.Values{"secret": {secret}, "issuer": {"Jellynfo"}}.Encode()
	return map[string]string{"secret": secret, "link": u.String()}, nil
}

func (s *Server) totpConfirm(r *http.Request) (any, error) {
	x := who(r)
	var in struct{ Code, Password string }
	if err := body(r, &in); err != nil {
		return nil, err
	}
	if err := s.confirm(r, x, in.Password); err != nil {
		return nil, err
	}
	secret, ok := s.quick.get("totp:" + itoa(x.ID)).(string)
	if !ok {
		return nil, bad("This took too long. Start again")
	}
	step, ok := vault.CheckTOTP(secret, in.Code, 0, time.Now())
	if !ok {
		return nil, bad("This code is not right. Check that the clock of your phone is correct")
	}
	codes, hashes := make([]string, 8), make([][]byte, 8)
	for i := range codes {
		codes[i] = strings.ToLower(vault.Readable(2, 5))
		hashes[i] = s.Vault.MAC("backup-code", codes[i])
	}
	if _, err := s.DB.Exec(r.Context(), `UPDATE accounts SET totp_enc = $2, totp_step = $3, totp_backup = $4 WHERE id = $1`, x.ID, s.Vault.Seal(core.TOTPPurpose(x.ID), secret), step, hashes); err != nil {
		return nil, err
	}
	s.quick.drop("totp:" + itoa(x.ID))
	s.App.Audit(r.Context(), x.ID, x.Name, "totp.on", "", ipOf(r))
	return map[string]any{"codes": codes}, nil
}

func (s *Server) totpOff(r *http.Request) (any, error) {
	x := who(r)
	var in struct{ Password string }
	if err := body(r, &in); err != nil {
		return nil, err
	}
	if err := s.confirm(r, x, in.Password); err != nil {
		return nil, err
	}
	_, err := s.DB.Exec(r.Context(), `UPDATE accounts SET totp_enc = NULL, totp_step = 0, totp_backup = '{}' WHERE id = $1`, x.ID)
	s.App.Audit(r.Context(), x.ID, x.Name, "totp.off", "", ipOf(r))
	return nil, err
}

/* ---------- your own sessions ---------- */

func (s *Server) sessions(r *http.Request) (any, error) {
	x := who(r)
	return s.DB.List(r.Context(), `SELECT id, extract(epoch FROM created_at)::bigint AS created, extract(epoch FROM seen_at)::bigint AS seen, ip, agent, id = $2 AS current FROM sessions WHERE account_id = $1 AND expires_at > now() ORDER BY seen_at DESC`, x.ID, x.Session)
}

func (s *Server) endSession(r *http.Request) (any, error) {
	x := who(r)
	q, args := `DELETE FROM sessions WHERE account_id = $1 AND id <> $2`, []any{x.ID, x.Session}
	if r.PathValue("id") != "others" {
		q, args = `DELETE FROM sessions WHERE account_id = $1 AND id = $2`, []any{x.ID, id(r, "id")}
	}
	_, err := s.DB.Exec(r.Context(), q, args...)
	return nil, err
}

func (s *Server) savePrefs(r *http.Request) (any, error) {
	var in map[string]json.RawMessage
	if err := body(r, &in); err != nil {
		return nil, err
	}
	b, _ := json.Marshal(in)
	if len(b) > 32<<10 {
		return nil, bad("This is too much to store")
	}
	_, err := s.DB.Exec(r.Context(), `UPDATE accounts SET prefs = $2::jsonb WHERE id = $1`, who(r).ID, string(b))
	return nil, err
}

/* ---------- things that only live for a few minutes ---------- */

type quickStore struct {
	mu sync.Mutex
	m  map[string]quickItem
}

type quickItem struct {
	v     any
	until time.Time
}

func newQuickStore() *quickStore { return &quickStore{m: map[string]quickItem{}} }

func (q *quickStore) put(k string, v any, d time.Duration) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for k, x := range q.m {
		if time.Now().After(x.until) {
			delete(q.m, k)
		}
	}
	q.m[k] = quickItem{v, time.Now().Add(d)}
}

func (q *quickStore) get(k string) any {
	q.mu.Lock()
	defer q.mu.Unlock()
	if x, ok := q.m[k]; ok && time.Now().Before(x.until) {
		return x.v
	}
	return nil
}

func (q *quickStore) drop(k string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	delete(q.m, k)
}
