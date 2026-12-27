package sso

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
)

const png = "\x89PNG\x0d\x0a\x1a\x0a and the rest"

func TestFetchPicture(t *testing.T) {
	// Another server on the private network, which must stay out of reach.
	reached := false
	inside := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reached = true; w.Write([]byte(png)) }))
	defer inside.Close()
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			w.Write([]byte(png))
		case "/moved":
			http.Redirect(w, r, "/ok", http.StatusFound)
		case "/inside":
			http.Redirect(w, r, inside.URL, http.StatusFound)
		case "/svg":
			w.Header().Set("Content-Type", "image/png")
			w.Write([]byte(`<svg xmlns="http://www.w3.org/2000/svg"><script/></svg>`))
		case "/big":
			w.Write([]byte(png + strings.Repeat("x", MaxPicture)))
		default:
			http.NotFound(w, r)
		}
	}))
	defer provider.Close()

	for picture, ok := range map[string]bool{
		provider.URL + "/ok":     true,
		provider.URL + "/moved":  true, // the provider may be private itself
		provider.URL + "/inside": false,
		provider.URL + "/svg":    false,
		provider.URL + "/big":    false,
		provider.URL + "/gone":   false,
		inside.URL:               false,
		"http://example.com/a":   false,
		"file:///etc/passwd":     false,
		"":                       false,
	} {
		contentType, _, err := FetchPicture(context.Background(), provider.URL, picture)
		if (err == nil) != ok || ok && contentType != "image/png" {
			t.Errorf("%s: %q, %v", picture, contentType, err)
		}
	}
	if reached {
		t.Error("a server on the private network was contacted")
	}
}

func TestPublicAddress(t *testing.T) {
	for ip, want := range map[string]bool{
		"8.8.8.8": true, "2606:4700::1111": true,
		"127.0.0.1": false, "10.1.2.3": false, "192.168.1.1": false, "172.16.0.1": false, "169.254.169.254": false,
		"100.64.0.1": false, "0.0.0.0": false, "::1": false, "fe80::1": false, "fd00::1": false,
		"::ffff:10.0.0.1": false, "64:ff9b::a00:1": false,
	} {
		if got := publicAddress(netip.MustParseAddr(ip)); got != want {
			t.Errorf("%s: %v", ip, got)
		}
	}
}
