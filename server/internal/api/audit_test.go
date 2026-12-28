package api

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"serverdash/internal/auth"
	"serverdash/internal/store"
)

// A new route that changes something needs a rule in auditRules, or a reason
// in notAudited.
func TestEveryChangeIsAudited(t *testing.T) {
	s := testServer(t)
	s.Routes()
	registered := map[string]bool{}
	for _, p := range s.routes.patterns {
		registered[p] = true
		_, audited := auditRules[p]
		if _, skipped := notAudited[p]; !strings.HasPrefix(p, "GET ") && !audited && !skipped {
			t.Errorf("%s changes something but isn't in the audit log", p)
		}
	}
	for p := range auditRules {
		if !registered[p] {
			t.Errorf("audit rule for %q matches no route", p)
		}
	}
	for p := range registered {
		if strings.Contains(p, "audit") && !strings.HasPrefix(p, "GET ") {
			t.Errorf("%s could change the audit log", p)
		}
	}
}

func call(h http.Handler, method, path, body, cookie string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if cookie != "" {
		r.AddCookie(&http.Cookie{Name: auth.CookieName, Value: cookie})
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func signedIn(t *testing.T, s *Server, name string, role store.Role) string {
	t.Helper()
	u, err := s.store.CreateUser(context.Background(), name, "password1", role)
	if err != nil {
		t.Fatal(err)
	}
	sess, err := s.store.CreateSession(context.Background(), u.ID, store.Device{})
	if err != nil {
		t.Fatal(err)
	}
	return sess.Token
}

func entries(t *testing.T, s *Server, f store.AuditFilter) []store.AuditEntry {
	t.Helper()
	if f.Limit == 0 {
		f.Limit = 1000
	}
	list, err := s.store.ListAudit(context.Background(), f)
	if err != nil {
		t.Fatal(err)
	}
	return list
}

func TestAuditRecordsWhoWhatAndResult(t *testing.T) {
	s := testServer(t)
	h := s.Routes()
	admin, viewer := signedIn(t, s, "ana", store.RoleAdmin), signedIn(t, s, "vic", store.RoleViewer)

	call(h, "POST", "/api/users", `{"username":"new","password":"hunter2-secret","role":"operator"}`, admin)
	call(h, "POST", "/api/users", `{"username":"x","password":"hunter2-secret","role":"admin"}`, viewer)
	call(h, "PUT", "/api/users/3/password", `{"password":"hunter2-secret"}`, admin)
	call(h, "DELETE", "/api/users/3", "", admin)
	call(h, "POST", "/api/auth/login", `{"username":"ana","password":"password1"}`, "")
	call(h, "POST", "/api/auth/login", `{"username":"ana","password":"hunter2-secret"}`, "")
	// Someone types the password in the wrong box.
	call(h, "POST", "/api/auth/login", `{"username":"hunter2-secret","password":""}`, "")
	call(h, "POST", "/api/auth/logout", "", viewer)

	var got []string
	list := entries(t, s, store.AuditFilter{})
	for i := len(list) - 1; i >= 0; i-- {
		e := list[i]
		got = append(got, fmt.Sprintf("%s|%s|%s|%s|%s|%s", e.User, e.Action, e.Target, e.Result, e.IP, e.Detail))
	}
	want := []string{
		"ana|user.create|new|success|192.0.2.1|role: operator",
		"vic|user.create|x|denied|192.0.2.1|role: admin",
		"ana|user.password|new|success|192.0.2.1|",
		"ana|user.delete|new|success|192.0.2.1|",
		"ana|auth.login||success|192.0.2.1|password",
		"|auth.login|ana|denied|192.0.2.1|password",
		"|auth.login|unknown username|denied|192.0.2.1|password",
		"vic|auth.logout||success|192.0.2.1|",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if strings.Contains(strings.Join(got, "\n"), "hunter2") {
		t.Fatal("a password reached the log")
	}
}

func TestAuditIsAppendOnly(t *testing.T) {
	s, ctx := testServer(t), context.Background()
	s.store.RecordAudit(store.AuditEntry{Action: "a.new", Result: store.AuditSuccess})
	s.store.RecordAudit(store.AuditEntry{Action: "a.old", Result: store.AuditSuccess, At: time.Now().AddDate(0, 0, -400)})
	if _, err := s.store.DB.ExecContext(ctx, `UPDATE audit_log SET user = 'x'`); err == nil {
		t.Error("an entry was edited")
	}
	if _, err := s.store.DB.ExecContext(ctx, `DELETE FROM audit_log`); err == nil {
		t.Error("recent entries were deleted")
	}
	if err := s.store.PruneAudit(ctx, time.Now().AddDate(0, 0, -365)); err != nil {
		t.Fatal(err)
	}
	if list := entries(t, s, store.AuditFilter{}); len(list) != 1 || list[0].Action != "a.new" {
		t.Errorf("after pruning: %+v", list)
	}
}

func TestAuditFiltersAndExport(t *testing.T) {
	s := testServer(t)
	h := s.Routes()
	admin, operator := signedIn(t, s, "ana", store.RoleAdmin), signedIn(t, s, "olu", store.RoleOperator)
	for i := range 1500 {
		s.store.RecordAudit(store.AuditEntry{User: "bot", Action: "container.restart", Target: fmt.Sprintf("web_%d", i), Result: store.AuditSuccess})
	}
	s.store.RecordAudit(store.AuditEntry{User: "=cmd()", Action: "script.run", Target: "50%", Result: store.AuditFailed})

	if n := len(entries(t, s, store.AuditFilter{Area: "script"})); n != 1 {
		t.Errorf("area filter matched %d", n)
	}
	if n := len(entries(t, s, store.AuditFilter{Search: "0%"})); n != 1 {
		t.Errorf("%% in a search is a wildcard: %d matches", n)
	}
	if n := len(entries(t, s, store.AuditFilter{To: time.Now().Add(-time.Hour)})); n != 0 {
		t.Errorf("time filter matched %d", n)
	}
	for _, path := range []string{"/api/audit", "/api/audit/export?format=csv"} {
		if w := call(h, "GET", path, "", operator); w.Code != http.StatusForbidden {
			t.Errorf("operator got %d from %s", w.Code, path)
		}
	}
	rows, err := csv.NewReader(call(h, "GET", "/api/audit/export?format=csv&q=web_", "", admin).Body).ReadAll()
	if err != nil || len(rows) != 1501 {
		t.Errorf("CSV has %d rows, %v", len(rows), err)
	}
	if body := call(h, "GET", "/api/audit/export?format=csv&area=script", "", admin).Body.String(); !strings.Contains(body, "'=cmd()") {
		t.Errorf("a formula was exported as is: %s", body)
	}
	var list []store.AuditEntry
	if err := json.Unmarshal(call(h, "GET", "/api/audit/export?format=json&user=bot", "", admin).Body.Bytes(), &list); err != nil || len(list) != 1500 {
		t.Errorf("JSON has %d entries, %v", len(list), err)
	}
}

func TestGuessingCannotFloodTheLog(t *testing.T) {
	s := testServer(t)
	for range 500 {
		s.audit(store.AuditEntry{Action: "auth.login", Result: store.AuditDenied})
	}
	// Twice the limit in case a minute ticks over meanwhile.
	if n := len(entries(t, s, store.AuditFilter{})); n < maxAnonPerMinute || n > 2*maxAnonPerMinute {
		t.Errorf("%d entries", n)
	}
	s.audit(store.AuditEntry{User: "ana", Action: "script.run", Result: store.AuditFailed})
	if len(entries(t, s, store.AuditFilter{User: "ana"})) != 1 {
		t.Error("the limit also dropped a signed-in user's action")
	}
}

func TestShellSessionsAreLoggedOpenAndClosed(t *testing.T) {
	s := testServer(t)
	srv := httptest.NewServer(s.audited(auditRule{action: "shell.host", session: true}, func(w http.ResponseWriter, r *http.Request) {
		conn, err := s.upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		_, _, _ = conn.ReadMessage()
	}))
	defer srv.Close()
	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if list := entries(t, s, store.AuditFilter{}); len(list) != 1 || list[0].Detail != "opened" {
		t.Fatalf("while open: %+v", list)
	}
	conn.Close()
	for range 100 {
		if len(entries(t, s, store.AuditFilter{})) == 2 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if list := entries(t, s, store.AuditFilter{}); len(list) != 2 || !strings.HasPrefix(list[0].Detail, "closed after") {
		t.Fatalf("after closing: %+v", list)
	}
}

func TestClientIP(t *testing.T) {
	s := testServer(t)
	for _, tc := range []struct{ trusted, remote, forwarded, want string }{
		{"", "203.0.113.9:1", "1.2.3.4", "203.0.113.9"},                            // nobody trusted: ignore the header
		{"127.0.0.1", "127.0.0.1:1", "198.51.100.7", "198.51.100.7"},               // tunnel on this machine
		{"127.0.0.1", "127.0.0.1:1", "6.6.6.6, 198.51.100.7", "198.51.100.7"},      // the client faked an earlier hop
		{"127.0.0.1", "203.0.113.9:1", "6.6.6.6", "203.0.113.9"},                   // went around the proxy
		{"127.0.0.1, 10.0.0.0/8", "127.0.0.1:1", "8.8.8.8, 10.1.1.1", "8.8.8.8"},   // two proxies
		{"172.16.0.0/12", "[::ffff:172.17.0.1]:1", "198.51.100.7", "198.51.100.7"}, // IPv4 written as IPv6
		{"127.0.0.1", "127.0.0.1:1", "<script>", "127.0.0.1"},                      // junk
		{"127.0.0.1", "127.0.0.1:1", "", "127.0.0.1"},
	} {
		p, err := ParseTrustedProxies(tc.trusted)
		if err != nil {
			t.Fatal(err)
		}
		s.SetTrustedProxies(p)
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = tc.remote
		if tc.forwarded != "" {
			r.Header.Set("X-Forwarded-For", tc.forwarded)
		}
		if got := s.clientIP(r); got != tc.want {
			t.Errorf("%+v: got %s", tc, got)
		}
	}
	if _, err := ParseTrustedProxies("cloudflare"); err == nil {
		t.Error("accepted a name")
	}
}
