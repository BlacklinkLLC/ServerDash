package api

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"serverdash/internal/config"
	"serverdash/internal/store"
)

func TestBrowserParseURL(t *testing.T) {
	u, err := browserParseURL("example.com:8080/path")
	if err != nil {
		t.Fatal(err)
	}
	if u.Scheme != "http" || u.Host != "example.com:8080" {
		t.Fatalf("unexpected URL %s", u)
	}
	for _, raw := range []string{"", "ftp://example.com", "https://user:pass@example.com", "http://example.com:99999"} {
		if _, err := browserParseURL(raw); err == nil {
			t.Fatalf("expected error for %q", raw)
		}
	}
}

func TestBrowserRewriteBody(t *testing.T) {
	target, err := url.Parse("https://example.com/docs/page.html")
	if err != nil {
		t.Fatal(err)
	}
	body := browserRewriteBody([]byte(`<html><head><title>x</title></head><body><a href="https://cdn.example.com/a.js">a</a><img src="pic.png"></body></html>`), "text/html", target)
	text := string(body)
	if !strings.Contains(text, `<base href="/api/browser/proxy/`) {
		t.Fatalf("missing proxy base tag: %s", text)
	}
	if !strings.Contains(text, `href="/api/browser/proxy/`) {
		t.Fatalf("absolute link was not proxied: %s", text)
	}
	if !strings.Contains(text, `window.__serverdashProxy`) {
		t.Fatalf("missing browser compatibility shim: %s", text)
	}
}

func TestBrowserRewriteSrcset(t *testing.T) {
	target, err := url.Parse("https://example.com/page.html")
	if err != nil {
		t.Fatal(err)
	}
	body := browserRewriteBody([]byte(`<img srcset="https://cdn.example.com/a.png 1x, /b.png 2x">`), "text/html", target)
	if !strings.Contains(string(body), `srcset="/api/browser/proxy/`) {
		t.Fatalf("srcset was not proxied: %s", body)
	}
}

func TestBrowserParseWebSocketURL(t *testing.T) {
	u, err := browserParseWebSocketURL("wss://example.com/socket")
	if err != nil {
		t.Fatal(err)
	}
	if u.Scheme != "wss" || u.Host != "example.com" {
		t.Fatalf("unexpected websocket URL %s", u)
	}
	for _, raw := range []string{"", "https://example.com", "ws://user:pass@example.com"} {
		if _, err := browserParseWebSocketURL(raw); err == nil {
			t.Fatalf("expected error for %q", raw)
		}
	}
}

// The proxy serves other sites' pages from ServerDash's own origin, so it
// must stay unreachable even for a signed-in admin.
func TestBrowserProxyIsNotRouted(t *testing.T) {
	st, err := store.Open(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	user, err := st.CreateUser(t.Context(), "admin", "correct-horse", store.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	sess, err := st.CreateSession(t.Context(), user.ID, store.Device{})
	if err != nil {
		t.Fatal(err)
	}
	h := New(config.Config{}, nil, st, nil, nil, nil, nil, nil).Routes()
	for _, path := range []string{"/api/browser/proxy/aHR0cDovL2V4YW1wbGUuY29t", "/api/browser/ws/d3M6Ly9leGFtcGxlLmNvbQ"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.AddCookie(&http.Cookie{Name: "serverdash_session", Value: sess.Token})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, rec.Code)
		}
	}
}
