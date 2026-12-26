package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOriginCheck(t *testing.T) {
	h := withOriginCheck("dash.example.com", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }))
	for _, tc := range []struct {
		name, method, path string
		header             map[string]string
		blocked            bool
	}{
		{"same origin", "POST", "/api/x", map[string]string{"Origin": "https://internal:9900"}, false},
		{"public host behind a proxy", "POST", "/api/x", map[string]string{"Origin": "https://dash.example.com"}, false},
		{"forwarded host", "POST", "/api/x", map[string]string{"Origin": "https://other.example.com", "X-Forwarded-Host": "other.example.com"}, false},
		{"browser says same-origin", "POST", "/api/x", map[string]string{"Origin": "https://proxied.example.com", "Sec-Fetch-Site": "same-origin"}, false},
		{"curl", "POST", "/api/x", nil, false},
		{"other site", "POST", "/api/x", map[string]string{"Origin": "https://evil.com"}, true},
		{"lookalike host", "POST", "/api/x", map[string]string{"Origin": "https://dash.example.com.evil.com"}, true},
		{"lookalike prefix", "DELETE", "/api/x", map[string]string{"Origin": "https://evil-dash.example.com"}, true},
		{"sandboxed page", "PUT", "/api/x", map[string]string{"Origin": "null"}, true},
		{"cross-site without origin", "POST", "/api/x", map[string]string{"Sec-Fetch-Site": "cross-site"}, true},
		{"sibling subdomain", "POST", "/api/x", map[string]string{"Origin": "https://b.example.com", "Sec-Fetch-Site": "same-site"}, true},
		{"websocket from other site", "GET", "/api/host/terminal", map[string]string{"Upgrade": "websocket", "Origin": "https://evil.com"}, true},
		{"websocket", "GET", "/api/host/terminal", map[string]string{"Upgrade": "websocket", "Origin": "http://internal:9900"}, false},
		{"plain link from other site", "GET", "/api/x", map[string]string{"Sec-Fetch-Site": "cross-site"}, false},
		{"webhook", "POST", "/api/hooks/token", map[string]string{"Origin": "https://evil.com"}, false},
	} {
		r := httptest.NewRequest(tc.method, "http://internal:9900"+tc.path, nil)
		for k, v := range tc.header {
			r.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if got := w.Code == http.StatusForbidden; got != tc.blocked {
			t.Errorf("%s: blocked = %v, want %v", tc.name, got, tc.blocked)
		}
	}
}

func TestCORSMatchesHostExactly(t *testing.T) {
	for origin, want := range map[string]bool{
		"https://dash.example.com": true, "http://dash.example.com:5173": true,
		"https://dash.example.com.evil.com": false, "https://evil.com": false, "null": false,
	} {
		r := httptest.NewRequest("GET", "/api/health", nil)
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		withCORS("dash.example.com", http.NotFoundHandler()).ServeHTTP(w, r)
		if got := w.Header().Get("Access-Control-Allow-Origin") != ""; got != want {
			t.Errorf("%s allowed = %v, want %v", origin, got, want)
		}
	}
	if originIsPublicHost("http://localhost:3000", "localhost") {
		t.Error("another app on localhost was treated as the dashboard")
	}
}
