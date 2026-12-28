package api

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"serverdash/internal/secrets"
	"serverdash/internal/store"
)

// phone is an authenticator app. steps ahead saves waiting for a new code.
func phone(secret string, ahead int64) string {
	key, _ := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	m := hmac.New(sha1.New, key)
	_ = binary.Write(m, binary.BigEndian, time.Now().Unix()/30+ahead)
	sum := m.Sum(nil)
	n := binary.BigEndian.Uint32(sum[sum[19]&15:]) & 0x7fffffff
	return fmt.Sprintf("%06d", n%1_000_000)
}

func secretServer(t *testing.T) *Server {
	t.Helper()
	s := testServer(t)
	box, err := secrets.Open(filepath.Join(t.TempDir(), "secret.key"))
	if err != nil {
		t.Fatal(err)
	}
	s.store.SetSecrets(box)
	return s
}

func answer(t *testing.T, w *httptest.ResponseRecorder, status int, into any) {
	t.Helper()
	if w.Code != status {
		t.Fatalf("%d, want %d: %s", w.Code, status, w.Body)
	}
	if into != nil {
		if err := json.Unmarshal(w.Body.Bytes(), into); err != nil {
			t.Fatal(err)
		}
	}
}

func cookieFrom(w *httptest.ResponseRecorder, name string) string {
	for _, c := range w.Result().Cookies() {
		if c.Name == name {
			return c.Value
		}
	}
	return ""
}

// password signs in with the password alone, and secondStep goes on.
func password(h http.Handler, name string) *httptest.ResponseRecorder {
	return call(h, "POST", "/api/auth/login", fmt.Sprintf(`{"username":%q,"password":"password1"}`, name), "")
}

