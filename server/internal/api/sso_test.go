package api

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"

	"serverdash/internal/auth"
	"serverdash/internal/config"
	"serverdash/internal/secrets"
	"serverdash/internal/sso"
	"serverdash/internal/store"
)

func testServer(t *testing.T) *Server {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return New(config.Config{}, nil, st, nil, nil, nil, nil, nil)
}

func signRS256(t *testing.T, key *rsa.PrivateKey, claims map[string]any) string {
	t.Helper()
	s, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: jose.JSONWebKey{Key: key, KeyID: "k"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := jwt.Signed(s).Claims(claims).Serialize()
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// fakeProvider is a small OpenID provider that checks PKCE.
type fakeProvider struct {
	*httptest.Server
	key       *rsa.PrivateKey
	query     url.Values // from the last authorization request
	subject   string
	nonce     string // overrides the real one
	exchanges int
}

func newProvider(t *testing.T) *fakeProvider {
	p := &fakeProvider{subject: "sub-1"}
	p.key, _ = rsa.GenerateKey(rand.Reader, 2048)
	mux := http.NewServeMux()
	p.Server = httptest.NewServer(mux)
	t.Cleanup(p.Close)
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"issuer": p.URL, "authorization_endpoint": p.URL + "/auth", "token_endpoint": p.URL + "/token",
			"jwks_uri": p.URL + "/keys", "id_token_signing_alg_values_supported": []string{"RS256"},
		})
	})
	mux.HandleFunc("/keys", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &p.key.PublicKey, KeyID: "k", Algorithm: "RS256", Use: "sig"}}})
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		p.exchanges++
		sum := sha256.Sum256([]byte(r.FormValue("code_verifier")))
		if base64.RawURLEncoding.EncodeToString(sum[:]) != p.query.Get("code_challenge") {
			http.Error(w, `{"error":"invalid_grant"}`, http.StatusBadRequest)
			return
		}
		nonce := p.query.Get("nonce")
		if p.nonce != "" {
			nonce = p.nonce
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"access_token":"at","token_type":"Bearer","id_token":%q}`, signRS256(t, p.key, map[string]any{
			"iss": p.URL, "aud": "client", "sub": p.subject, "nonce": nonce, "exp": time.Now().Add(time.Hour).Unix(),
			"email": "admin@example.com", "preferred_username": "admin",
		}))
	})
	return p
}

// signIn runs the browser's side of the flow and returns the final response.
func (p *fakeProvider) signIn(t *testing.T, h http.Handler, tamper func(q url.Values, c *http.Cookie)) *http.Response {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/auth/oidc/login", nil))
	target, err := url.Parse(w.Header().Get("Location"))
	if err != nil || len(w.Result().Cookies()) != 1 {
		t.Fatalf("login redirect = %q, %v", w.Header().Get("Location"), err)
	}
	p.query = target.Query()
	q := url.Values{"code": {"c"}, "state": {p.query.Get("state")}}
	cookie := w.Result().Cookies()[0]
	if tamper != nil {
		tamper(q, cookie)
	}
	r := httptest.NewRequest("GET", "/api/auth/oidc/callback?"+q.Encode(), nil)
	r.AddCookie(cookie)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w.Result()
}

func session(res *http.Response) *http.Cookie {
	for _, c := range res.Cookies() {
		if c.Name == auth.CookieName {
			return c
		}
	}
	return nil
}

func TestOIDCSignIn(t *testing.T) {
	s, p, ctx := testServer(t), newProvider(t), context.Background()
	// Same username and email as the SSO user: neither may match.
	local, err := s.store.CreateUser(ctx, "admin", "password1", store.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	o, err := sso.NewOIDC(sso.OIDCConfig{Issuer: p.URL, ClientID: "client", RedirectURL: "http://localhost/api/auth/oidc/callback"}, "")
	if err != nil {
		t.Fatal(err)
	}
	s.SetSSO(sso.Fixed(o, nil))
	h := s.Routes()

	res := p.signIn(t, h, nil)
	if res.Header.Get("Location") != "/?sso=pending" || session(res) != nil {
		t.Fatalf("unknown user got %q, session %v", res.Header.Get("Location"), session(res))
	}
	if got := p.query.Get("scope"); got != "openid profile email" {
		t.Errorf("scope = %q", got)
	}
	if p.query.Get("code_challenge_method") != "S256" || p.query.Get("response_type") != "code" {
		t.Errorf("not the code flow with PKCE S256: %v", p.query)
	}

	list, _ := s.store.ListIdentities(ctx)
	if len(list) != 1 || list[0].Subject != "sub-1" || list[0].UserID != 0 {
		t.Fatalf("waiting list = %+v", list)
	}
	u, err := s.store.ApproveIdentity(ctx, list[0].ID, store.RoleViewer)
	if err != nil || u.ID == local.ID || u.Role != store.RoleViewer {
		t.Fatalf("approved = %+v, %v", u, err)
	}
	if _, err := s.store.VerifyPassword(ctx, u.Username, "!"); err == nil {
		t.Error("an SSO account accepted a password")
	}

	res = p.signIn(t, h, nil)
	c := session(res)
	if res.Header.Get("Location") != "/" || c == nil {
		t.Fatalf("approved user got %q", res.Header.Get("Location"))
	}
	if got, err := s.store.UserBySession(ctx, c.Value); err != nil || got.ID != u.ID {
		t.Fatalf("session user = %+v, %v", got, err)
	}

	exchanges := p.exchanges
	for name, tamper := range map[string]func(url.Values, *http.Cookie){
		"wrong state":     func(q url.Values, _ *http.Cookie) { q.Set("state", "x") },
		"another browser": func(_ url.Values, c *http.Cookie) { c.Name = "other" },
		"provider error":  func(q url.Values, _ *http.Cookie) { q.Set("error", "access_denied") },
	} {
		if res := p.signIn(t, h, tamper); session(res) != nil || !strings.HasPrefix(res.Header.Get("Location"), "/?sso=") {
			t.Errorf("%s: signed in", name)
		}
	}
	if p.exchanges != exchanges {
		t.Error("a rejected callback still used its code")
	}
	if res := p.signIn(t, h, func(q url.Values, c *http.Cookie) {
		f, _ := sso.DecodeFlow(c.Value)
		f.Verifier = "wrong"
		c.Value = f.Encode()
	}); session(res) != nil {
		t.Error("wrong PKCE verifier: signed in")
	}
	p.nonce = "replayed"
	if res := p.signIn(t, h, nil); session(res) != nil {
		t.Error("wrong nonce: signed in")
	}

	// Unlinking ends the access it gave.
	if err := s.store.DeleteIdentity(ctx, list[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.store.UserBySession(ctx, c.Value); err == nil {
		t.Error("session survived unlinking")
	}
}

func TestCloudflareAccess(t *testing.T) {
	s, ctx := testServer(t), context.Background()
	admin, _ := s.store.CreateUser(ctx, "admin", "password1", store.RoleAdmin)
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	const issuer = "https://team.cloudflareaccess.com"
	token := signRS256(t, key, map[string]any{"iss": issuer, "aud": []string{"aud"}, "sub": "u1", "email": "me@example.com", "exp": time.Now().Add(time.Hour).Unix()})
	do := func(h http.Handler, method, path, token string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, nil)
		r.Header.Set(sso.AccessHeader, token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	if w := do(s.Routes(), "GET", "/api/auth/me", token); w.Code != http.StatusUnauthorized {
		t.Fatalf("Access mode is off, but its header gave %d", w.Code)
	}
	s.SetSSO(sso.Fixed(nil, sso.NewAccessWithKeys(issuer, "aud", &oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&key.PublicKey}})))
	h := s.Routes()
	if w := do(h, "GET", "/api/auth/me", token); w.Code != http.StatusUnauthorized {
		t.Fatalf("unknown Access user got %d", w.Code)
	}
	if w := do(h, "GET", "/api/auth/providers", token); !strings.Contains(w.Body.String(), "me@example.com") {
		t.Errorf("providers = %s", w.Body)
	}
	list, _ := s.store.ListIdentities(ctx)
	if len(list) != 1 {
		t.Fatalf("waiting list = %+v", list)
	}
	if err := s.store.LinkIdentity(ctx, list[0].ID, admin.ID); err != nil {
		t.Fatal(err)
	}
	if w := do(h, "GET", "/api/auth/me", token); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"admin"`) {
		t.Fatalf("linked Access user got %d %s", w.Code, w.Body)
	}
	if w := do(h, "GET", "/api/auth/me", token[:len(token)-8]+"AAAAAAAA"); w.Code != http.StatusUnauthorized {
		t.Errorf("tampered token got %d", w.Code)
	}
	if w := do(h, "POST", "/api/auth/logout", token); !strings.Contains(w.Body.String(), sso.AccessLogoutPath) {
		t.Errorf("logout = %s", w.Body)
	}
}

