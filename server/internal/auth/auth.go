// Package auth provides session-cookie authentication and role-gating
// middleware on top of the store package's user/session tables.
package auth

import (
	"context"
	"net/http"
	"strings"
	"time"

	"serverdash/internal/store"
)

const CookieName = "serverdash_session"

type contextKey int

const userContextKey contextKey = 0

// IsHTTPS reports whether the original client request was HTTPS — either
// terminated directly on this process (r.TLS set) or by a reverse proxy in
// front of it (X-Forwarded-Proto). ServerDash is commonly reached both ways
// depending on deployment (a bare LAN IP over plain HTTP during setup, or
// a public hostname behind TLS in production), so the cookie's Secure flag
// has to follow the actual connection rather than being hardcoded: a
// browser silently refuses to set a Secure cookie over plain HTTP, which
// would otherwise break login for any HTTP-only access.
func IsHTTPS(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	return strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

// SetSessionCookie issues the session cookie for a freshly created session.
func SetSessionCookie(w http.ResponseWriter, r *http.Request, sess store.Session) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    sess.Token,
		Path:     "/",
		Expires:  sess.ExpiresAt,
		HttpOnly: true,
		Secure:   IsHTTPS(r),
		SameSite: http.SameSiteLaxMode,
	})
}

func ClearSessionCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   IsHTTPS(r),
		SameSite: http.SameSiteLaxMode,
	})
}

func UserFromContext(ctx context.Context) (store.User, bool) {
	u, ok := ctx.Value(userContextKey).(store.User)
	return u, ok
}

// Middleware authenticates every request against the session cookie and,
// on success, injects the user into the request context. It's applied to
// the whole API except the handful of pre-auth routes (setup status,
// login, public branding) that register themselves before it via an
// allowlist.
//
// Entries are "METHOD /path" (matching the mux.HandleFunc pattern syntax),
// not bare paths — a path that has both a public GET and an
// authenticated/admin-only PUT (like /api/settings) would otherwise leak
// its write method too if the bypass only checked the path.
type Middleware struct {
	Store       *store.Store
	PublicPaths map[string]bool
	// PublicPrefixes are "METHOD /path/prefix/" entries for public routes
	// with a path parameter (e.g. webhook URLs carrying their own token).
	PublicPrefixes []string
	// ClusterAuth, if set, authenticates requests a cluster primary
	// proxies to this node (no session cookie, a shared-secret header
	// instead). ok=false means "not a cluster request": fall through to
	// cookie auth; a non-nil err rejects the request outright.
	ClusterAuth func(r *http.Request) (user store.User, ok bool, err error)
	// External, if set, authenticates requests without a valid session, for
	// example ones a trusted proxy has already signed in.
	External func(r *http.Request) (user store.User, ok bool)
}

func (m *Middleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if m.PublicPaths[r.Method+" "+r.URL.Path] {
			next.ServeHTTP(w, r)
			return
		}
		for _, p := range m.PublicPrefixes {
			if strings.HasPrefix(r.Method+" "+r.URL.Path, p) {
				next.ServeHTTP(w, r)
				return
			}
		}

		if m.ClusterAuth != nil {
			if user, ok, err := m.ClusterAuth(r); err != nil {
				http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusForbidden)
				return
			} else if ok {
				next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userContextKey, user)))
				return
			}
		}

		var user store.User
		ok := false
		if cookie, err := r.Cookie(CookieName); err == nil {
			user, err = m.Store.UserBySession(r.Context(), cookie.Value)
			ok = err == nil
		}
		if !ok && m.External != nil {
			user, ok = m.External(r)
		}
		if !ok {
			http.Error(w, `{"error":"authentication required"}`, http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), userContextKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireRole wraps a handler so it 403s unless the authenticated user
// (already injected by Middleware) has one of the allowed roles.
func RequireRole(next http.HandlerFunc, allowed ...store.Role) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := UserFromContext(r.Context())
		if !ok {
			http.Error(w, `{"error":"authentication required"}`, http.StatusUnauthorized)
			return
		}
		for _, role := range allowed {
			if user.Role == role {
				next.ServeHTTP(w, r)
				return
			}
		}
		http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
	}
}
