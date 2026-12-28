package api

import (
	"bufio"
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"path"
	"time"

	"serverdash/internal/auth"
	"serverdash/internal/store"
)

// access is what a route asks of the caller: a permission, or one of these.
// Every route has to state one, or it doesn't compile.
type access = store.Permission

const (
	public  access = "(public)"    // no sign-in; must also be in publicPaths
	anyUser access = "(signed in)" // any account
)

var errForbidden = errors.New("you don't have permission to do that")

// require lets a request through only if the caller has the permission.
func (s *Server) require(need access, next http.HandlerFunc) http.HandlerFunc {
	if need == public {
		return next
	}
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UserFromContext(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, errNotAuthenticated)
			return
		}
		if need != anyUser && !user.Can(need) {
			writeError(w, http.StatusForbidden, errForbidden)
			return
		}
		w, done := s.watchAccess(w, r, user, need)
		defer done()
		next(w, r)
	}
}

// recheckEvery is how often an open terminal or log stream looks whether its
// user may still have it. Tests shorten it.
var recheckEvery = 5 * time.Second

// watchAccess closes a WebSocket when its user loses the permission or the
// account. A request is checked once, but a terminal can stay open for days.
func (s *Server) watchAccess(w http.ResponseWriter, r *http.Request, user store.User, need access) (http.ResponseWriter, func()) {
	// Users proxied from a cluster primary (negative ID) are watched there.
	if r.Header.Get("Upgrade") == "" || user.ID <= 0 {
		return w, func() {}
	}
	// Signing a device out closes its terminals too. Someone signed in by
	// Cloudflare Access has no session to watch.
	look := func(ctx context.Context) (store.User, error) { return s.store.UserByID(ctx, user.ID) }
	if token := sessionToken(r); token != "" {
		if u, err := s.store.UserBySession(r.Context(), token); err == nil && u.ID == user.ID {
			look = func(ctx context.Context) (store.User, error) { return s.store.UserBySession(ctx, token) }
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &watchedWriter{ResponseWriter: w, opened: func(c net.Conn) {
		go func() {
			t := time.NewTicker(recheckEvery)
			defer t.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-t.C:
				}
				now, err := look(ctx)
				if errors.Is(err, store.ErrNotFound) || err == nil && need != anyUser && !now.Can(need) {
					_ = c.Close()
					return
				}
			}
		}()
	}}, cancel
}

type watchedWriter struct {
	http.ResponseWriter
	opened func(net.Conn)
}

func (w *watchedWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w *watchedWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	c, rw, err := http.NewResponseController(w.ResponseWriter).Hijack()
	if err == nil {
		w.opened(c)
	}
	return c, rw, err
}

// accessFor finds what a request to another server would need here. Checking
// it on this side means a node on an older version, which only knows the
// three original roles, can't be used to get around a custom one.
func (s *Server) accessFor(method, p string) (access, bool) {
	if path.Clean(p) != p {
		return "", false
	}
	_, pattern := s.routes.Handler(&http.Request{Method: method, URL: &url.URL{Path: p}})
	need, ok := s.routes.access[pattern]
	return need, ok
}

// nearestRole is the least powerful original role that has a permission, for
// nodes that go by the role.
func nearestRole(ctx context.Context, st *store.Store, need access) store.Role {
	for _, id := range []store.Role{store.RoleViewer, store.RoleOperator} {
		if r, err := st.GetRole(ctx, id); err == nil && (need == anyUser || r.Permissions.Has(need)) {
			return id
		}
	}
	return store.RoleAdmin
}