func secondStep(h http.Handler, token, code string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", "/api/auth/two-step", strings.NewReader(fmt.Sprintf(`{"code":%q}`, code)))
	r.AddCookie(&http.Cookie{Name: stepCookie, Value: token})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// addApp sets an authenticator app up through the API.
func addApp(t *testing.T, h http.Handler, cookie string) (secret string, codes []string) {
	t.Helper()
	var app struct{ Secret, URI string }
	answer(t, call(h, "POST", "/api/profile/two-step/app", `{"password":"password1"}`, cookie), 200, &app)
	want(t, h, 400, "POST", "/api/profile/two-step/app/confirm", `{"code":"0"}`, cookie)
	var got struct{ RecoveryCodes []string }
	// One step back, so that the current code is still unused.
	answer(t, call(h, "POST", "/api/profile/two-step/app/confirm", fmt.Sprintf(`{"code":%q}`, phone(app.Secret, -1)), cookie), 200, &got)
	return app.Secret, got.RecoveryCodes
}

func TestSecondStep(t *testing.T) {
	s := secretServer(t)
	h := s.Routes()
	cookie := signedIn(t, s, "ana", store.RoleAdmin)

	want(t, h, 403, "POST", "/api/profile/two-step/app", `{"password":"wrong"}`, cookie)
	secret, codes := addApp(t, h, cookie)
	if len(codes) != 8 {
		t.Fatalf("recovery codes: %q", codes)
	}
	var stored string
	_ = s.store.DB.QueryRow(`SELECT secret FROM user_totp`).Scan(&stored)
	if stored == "" || strings.Contains(stored, secret) {
		t.Errorf("stored as %q", stored)
	}

	// The password alone doesn't sign anyone in any more.
	w := password(h, "ana")
	var need struct{ TwoStep stepNeeded }
	answer(t, w, 200, &need)
	step := cookieFrom(w, stepCookie)
	if cookieFrom(w, "serverdash_session") != "" || step == "" || !need.TwoStep.App {
		t.Fatalf("after the password: %v %s", w.Header(), w.Body)
	}
	want(t, h, 401, "GET", "/api/auth/me", "", step)
	if w := secondStep(h, step, "000000"); w.Code != 401 {
		t.Errorf("a wrong code: %d", w.Code)
	}
	if w := secondStep(h, "made-up", phone(secret, 0)); w.Code != 410 {
		t.Errorf("without a password first: %d", w.Code)
	}
	code := phone(secret, 0)
	w = secondStep(h, step, code[:3]+" "+code[3:])
	if w.Code != 200 {
		t.Fatalf("the right code: %d %s", w.Code, w.Body)
	}
	want(t, h, 200, "GET", "/api/auth/me", "", cookieFrom(w, "serverdash_session"))
	if w := secondStep(h, step, phone(secret, 1)); w.Code != 410 {
		t.Errorf("going back to a finished sign-in: %d", w.Code)
	}
	// Someone who saw the code can't use it as well.
	if w := secondStep(h, cookieFrom(password(h, "ana"), stepCookie), code); w.Code != 401 {
		t.Errorf("the same code again: %d", w.Code)
	}

	recovery := func() int {
		return secondStep(h, cookieFrom(password(h, "ana"), stepCookie), strings.ToUpper(codes[0])).Code
	}
	if a, b := recovery(), recovery(); a != 200 || b != 401 {
		t.Errorf("a recovery code: %d, then %d", a, b)
	}

	// Guessing runs out, even starting over from the password.
	last := 0
	for range guessesPerCode + 1 {
		last = secondStep(h, cookieFrom(password(h, "ana"), stepCookie), "000000").Code
	}
	if last != 429 {
		t.Errorf("after many wrong codes: %d", last)
	}

	want(t, h, 403, "POST", "/api/profile/two-step/remove", `{"password":"wrong","remove":"app"}`, cookie)
	want(t, h, 200, "POST", "/api/profile/two-step/remove", `{"password":"password1","remove":"app"}`, cookie)
	if w := password(h, "ana"); cookieFrom(w, "serverdash_session") == "" {
		t.Errorf("after turning it off: %s", w.Body)
	}
	if left, _ := s.store.TwoStep(context.Background(), idOf(t, s, "ana")); left.Recovery != 0 {
		t.Errorf("%d recovery codes left", left.Recovery)
	}
	for _, e := range entries(t, s, store.AuditFilter{}) {
		if all := fmt.Sprint(e); strings.Contains(all, secret) || strings.Contains(all, code) || strings.Contains(all, codes[0]) {
			t.Errorf("a secret in the audit log: %s", all)
		}
	}
}

func TestSecondStepTimesOut(t *testing.T) {
	var q steps
	q.put("a", step{userID: 1})
	q.open["a"] = step{userID: 1, until: time.Now().Add(-time.Second)}
	if _, ok := q.get("a"); ok {
		t.Error("still open")
	}
	q.put("b", step{userID: 1})
	if len(q.open) != 1 {
		t.Errorf("%d kept", len(q.open))
	}
	if _, ok := q.take("b"); !ok {
		t.Error("not there")
	}
	if _, ok := q.take("b"); ok {
		t.Error("taken twice")
	}
}

func TestAdminHelpsSomeoneBackIn(t *testing.T) {
	s := secretServer(t)
	h := s.Routes()
	admin := signedIn(t, s, "admin", store.RoleAdmin)
	ben := signedIn(t, s, "ben", store.RoleViewer)
	helper, _ := userWith(t, s, "helper", store.PermUsersManage, store.PermContainersView, store.PermContainersLogs, store.PermKubernetesView, store.PermKubernetesLogs)
	addApp(t, h, ben)
	addApp(t, h, admin)
	path := func(name, what string) string { return fmt.Sprintf("/api/users/%d/%s", idOf(t, s, name), what) }
	for _, what := range []string{"two-step", "sessions"} {
		want(t, h, 403, "DELETE", path("admin", what), "", helper) // more powerful than they are
		want(t, h, 400, "DELETE", path("admin", what), "", admin)  // their own needs their password
		want(t, h, 403, "DELETE", path("admin", what), "", ben)
	}
	if w := call(h, "GET", "/api/users", "", admin); strings.Count(w.Body.String(), `"twoStep":true`) != 2 {
		t.Errorf("users: %s", w.Body)
	}
	want(t, h, 200, "DELETE", path("ben", "two-step"), "", helper)
	if w := password(h, "ben"); cookieFrom(w, "serverdash_session") == "" {
		t.Errorf("ben still needs a second step: %s", w.Body)
	}
	want(t, h, 200, "GET", "/api/auth/me", "", ben)
	want(t, h, 200, "DELETE", path("ben", "sessions"), "", helper)
	want(t, h, 401, "GET", "/api/auth/me", "", ben)
}

func TestDevices(t *testing.T) {
	s := testServer(t)
	h := s.Routes()
	here := signedIn(t, s, "ana", store.RoleViewer)
	other := signedIn(t, s, "ben", store.RoleViewer)
	var tokens []string
	for range 3 {
		tokens = append(tokens, cookieFrom(password(h, "ana"), "serverdash_session"))
	}
	list := func() (out struct{ Sessions []sessionDTO }) {
		w := call(h, "GET", "/api/profile/sessions", "", here)
		answer(t, w, 200, &out)
		for _, token := range append(tokens, here) {
			if strings.Contains(w.Body.String(), token) {
				t.Error("the list gives away a session")
			}
		}
		return out
	}
	got := list().Sessions
	if len(got) != 4 {
		t.Fatalf("%+v", got)
	}
	current := 0
	for _, d := range got {
		if d.Current {
			current++
		}
	}
	if current != 1 {
		t.Errorf("%d are this one", current)
	}
	find := func(token string) string { return store.Session{Token: token}.PublicID() }
	want(t, h, 404, "DELETE", "/api/profile/sessions/"+find(other), "", here) // someone else's
	want(t, h, 200, "GET", "/api/auth/me", "", other)
	want(t, h, 200, "DELETE", "/api/profile/sessions/"+find(tokens[0]), "", here)
	want(t, h, 401, "GET", "/api/auth/me", "", tokens[0])
	want(t, h, 200, "GET", "/api/auth/me", "", tokens[1])
	want(t, h, 200, "DELETE", "/api/profile/sessions", "", here)
	want(t, h, 401, "GET", "/api/auth/me", "", tokens[1])
	if n := len(list().Sessions); n != 1 {
		t.Errorf("%d left", n)
	}

	// A new password signs whoever had the old one out.
	admin := signedIn(t, s, "admin", store.RoleAdmin)
	want(t, h, 200, "PUT", fmt.Sprintf("/api/users/%d/password", idOf(t, s, "ana")), `{"password":"password2"}`, admin)
	want(t, h, 401, "GET", "/api/auth/me", "", here)
	want(t, h, 200, "PUT", fmt.Sprintf("/api/users/%d/password", idOf(t, s, "admin")), `{"password":"password2"}`, admin)
	want(t, h, 200, "GET", "/api/auth/me", "", admin)
}

func TestLastUsedIsKeptNowAndThen(t *testing.T) {
	s := testServer(t)
	h := s.Routes()
	cookie := signedIn(t, s, "ana", store.RoleViewer)
	seen := func() (at int64, ip string) {
		call(h, "GET", "/api/auth/me", "", cookie)
		if err := s.store.DB.QueryRow(`SELECT last_seen, ip FROM sessions`).Scan(&at, &ip); err != nil {
			t.Fatal(err)
		}
		return at, ip
	}
	if _, ip := seen(); ip != "" {
		t.Error("written on every request")
	}
	_, _ = s.store.DB.Exec(`UPDATE sessions SET last_seen = 0`) // from an older version
	if at, ip := seen(); time.Now().Unix()-at > 5 || ip != "192.0.2.1" {
		t.Errorf("last used %d from %q", at, ip)
	}
}

func TestSigningOutADeviceClosesItsTerminals(t *testing.T) {
	defer func(d time.Duration) { recheckEvery = d }(recheckEvery)
	recheckEvery = 10 * time.Millisecond
	s := testServer(t)
	s.Routes()
	cookie := signedIn(t, s, "ana", store.RoleAdmin)
	user, _ := s.store.UserBySession(t.Context(), cookie)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w, done := s.watchAccess(w, r, user, anyUser)
		defer done()
		if conn, err := s.upgrader.Upgrade(w, r, nil); err == nil {
			defer conn.Close()
			_, _, _ = conn.ReadMessage()
		}
	}))
	defer srv.Close()
	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), http.Header{"Cookie": {"serverdash_session=" + cookie}})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := s.store.DeleteSession(t.Context(), cookie); err != nil {
		t.Fatal(err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	if _, _, err := conn.ReadMessage(); err == nil || strings.Contains(err.Error(), "timeout") {
		t.Errorf("the terminal stayed open: %v", err)
	}
}

func TestReplicasAskForTheSecondStep(t *testing.T) {
	primary, replica, ctx := secretServer(t), secretServer(t), context.Background()
	secret, codes := addApp(t, primary.Routes(), signedIn(t, primary, "ana", store.RoleAdmin))
	h := replica.Routes()
	sync := func(change func(*store.ReplicatedUser)) {
		t.Helper()
		users, err := primary.store.ExportUsers(ctx)
		if err != nil {
			t.Fatal(err)
		}
		// Through JSON, as between two servers.
		raw, _ := json.Marshal(users)
		users = nil
		_ = json.Unmarshal(raw, &users)
		if change != nil {
			change(&users[0])
		}
		if err := replica.store.ReplaceUsers(ctx, users, nil); err != nil {
			t.Fatal(err)
		}
	}
	try := func(code string) int {
		t.Helper()
		w := password(h, "ana")
		if cookieFrom(w, "serverdash_session") != "" {
			t.Fatal("the replica let someone in with only the password")
		}
		return secondStep(h, cookieFrom(w, stepCookie), code).Code
	}
	sync(nil)
	code := phone(secret, 0)
	if got := try(code); got != 200 {
		t.Errorf("a code on the replica: %d", got)
	}
	sync(nil)
	if got := try(code); got != 401 {
		t.Errorf("the same code after another sync: %d", got)
	}
	// A primary from before this feature changes nothing.
	sync(func(u *store.ReplicatedUser) { u.TwoStep = nil })
	if got := try(codes[0]); got != 200 {
		t.Errorf("a recovery code on the replica: %d", got)
	}
	// If the primary can't read the secret, that isn't a way in.
	sync(func(u *store.ReplicatedUser) { u.TwoStep.AppSecret = "" })
	if got := try(phone(secret, 1)); got != 401 {
		t.Errorf("without the secret: %d", got)
	}
	if got := try(codes[1]); got != 200 {
		t.Errorf("a recovery code without the secret: %d", got)
	}
}
