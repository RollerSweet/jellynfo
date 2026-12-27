// Package web is everything a browser or another program can ask of Jellynfo.
package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"jellynfo/internal/core"
	"jellynfo/internal/report"
	"jellynfo/internal/store"
	"jellynfo/internal/vault"
)

type Server struct {
	App     *core.App
	DB      *store.DB
	Vault   *vault.Vault
	Reports *report.Engine

	base    string
	proxies []netip.Prefix
	unknown atomic.Pointer[string] // a proxy that is not in TRUSTED_PROXIES
	static  *static
	guard   *guard
	cache   *cache
	quick   *quickStore
	checks  chan struct{} // passwords being checked
	asks    chan struct{} // sign-ins the media server is asked about
	photos  chan struct{} // pictures on their way from the media server
	packing *lanes        // data being prepared for browsers
	heavy   *lanes        // reports
	sheets  *lanes        // downloads of the history
	open    *few          // what each account has open
	handler http.Handler
}

func New(app *core.App, rep *report.Engine) *Server {
	s := &Server{App: app, DB: app.DB, Vault: app.Vault, Reports: rep, base: app.Cfg.BasePath, proxies: app.Cfg.Proxies, guard: newGuard(), cache: newCache(), quick: newQuickStore(),
		checks: make(chan struct{}, 16), asks: make(chan struct{}, 8), photos: make(chan struct{}, 24), packing: newLanes(3, 50), heavy: newLanes(2, 6), sheets: newLanes(4, 2), open: newFew()}
	s.static = newStatic(s.base)
	mux := http.NewServeMux()
	s.routes(mux)

	var h http.Handler = mux
	h = limitBody(h)
	// Refuses requests that another web site makes with your cookie.
	h = http.NewCrossOriginProtection().Handler(h)
	h = s.headers(h)
	if s.base != "" {
		inner := h
		h = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == s.base || r.URL.Path == "/" {
				http.Redirect(w, r, s.base+"/", http.StatusFound)
				return
			}
			if r.URL.Path == "/healthz" {
				inner.ServeHTTP(w, r)
				return
			}
			http.StripPrefix(s.base, inner).ServeHTTP(w, r)
		})
	}
	s.handler = s.recover(h)
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.handler.ServeHTTP(w, r) }

/* ---------- around every request ---------- */

type ctxKey int

const (
	ipKey ctxKey = iota
	whoKey
)

func (s *Server) recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if x := recover(); x != nil {
				if x == http.ErrAbortHandler {
					panic(x)
				}
				slog.Error("Unexpected problem", "path", r.URL.Path, "problem", x, "stack", string(debug.Stack()))
				fail(w, http.StatusInternalServerError, "Something went wrong. The log has the details.")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

const csp = "default-src 'none'; script-src 'self'; style-src 'self'; style-src-attr 'unsafe-inline'; img-src 'self' data: blob:; connect-src 'self'; font-src 'self'; manifest-src 'self'; worker-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'"

func (s *Server) headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", csp)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=()")
		if secure(r) {
			h.Set("Strict-Transport-Security", "max-age=2592000")
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			h.Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ipKey, s.clientIP(r))))
	})
}

// clientIP is the address of the visitor. A forwarded address is only believed
// when the request comes from a proxy that is listed in TRUSTED_PROXIES.
func (s *Server) clientIP(r *http.Request) string {
	ip, err := peer(r)
	if err != nil {
		return r.RemoteAddr
	}
	if !s.trusted(ip) {
		return ip.String()
	}
	list := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	for i := len(list) - 1; i >= 0; i-- {
		a, err := netip.ParseAddr(strings.TrimSpace(list[i]))
		if err != nil {
			break
		}
		ip = a.Unmap()
		if !s.trusted(ip) {
			break
		}
	}
	return ip.String()
}

// peer is the other end of the connection: the visitor, or a proxy.
func peer(r *http.Request) (netip.Addr, error) {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	a, err := netip.ParseAddr(host)
	return a.Unmap(), err
}

func (s *Server) trusted(a netip.Addr) bool {
	for _, p := range s.proxies {
		if p.Contains(a) {
			return true
		}
	}
	return false
}

// shared tells whether a request came through a proxy in the own network that
// is not in TRUSTED_PROXIES. All visitors then seem to have the same address.
func (s *Server) shared(r *http.Request) bool {
	a, err := peer(r)
	if err != nil || r.Header.Get("X-Forwarded-For") == "" || !(a.IsPrivate() || a.IsLoopback()) || s.trusted(a) {
		return false
	}
	ip := a.String()
	if old := s.unknown.Swap(&ip); old == nil {
		slog.Warn("Visitors come through a proxy that is not in TRUSTED_PROXIES, so they all seem to have the same address. Add it to .env and restart", "proxy", ip)
	}
	return true
}

