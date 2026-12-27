package web

import (
	"context"
	"net/http"
	"net/netip"
	"sync"
	"time"
)

/* ---------- slowing down people who guess ---------- */

// guard counts attempts. An attempt counts before the password is looked at, so
// a thousand requests at the same moment get no more chances than one after the
// other. It is taken back when it was right.
type guard struct {
	mu    sync.Mutex
	m     map[string]*tries
	swept time.Time
}

type tries struct {
	n      int
	until  time.Time
	last   time.Time
	forget time.Duration
}

// lock is one thing that attempts are counted for.
type lock struct {
	key    string
	most   time.Duration // the longest wait between two attempts
	forget time.Duration // without an attempt for this long, the count starts again
}

func perAddress(ip string) lock { return lock{"ip:" + network(ip), 15 * time.Minute, time.Hour} }

// Behind a proxy that Jellynfo does not know, everyone has the same address.
func perProxy(ip string) lock { return lock{"ip:" + ip, 30 * time.Second, time.Hour} }

// A short wait, so that a stranger who knows your name can't keep you out.
func perName(name string) lock { return lock{"name:" + name, 30 * time.Second, time.Hour} }

// A browser that has signed in before counts for itself.
func perDevice(id string) lock { return lock{"device:" + id, time.Hour, 24 * time.Hour} }

// Whoever gets to the second step knows the password already, so this is strict.
func perCode(account int) lock { return lock{"code:" + itoa(account), time.Hour, 24 * time.Hour} }

func perConfirm(account int) lock {
	return lock{"confirm:" + itoa(account), 15 * time.Minute, time.Hour}
}

// network is the part of an address that belongs to one visitor. With IPv6
// everyone has billions of addresses, but only one network.
func network(ip string) string {
	if a, err := netip.ParseAddr(ip); err == nil && a.Is6() {
		if p, err := a.Prefix(64); err == nil {
			return p.String()
		}
	}
	return ip
}

const (
	freeTries = 5     // then 2, 4, 8 … seconds
	mostTries = 20000 // what the guard remembers
)

func newGuard() *guard { return &guard{m: map[string]*tries{}} }

// attempt is one try that has been counted.
type attempt struct {
	g     *guard
	locks []lock
	at    time.Time
	nth   int // of the attempts that are known for the first lock
}

// take counts an attempt, or counts nothing and tells how long to wait.
func (g *guard) take(locks ...lock) (*attempt, time.Duration) {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	var wait time.Duration
	for _, l := range locks {
		if t := g.m[l.key]; t != nil {
			wait = max(wait, t.until.Sub(now))
		}
	}
	if wait > 0 {
		return nil, wait
	}
	g.sweep(now)
	for _, l := range locks {
		t := g.m[l.key]
		if t == nil || now.Sub(t.last) > l.forget {
			t = &tries{forget: l.forget}
			g.m[l.key] = t
		}
		t.n++
		t.last = now
		if over := t.n - freeTries; over > 0 {
			t.until = now.Add(min(time.Second<<min(over, 12), l.most))
		}
	}
	return &attempt{g, locks, now, g.m[locks[0].key].n}, 0
}

// undo takes an attempt back: it was right, or nothing was checked. Earlier
// wrong ones still count, so your own account is no way to a fresh start.
func (a *attempt) undo() {
	if a == nil {
		return
	}
	a.g.mu.Lock()
	defer a.g.mu.Unlock()
	for _, l := range a.locks {
		t := a.g.m[l.key]
		if t == nil {
			continue
		}
		t.n--
		if t.last.Equal(a.at) { // nobody tried after this one
			t.until = time.Time{}
		}
		if t.n <= 0 {
			delete(a.g.m, l.key)
		}
	}
}

func (g *guard) sweep(now time.Time) {
	if len(g.m) < 2000 || (now.Sub(g.swept) < time.Minute && len(g.m) < mostTries) {
		return
	}
	g.swept = now
	for k, t := range g.m {
		if now.Sub(t.last) > t.forget {
			delete(g.m, k)
		}
	}
	for k := range g.m { // still too many: drop some, whichever come first
		if len(g.m) < mostTries*9/10 {
			break
		}
		delete(g.m, k)
	}
}

/* ---------- keeping heavy work from piling up ---------- */

// lanes lines up heavy work: one at a time for each name, and a few in total.
type lanes struct {
	mu   sync.Mutex
	own  map[string]*lane
	all  chan struct{}
	most int // how many may wait for the same name
}

type lane struct {
	c chan struct{}
	n int
}

func newLanes(total, most int) *lanes {
	return &lanes{own: map[string]*lane{}, all: make(chan struct{}, total), most: most}
}

var errBusy = oops{http.StatusTooManyRequests, "Jellynfo is still busy with the last thing you asked for. Try again in a moment", "wait"}

// enter waits for a turn. It gives up when the browser does.
func (l *lanes) enter(ctx context.Context, name string) (leave func(), err error) {
	l.mu.Lock()
	o := l.own[name]
	if o == nil {
		o = &lane{c: make(chan struct{}, 1)}
		l.own[name] = o
	}
	if o.n > l.most {
		l.mu.Unlock()
		return nil, errBusy
	}
	o.n++
	l.mu.Unlock()
	gone := func() {
		l.mu.Lock()
		if o.n--; o.n == 0 {
			delete(l.own, name)
		}
		l.mu.Unlock()
	}
	select {
	case o.c <- struct{}{}:
	case <-ctx.Done():
		gone()
		return nil, ctx.Err()
	}
	select {
	case l.all <- struct{}{}:
	case <-ctx.Done():
		<-o.c
		gone()
		return nil, ctx.Err()
	}
	return func() { <-l.all; <-o.c; gone() }, nil
}

// few limits how much one account can have open at the same time.
type few struct {
	mu sync.Mutex
	m  map[string]int
}

func newFew() *few { return &few{m: map[string]int{}} }

func (f *few) enter(name string, most int) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.m[name] >= most {
		return false
	}
	f.m[name]++
	return true
}

func (f *few) leave(name string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.m[name]--; f.m[name] <= 0 {
		delete(f.m, name)
	}
}
