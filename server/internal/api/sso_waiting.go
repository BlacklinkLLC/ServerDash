package api

import (
	"net/http"
	"sync"
	"time"

	"golang.org/x/oauth2"

	"serverdash/internal/auth"
	"serverdash/internal/sso"
)

const (
	waitingCookie = "serverdash_waiting"
	waitingFor    = 12 * time.Hour
	maxWaiting    = 200
)

// waitingRoom remembers which browser a verified person is waiting in, so
// the page can say when they've been approved. Its tokens never sign anyone
// in: that still takes another trip to the provider.
type waitingRoom struct {
	mu     sync.Mutex
	people map[string]waitingPerson
}

type waitingPerson struct {
	id    sso.Identity
	until time.Time
}

func (q *waitingRoom) add(id sso.Identity) (token string, ok bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.people == nil {
		q.people = map[string]waitingPerson{}
	}
	now := time.Now()
	for t, p := range q.people {
		// One place per person: signing in again replaces the last one.
		if now.After(p.until) || p.id.Issuer == id.Issuer && p.id.Subject == id.Subject {
			delete(q.people, t)
		}
	}
	if len(q.people) >= maxWaiting {
		return "", false // the page still works, without their name
	}
	token = oauth2.GenerateVerifier() // 32 random bytes
	q.people[token] = waitingPerson{id, now.Add(waitingFor)}
	return token, true
}

func (q *waitingRoom) find(r *http.Request) (sso.Identity, bool) {
	c, err := r.Cookie(waitingCookie)
	if err != nil {
		return sso.Identity{}, false
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	p, ok := q.people[c.Value]
	return p.id, ok && time.Now().Before(p.until)
}

// setWaitingCookie with an empty token removes it.
func setWaitingCookie(w http.ResponseWriter, r *http.Request, token string) {
	age := int(waitingFor.Seconds())
	if token == "" {
		age = -1
	}
	http.SetCookie(w, &http.Cookie{
		Name: waitingCookie, Value: token, Path: "/api/auth", MaxAge: age,
		HttpOnly: true, Secure: auth.IsHTTPS(r), SameSite: http.SameSiteLaxMode,
	})
}