func ipOf(r *http.Request) string { s, _ := r.Context().Value(ipKey).(string); return s }

func secure(r *http.Request) bool {
	return r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

func limitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Body != nil && !strings.HasPrefix(r.URL.Path, "/api/upload/") {
			r.Body = http.MaxBytesReader(w, r.Body, 512<<10)
		}
		next.ServeHTTP(w, r)
	})
}

/* ---------- answers ---------- */

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	switch x := v.(type) {
	case nil:
		w.Write([]byte(`{"ok":true}`))
	case json.RawMessage:
		w.Write(x)
	default:
		json.NewEncoder(w).Encode(v)
	}
}

func fail(w http.ResponseWriter, status int, msg string, code ...string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	m := map[string]string{"error": sentence(msg)}
	if len(code) > 0 && code[0] != "" {
		m["code"] = code[0]
	}
	json.NewEncoder(w).Encode(m)
}

func sentence(s string) string {
	if s == "" {
		return s
	}
	s = strings.ToUpper(s[:1]) + s[1:]
	if !strings.ContainsAny(s[len(s)-1:], ".!?") {
		s += "."
	}
	return s
}

// oops is an error whose words are meant for the person at the screen.
type oops struct {
	status int
	msg    string
	code   string // tells the page what to do about it
}

func (o oops) Error() string { return o.msg }

func bad(format string, v ...any) error {
	return oops{status: http.StatusBadRequest, msg: fmt.Sprintf(format, v...)}
}

var errMissing = oops{status: http.StatusNotFound, msg: "This does not exist any more"}

// answer turns a function that returns a value or an error into a handler.
func (s *Server) answer(f func(r *http.Request) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		v, err := f(r)
		if err != nil {
			s.problem(w, r, err)
			return
		}
		reply(w, v)
	}
}

func (s *Server) problem(w http.ResponseWriter, r *http.Request, err error) {
	var o oops
	var big *http.MaxBytesError
	switch {
	case errors.As(err, &o):
		fail(w, o.status, o.msg, o.code)
	case errors.As(err, &big):
		fail(w, http.StatusRequestEntityTooLarge, "This is too large")
	case errors.Is(err, context.Canceled):
	case errors.Is(err, core.ErrBusy):
		fail(w, http.StatusConflict, err.Error())
	case isNoRows(err), store.NoSuch(err):
		fail(w, http.StatusNotFound, errMissing.msg)
	default:
		slog.Error("Request failed", "path", r.URL.Path, "error", err)
		fail(w, http.StatusInternalServerError, "Something went wrong. The log has the details.")
	}
}

// body reads JSON and nothing else.
func body(r *http.Request, into any) error {
	if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		return oops{status: http.StatusUnsupportedMediaType, msg: "Send JSON"}
	}
	d := json.NewDecoder(r.Body)
	if err := d.Decode(into); err != nil {
		var big *http.MaxBytesError
		if errors.As(err, &big) {
			return err
		}
		return bad("The request is not complete")
	}
	if _, err := d.Token(); err != io.EOF {
		return bad("The request is not complete")
	}
	return nil
}

func id(r *http.Request, name string) int {
	n, err := strconv.Atoi(r.PathValue(name))
	if err != nil {
		return -1
	}
	return n
}

/* ---------- a small cache for prepared, compressed answers ---------- */

type entry struct {
	gz   []byte
	used time.Time
}

type cache struct {
	mu   sync.Mutex
	m    map[string]*entry
	size int
}

const cacheMax = 48 << 20

func newCache() *cache { return &cache{m: map[string]*entry{}} }

func (c *cache) get(k string) []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e := c.m[k]; e != nil {
		e.used = time.Now()
		return e.gz
	}
	return nil
}

func (c *cache) put(k string, gz []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if old := c.m[k]; old != nil {
		c.size -= len(old.gz)
	}
	c.m[k] = &entry{gz, time.Now()}
	c.size += len(gz)
	for c.size > cacheMax && len(c.m) > 1 {
		var oldest string
		for k, e := range c.m {
			if oldest == "" || e.used.Before(c.m[oldest].used) {
				oldest = k
			}
		}
		c.size -= len(c.m[oldest].gz)
		delete(c.m, oldest)
	}
}
