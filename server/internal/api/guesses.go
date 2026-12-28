package api

import (
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"strconv"
	"sync"
	"time"

	"serverdash/internal/store"
)

const (
	guessWindow = 15 * time.Minute
	// Per address and username, so that when everyone seems to come from one
	// proxy, someone guessing at one account doesn't lock out the others.
	guessesPerName    = 10
	guessesPerAddress = 50
	// The most keys remembered at once, so that guessing can't fill memory.
	maxGuessKeys = 20_000
)

// guessLimit counts tries at passwords and codes. A try counts before it's
// checked and is taken back if it was right: otherwise, many sent at the
// same moment would all get through.
type guessLimit struct {
	mu   sync.Mutex
	keys map[string]*guessCount
	now  func() time.Time // for tests
}

type guessCount struct {
	n     int
	until time.Time
}

func (l *guessLimit) time() time.Time {
	if l.now != nil {
		return l.now()
	}
	return time.Now()
}

// try counts one try, or says how long to wait when there have been max.
func (l *guessLimit) try(key string, max int) (wait time.Duration, ok bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.time()
	c := l.keys[key]
	if c == nil || !now.Before(c.until) {
		if l.keys == nil {
			l.keys = map[string]*guessCount{}
		}
		if len(l.keys) >= maxGuessKeys {
			l.makeRoom(now)
		}
		c = &guessCount{until: now.Add(guessWindow)}
		l.keys[key] = c
	}
	if c.n >= max {
		return c.until.Sub(now), false
	}
	c.n++
	return 0, true
}

func (l *guessLimit) makeRoom(now time.Time) {
	for k, c := range l.keys {
		if !now.Before(c.until) {
			delete(l.keys, k)
		}
	}
	for k := range l.keys {
		if len(l.keys) < maxGuessKeys {
			return
		}
		delete(l.keys, k)
	}
}

// right takes back the try that turned out to be right.
func (l *guessLimit) right(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if c := l.keys[key]; c != nil && c.n > 0 {
		c.n--
	}
}

// forget starts over, after a sign-in that worked.
func (l *guessLimit) forget(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.keys, key)
}

// guessAddress is what counts as one visitor. An IPv6 connection comes with
// a whole /64 to pick addresses from.
func (s *Server) guessAddress(r *http.Request) string {
	ip := s.clientIP(r)
	if a, err := netip.ParseAddr(ip); err == nil && a.Is6() {
		if p, err := a.Prefix(64); err == nil {
			return p.String()
		}
	}
	return ip
}

// tooManyGuesses answers a request that has to wait.
func tooManyGuesses(w http.ResponseWriter, r *http.Request, wait time.Duration) {
	e := auditOf(r)
	e.Result, e.Detail = store.AuditDenied, "too many tries"
	minutes := int((wait + time.Minute - 1) / time.Minute)
	unit := "minutes"
	if minutes == 1 {
		unit = "minute"
	}
	w.Header().Set("Retry-After", strconv.Itoa(int(wait/time.Second)+1))
	writeError(w, http.StatusTooManyRequests, errors.New("too many tries. Wait "+fmt.Sprint(minutes, " ", unit)+", then try again"))
}