func TestReplicasMirrorLinks(t *testing.T) {
	primary, replica, ctx := testServer(t).store, testServer(t).store, context.Background()
	u, _ := primary.CreateUser(ctx, "ana", "password1", store.RoleOperator)
	if err := primary.SeenIdentity(ctx, store.Identity{Issuer: "i", Subject: "s"}); err != nil {
		t.Fatal(err)
	}
	list, _ := primary.ListIdentities(ctx)
	if err := primary.LinkIdentity(ctx, list[0].ID, u.ID); err != nil {
		t.Fatal(err)
	}
	sync := func() []store.ReplicatedUser {
		users, err := primary.ExportUsers(ctx)
		if err == nil {
			err = replica.ReplaceUsers(ctx, users, nil)
		}
		if err != nil {
			t.Fatal(err)
		}
		return users
	}
	users := sync()
	if got, err := replica.UserByIdentity(ctx, "i", "s"); err != nil || got.Username != "ana" {
		t.Fatalf("on the replica: %+v, %v", got, err)
	}
	// A primary from before this feature says nothing about links.
	users[0].Identities = nil
	if err := replica.ReplaceUsers(ctx, users, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := replica.UserByIdentity(ctx, "i", "s"); err != nil {
		t.Error("an older primary removed the link")
	}
	if err := primary.DeleteIdentity(ctx, list[0].ID); err != nil {
		t.Fatal(err)
	}
	sync()
	if _, err := replica.UserByIdentity(ctx, "i", "s"); err == nil {
		t.Error("the link outlived its removal on the primary")
	}
}

func TestSSOSettingsInTheApp(t *testing.T) {
	s, p, ctx := testServer(t), newProvider(t), context.Background()
	box, err := secrets.Open(filepath.Join(t.TempDir(), "secret.key"))
	if err != nil {
		t.Fatal(err)
	}
	s.SetSSO(sso.NewManager(ctx, s.store, box, sso.OIDCConfig{}, sso.AccessSettings{}, "localhost"))
	h := s.Routes()
	admin := signedIn(t, s, "admin", store.RoleAdmin)
	manager, _ := userWith(t, s, "manager", store.PermUsersManage, store.PermSettings)
	body := fmt.Sprintf(`{"enabled":true,"issuer":%q,"clientId":"client","clientSecret":"s3cret-value","redirectUrl":"http://localhost/api/auth/oidc/callback","name":"Work"}`, p.URL)

	want(t, h, http.StatusForbidden, "GET", "/api/sso", "", manager)
	want(t, h, http.StatusForbidden, "PUT", "/api/sso/oidc", body, manager)
	want(t, h, http.StatusUnauthorized, "PUT", "/api/sso/oidc", body, "")
	want(t, h, http.StatusNotFound, "GET", "/api/auth/oidc/login", "", "")

	w := call(h, "PUT", "/api/sso/oidc", body, admin)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"active":true`) || strings.Contains(w.Body.String(), "s3cret") {
		t.Fatalf("saving: %d %s", w.Code, w.Body)
	}
	// It works at once, without a restart, and new people still wait.
	if w := call(h, "GET", "/api/auth/providers", "", ""); !strings.Contains(w.Body.String(), `"Work"`) {
		t.Errorf("providers = %s", w.Body)
	}
	if res := p.signIn(t, h, nil); res.Header.Get("Location") != "/?sso=pending" {
		t.Errorf("sign-in went to %q", res.Header.Get("Location"))
	}
	want(t, h, http.StatusOK, "PUT", "/api/sso/oidc", strings.Replace(strings.Replace(body, `"enabled":true`, `"enabled":false`, 1), `"clientSecret":"s3cret-value",`, "", 1), admin)
	want(t, h, http.StatusNotFound, "GET", "/api/auth/oidc/login", "", "")

	saved, changed := 0, 0
	for _, e := range entries(t, s, store.AuditFilter{}) {
		if strings.Contains(fmt.Sprint(e), "s3cret") {
			t.Errorf("the secret is in the audit log: %+v", e)
		}
		if e.Action == "settings.sso" && e.User == "admin" && e.Target == "OpenID Connect" && strings.Contains(e.Detail, p.URL) {
			saved++
			if strings.Contains(e.Detail, "client secret changed") {
				changed++
			}
		}
	}
	if saved != 2 || changed != 1 {
		t.Errorf("audit log has %d saves, %d with a new secret", saved, changed)
	}
}

func TestAdminSeesTheirOwnAccessIdentity(t *testing.T) {
	s := testServer(t)
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	const issuer = "https://team.cloudflareaccess.com"
	s.SetSSO(sso.Fixed(nil, sso.NewAccessWithKeys(issuer, "aud", &oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&key.PublicKey}})))
	h := s.Routes()
	admin := signedIn(t, s, "admin", store.RoleAdmin)
	get := func(token string) (v struct {
		You      *identityDTO
		Detected *sso.AccessSettings
	}) {
		r := httptest.NewRequest("GET", "/api/sso", nil)
		r.AddCookie(&http.Cookie{Name: auth.CookieName, Value: admin})
		r.Header.Set(sso.AccessHeader, token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil || w.Code != http.StatusOK {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
		return v
	}
	token := signRS256(t, key, map[string]any{"iss": issuer, "aud": []string{"aud"}, "sub": "u1", "email": "me@example.com", "exp": time.Now().Add(time.Hour).Unix()})
	v := get(token)
	if v.You == nil || v.You.Email != "me@example.com" || v.You.UserID != 0 || v.Detected == nil {
		t.Fatalf("got %+v", v)
	}
	want(t, h, http.StatusOK, "POST", fmt.Sprintf("/api/identities/%d/approve", v.You.ID), fmt.Sprintf(`{"userId":%d}`, idOf(t, s, "admin")), admin)
	if v := get(token); v.You == nil || v.You.Username != "admin" {
		t.Errorf("after linking: %+v", v.You)
	}
	// An unsigned token may suggest settings, but never says who someone is.
	if v := get(token[:len(token)-8] + "AAAAAAAA"); v.You != nil {
		t.Errorf("a forged token was believed: %+v", v.You)
	}
}

func TestWaitingForApproval(t *testing.T) {
	s, p, ctx := testServer(t), newProvider(t), context.Background()
	o, err := sso.NewOIDC(sso.OIDCConfig{Issuer: p.URL, ClientID: "client", RedirectURL: "http://localhost/api/auth/oidc/callback"}, "")
	if err != nil {
		t.Fatal(err)
	}
	s.SetSSO(sso.Fixed(o, nil))
	h := s.Routes()
	cookie := func(res *http.Response) *http.Cookie {
		for _, c := range res.Cookies() {
			if c.Name == waitingCookie {
				return c
			}
		}
		t.Fatal("no waiting cookie")
		return nil
	}
	ask := func(path, token string) (int, string) {
		r := httptest.NewRequest("GET", path, nil)
		r.AddCookie(&http.Cookie{Name: waitingCookie, Value: token})
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code, w.Body.String()
	}

	c := cookie(p.signIn(t, h, nil))
	if !c.HttpOnly {
		t.Error("scripts can read the cookie")
	}
	if _, body := ask("/api/auth/providers", c.Value); !strings.Contains(body, `"name":"admin@example.com","via":"oidc","approved":false`) {
		t.Errorf("while waiting: %s", body)
	}
	for _, token := range []string{"", "guess"} {
		if _, body := ask("/api/auth/providers", token); strings.Contains(body, "pending") {
			t.Errorf("token %q: %s", token, body)
		}
	}
	// Asking again doesn't bring back a request an admin dismissed.
	list, _ := s.store.ListIdentities(ctx)
	if err := s.store.DeleteIdentity(ctx, list[0].ID); err != nil {
		t.Fatal(err)
	}
	ask("/api/auth/providers", c.Value)
	if list, _ := s.store.ListIdentities(ctx); len(list) != 0 {
		t.Errorf("a dismissed request came back: %+v", list)
	}

	first := c.Value
	c = cookie(p.signIn(t, h, nil))
	if _, body := ask("/api/auth/providers", first); strings.Contains(body, "pending") {
		t.Error("the same person is waiting twice")
	}
	list, _ = s.store.ListIdentities(ctx)
	if _, err := s.store.ApproveIdentity(ctx, list[0].ID, store.RoleViewer); err != nil {
		t.Fatal(err)
	}
	if _, body := ask("/api/auth/providers", c.Value); !strings.Contains(body, `"approved":true`) {
		t.Errorf("once approved: %s", body)
	}
	if code, _ := ask("/api/auth/me", c.Value); code != http.StatusUnauthorized {
		t.Errorf("the waiting cookie signed someone in: %d", code)
	}
	if res := p.signIn(t, h, nil); session(res) == nil || cookie(res).MaxAge >= 0 {
		t.Error("signing in should give a session and remove the waiting cookie")
	}

	var q waitingRoom
	for i := range maxWaiting + 5 {
		if _, ok := q.add(sso.Identity{Subject: fmt.Sprint(i)}); ok != (i < maxWaiting) {
			t.Fatalf("person %d: %v", i, ok)
		}
	}
}
