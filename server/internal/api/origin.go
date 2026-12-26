package api

import (
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
)

var errCrossSite = errors.New("request blocked: it came from another website")

// crossSite reports whether a browser sent this request on behalf of some
// other website. Cookies, and the header Cloudflare Access adds, accompany
// such requests too, so being signed in doesn't prove the user meant it.
// Non-browser clients send neither header checked here and are let through:
// they have no ambient credentials to abuse.
func crossSite(r *http.Request, publicHost string) bool {
	origin := r.Header.Get("Origin")
	if origin != "" && originIsPublicHost(origin, publicHost) {
		return false
	}
	switch r.Header.Get("Sec-Fetch-Site") {
	case "same-origin", "none":
		return false
	case "":
		// Older browsers, and any browser over plain HTTP.
	default:
		return true
	}
	if origin == "" {
		return false
	}
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" { // includes "null"
		return true
	}
	if strings.EqualFold(u.Host, r.Host) {
		return false
	}
	// Some reverse proxies replace Host and pass the original along here. A
	// page can't set it on a cross-site request without failing preflight.
	forwarded, _, _ := strings.Cut(r.Header.Get("X-Forwarded-Host"), ",")
	return !strings.EqualFold(u.Host, strings.TrimSpace(forwarded))
}

// originIsPublicHost matches the configured hostname exactly, on any port.
func originIsPublicHost(origin, publicHost string) bool {
	u, err := url.Parse(origin)
	if err != nil || publicHost == "" || u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	// "localhost" on another port is a different app on the same machine.
	if ip := net.ParseIP(publicHost); strings.EqualFold(publicHost, "localhost") || ip != nil && ip.IsLoopback() {
		return false
	}
	return strings.EqualFold(u.Hostname(), publicHost)
}

// withOriginCheck blocks cross-site requests that change something or open a
// WebSocket (logs, terminals), which browsers don't restrict on their own.
func withOriginCheck(publicHost string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		safe := r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions
		// Webhooks carry their own token and no session.
		hook := strings.HasPrefix(r.URL.Path, "/api/hooks/")
		if (!safe && !hook || r.Header.Get("Upgrade") != "") && crossSite(r, publicHost) {
			writeError(w, http.StatusForbidden, errCrossSite)
			return
		}
		next.ServeHTTP(w, r)
	})
}
