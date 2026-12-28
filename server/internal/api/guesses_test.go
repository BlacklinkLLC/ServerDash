package api

import (
	"bytes"
	"fmt"
	"log"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"serverdash/internal/store"
)

func TestWebhookTokensStayOutOfTheLog(t *testing.T) {
	var out bytes.Buffer
	log.SetOutput(&out)
	defer log.SetOutput(os.Stderr)
	h := testServer(t).Routes()
	for _, p := range []string{"/api/hooks/s3cret", "//api/hooks/s3cret", "/api/h%6Foks/s3cret", "/api/hooks//s3cret", "/api/cluster/nodes/n/proxy/api/hooks/s3cret"} {
		call(h, "POST", p, "", "")
	}
	if strings.Contains(out.String(), "s3cret") || strings.Count(out.String(), "/hooks/…") != 5 {
		t.Errorf("log: %s", out.String())
	}
}

func TestPasswordGuessingIsLimited(t *testing.T) {
	s := testServer(t)
	now := time.Now()
	s.guesses.now = func() time.Time { return now }
	h := s.Routes()
	signedIn(t, s, "ana", store.RoleAdmin)
	signedIn(t, s, "ben", store.RoleViewer)
	login := func(ip, name, password string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(fmt.Sprintf(`{"username":%q,"password":%q}`, name, password)))
		r.RemoteAddr = ip
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	const here, there = "192.0.2.1:5", "192.0.2.2:5"

	// Signing in starts the count over.
	for range 2 {
		for range guessesPerName - 1 {
			if w := login(here, "ana", "wrong"); w.Code != 401 {
				t.Fatalf("a wrong password: %d", w.Code)
			}
		}
		if w := login(here, "ana", "password1"); w.Code != 200 {
			t.Fatalf("the right password: %d %s", w.Code, w.Body)
		}
	}
	for range guessesPerName {
		login(here, "ben", "wrong")
	}
	w := login(here, "ben", "password1")
	if w.Code != 429 || w.Header().Get("Retry-After") == "" || !strings.Contains(w.Body.String(), "Wait 15 minutes") {
		t.Errorf("after too many: %d %v %s", w.Code, w.Header(), w.Body)
	}
	if e := entries(t, s, store.AuditFilter{})[0]; e.Target != "ben" || e.Result != store.AuditDenied || e.Detail != "too many tries" {
		t.Errorf("audit: %+v", e)
	}
	// Nobody else is locked out.
	if w := login(there, "ben", "password1"); w.Code != 200 {
		t.Errorf("ben from elsewhere: %d", w.Code)
	}
	if w := login(here, "ana", "password1"); w.Code != 200 {
		t.Errorf("someone else behind the same proxy: %d", w.Code)
	}
	now = now.Add(guessWindow)
	if w := login(here, "ben", "password1"); w.Code != 200 {
		t.Errorf("after waiting: %d", w.Code)
	}

	// Trying many names from one address runs out too, whatever address in
	// its own IPv6 network it uses.
	for i := range guessesPerAddress {
		login(fmt.Sprintf("[2001:db8::%x]:5", i), fmt.Sprint("name", i), "wrong")
	}
	if w := login("[2001:db8::ffff]:5", "ana", "password1"); w.Code != 429 {
		t.Errorf("after trying many names: %d", w.Code)
	}
}

func TestGuessLimitStaysSmall(t *testing.T) {
	var l guessLimit
	for i := range maxGuessKeys + 100 {
		l.try(fmt.Sprint(i), 5)
	}
	if len(l.keys) > maxGuessKeys {
		t.Errorf("%d keys", len(l.keys))
	}
}
