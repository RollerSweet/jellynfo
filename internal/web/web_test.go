package web

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"jellynfo/internal/vault"
)

func TestClientIP(t *testing.T) {
	s := &Server{proxies: []netip.Prefix{netip.MustParsePrefix("172.18.0.0/16")}}
	for _, c := range []struct{ from, header, want string }{
		{"203.0.113.9:1234", "", "203.0.113.9"},
		{"203.0.113.9:1234", "10.0.0.1", "203.0.113.9"},                 // not a proxy: the header is a lie
		{"172.18.0.2:1234", "198.51.100.7", "198.51.100.7"},             // from the proxy
		{"172.18.0.2:1234", "1.2.3.4, 198.51.100.7", "198.51.100.7"},    // the visitor made up the first one
		{"172.18.0.2:1234", "198.51.100.7, 172.18.0.5", "198.51.100.7"}, // two proxies
		{"172.18.0.2:1234", "", "172.18.0.2"},                           //
		{"[::ffff:172.18.0.2]:1234", "2001:db8::1", "2001:db8::1"},      //
		{"172.18.0.2:1234", "<script>alert(1)</script>", "172.18.0.2"},  // rubbish
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = c.from
		if c.header != "" {
			r.Header.Set("X-Forwarded-For", c.header)
		}
		if got := s.clientIP(r); got != c.want {
			t.Errorf("%s with %q: %s, want %s", c.from, c.header, got, c.want)
		}
	}
}

func TestGuard(t *testing.T) {
	g := newGuard()
	ip, name := perAddress("198.51.100.7"), perName("alex")
	// A thousand at the same moment get as many chances as one after the other.
	var in atomic.Int32
	var wg sync.WaitGroup
	for range 1000 {
		wg.Go(func() {
			if _, wait := g.take(ip, name); wait == 0 {
				in.Add(1)
			}
		})
	}
	wg.Wait()
	if n := in.Load(); n != freeTries+1 {
		t.Errorf("%d tries got through at once", n)
	}
	// The wait grows, up to its limit.
	for range 30 {
		for _, x := range g.m {
			x.until = time.Time{}
		}
		g.take(ip, name)
	}
	if _, d := g.take(ip); d < 14*time.Minute || d > 15*time.Minute {
		t.Errorf("an address waits %v", d)
	}
	if _, d := g.take(name); d > 30*time.Second || d < 20*time.Second {
		t.Errorf("a name waits %v, that would lock its owner out", d)
	}
	if _, d := g.take(perAddress("198.51.100.8")); d > 0 {
		t.Error("someone else has to wait too")
	}
}

func TestGuardUndo(t *testing.T) {
	g, l := newGuard(), perAddress("198.51.100.7")
	for range 4 {
		g.take(l)
	}
	for range 50 { // someone with an account of their own, between guesses at another one
		a, wait := g.take(l)
		if wait > 0 {
			t.Fatal("a right password has to wait")
		}
		a.undo()
	}
	if n := g.m[l.key].n; n != 4 {
		t.Errorf("%d wrong tries are known, want 4", n)
	}
	g.take(l)
	last, _ := g.take(l)
	if last.nth != 6 {
		t.Errorf("this is try %d, want 6", last.nth)
	}
	if _, wait := g.take(l); wait == 0 {
		t.Error("no wait after six wrong tries")
	}
	last.undo()
	if _, wait := g.take(l); wait > 0 {
		t.Error("still waiting after a good one")
	}
	var none *attempt
	none.undo()
}

func TestGuardMemory(t *testing.T) {
	g := newGuard()
	for i := range 3 * mostTries {
		g.take(perAddress(fmt.Sprintf("10.%d.%d.%d", i>>16, i>>8&255, i&255)))
	}
	if len(g.m) > mostTries {
		t.Errorf("it remembers %d addresses", len(g.m))
	}
	if a, b := perAddress("2001:db8:1:2:3::1"), perAddress("2001:db8:1:2:ffff::9"); a.key != b.key {
		t.Error("one network with IPv6 counts as many visitors")
	}
	if a, b := perAddress("2001:db8:1:2::1"), perAddress("2001:db8:1:3::1"); a.key == b.key {
		t.Error("two networks with IPv6 count as one")
	}
}

func TestLanes(t *testing.T) {
	l := newLanes(2, 3)
	ctx := context.Background()
	var now, most, own, ownMost atomic.Int32
	up := func(n, m *atomic.Int32) {
		for v := n.Add(1); ; {
			if o := m.Load(); v <= o || m.CompareAndSwap(o, v) {
				return
			}
		}
	}
	var wg sync.WaitGroup
	for i := range 12 {
		name := string(rune('a' + i%4))
		wg.Go(func() {
			leave, err := l.enter(ctx, name)
			if err != nil {
				t.Error(err)
				return
			}
			defer leave()
			up(&now, &most)
			if name == "a" {
				up(&own, &ownMost)
				defer own.Add(-1)
			}
			time.Sleep(5 * time.Millisecond)
			now.Add(-1)
		})
	}
	wg.Wait()
	if most.Load() != 2 || ownMost.Load() != 1 {
		t.Errorf("%d at the same time, %d for one name", most.Load(), ownMost.Load())
	}
	if len(l.own) != 0 {
		t.Error("something was left behind")
	}
	leave, _ := l.enter(ctx, "x")
	short, cancel := context.WithTimeout(ctx, 5*time.Millisecond)
	defer cancel()
	for range 3 {
		wg.Go(func() {
			if _, err := l.enter(short, "x"); err == nil {
				t.Error("two of the same name at once")
			}
		})
	}
	for busy := false; !busy; { // as soon as three are waiting, the next one is refused
		_, err := l.enter(short, "x")
		busy = err == errBusy || short.Err() != nil
	}
	wg.Wait()
	leave()
	if len(l.own) != 0 {
		t.Error("someone who left is still in line")
	}
}

func TestDevice(t *testing.T) {
	v, _ := vault.New("a key for this test only, 0123456789")
	s := &Server{Vault: v}
	w := httptest.NewRecorder()
	s.remember(w, httptest.NewRequest("POST", "/api/signin", nil), "alex")
	c := w.Result().Cookies()[0]
	try := func(name, value string) string {
		r := httptest.NewRequest("POST", "/api/signin", nil)
		r.AddCookie(&http.Cookie{Name: c.Name, Value: value})
		return s.device(r, name)
	}
	if try("alex", c.Value) == "" || try("Alex", c.Value) == "" {
		t.Error("a known device is not recognised")
	}
	if try("sam", c.Value) != "" {
		t.Error("it counts for another account")
	}
	id, mark, _ := strings.Cut(c.Value, ".")
	for _, x := range []string{"", ".", id, "x" + c.Value, id + "x." + mark, strings.Repeat("a", 5000)} {
		if try("alex", x) != "" {
			t.Errorf("%.40q was accepted", x)
		}
	}
	if !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.Path != "/api/signin" {
		t.Errorf("%+v", c)
	}
}
