package sso

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"

	"serverdash/internal/secrets"
	"serverdash/internal/store"
)

const team = "team.cloudflareaccess.com"

// web answers requests to made-up hosts, so nothing leaves this machine.
type web map[string]any

func (f web) RoundTrip(r *http.Request) (*http.Response, error) {
	v, ok := f[r.URL.String()]
	if !ok {
		return nil, errors.New("no such host")
	}
	raw, _ := json.Marshal(v)
	return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(string(raw))), Request: r}, nil
}

type fixture struct {
	*store.Store
	box *secrets.Box
	key *rsa.PrivateKey
}

func setup(t *testing.T) fixture {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	box, err := secrets.Open(filepath.Join(dir, "secret.key"))
	if err != nil {
		t.Fatal(err)
	}
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	provider := func(issuer string) map[string]any {
		return map[string]any{"issuer": issuer, "authorization_endpoint": issuer + "/auth", "token_endpoint": issuer + "/token", "jwks_uri": issuer + "/keys"}
	}
	old := httpClient.Transport
	httpClient.Transport = web{
		"https://id.example.com/.well-known/openid-configuration":    provider("https://id.example.com"),
		"https://other.example.com/.well-known/openid-configuration": provider("https://other.example.com"),
		"https://slash.example.com/.well-known/openid-configuration": provider("https://slash.example.com/"),
		"https://nothing.example.com" + certsPath:                    map[string]any{},
		"https://" + team + certsPath:                                jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey, KeyID: "k", Algorithm: "RS256", Use: "sig"}}},
	}
	t.Cleanup(func() { httpClient.Transport = old })
	return fixture{st, box, key}
}

func (f fixture) manager() *Manager {
	return NewManager(context.Background(), f.Store, f.box, OIDCConfig{}, AccessSettings{}, "dash.example.com")
}

func text(s string) *string { return &s }

func TestOIDCSettings(t *testing.T) {
	f, ctx := setup(t), context.Background()
	m := f.manager()
	if v := m.View(); m.OIDC() != nil || m.Access() != nil || v.OIDC.Active || v.Access.Active {
		t.Fatalf("on by default: %+v", v)
	}
	good := OIDCSettings{Enabled: true, Issuer: "https://id.example.com/.well-known/openid-configuration", ClientID: "dash", RedirectURL: "https://dash.example.com" + CallbackPath}
	for name, s := range map[string]OIDCSettings{
		"no client":       {Enabled: true, Issuer: "https://id.example.com"},
		"not https":       {Enabled: true, Issuer: "http://id.example.com", ClientID: "dash"},
		"unreachable":     {Enabled: true, Issuer: "https://typo.example.com", ClientID: "dash"},
		"other issuer":    {Enabled: true, Issuer: "https://slash.example.com", ClientID: "dash"},
		"other's address": {Enabled: true, Issuer: "https://id.example.com", ClientID: "dash", RedirectURL: "https://dash.example.com/elsewhere"},
	} {
		if err := m.SaveOIDC(ctx, s, nil); err == nil || m.OIDC() != nil {
			t.Errorf("%s: accepted (%v)", name, err)
		}
	}
	if err := m.SaveOIDC(ctx, good, text("s3cret-value")); err != nil {
		t.Fatal(err)
	}
	v := m.View()
	if !v.OIDC.Active || !v.OIDC.HasSecret || v.OIDC.Issuer != "https://id.example.com" || v.OIDC.RedirectURL != "" {
		t.Errorf("view = %+v", v.OIDC)
	}
	shown, _ := json.Marshal(v)
	stored, _, _ := f.GetSetting(ctx, oidcKey)
	if strings.Contains(string(shown), "s3cret") || strings.Contains(stored, "s3cret") {
		t.Error("the secret is readable")
	}

	// A restart keeps everything.
	m = f.manager()
	if o := m.OIDC(); o == nil || o.cfg.ClientSecret != "s3cret-value" || o.RedirectURL() != "https://dash.example.com"+CallbackPath {
		t.Fatalf("after a restart: %+v", m.View().OIDC)
	}
	if _, err := f.CreateUser(ctx, "admin", "password1", store.RoleAdmin); err != nil {
		t.Fatal(err)
	}
	moved := good
	moved.Issuer = "https://other.example.com"
	if err := m.SaveOIDC(ctx, moved, nil); err == nil {
		t.Error("a new issuer was given the old one's secret")
	}
	moved.Enabled = false
	if err := m.SaveOIDC(ctx, moved, nil); err == nil {
		t.Error("a new issuer kept the old one's secret while off")
	}
	good.Name = "Work account"
	if err := m.SaveOIDC(ctx, good, nil); err != nil || m.OIDC().cfg.ClientSecret != "s3cret-value" || m.OIDC().Name() != "Work account" {
		t.Errorf("renaming: %v", err)
	}
	good.Enabled = false
	if err := m.SaveOIDC(ctx, good, nil); err != nil || m.OIDC() != nil || !m.View().OIDC.HasSecret {
		t.Errorf("turning it off: %v", err)
	}
	if err := m.SaveOIDC(ctx, good, text("")); err != nil || m.View().OIDC.HasSecret {
		t.Errorf("removing the secret: %v", err)
	}
}

func TestLostKeyTurnsOIDCOff(t *testing.T) {
	f, ctx := setup(t), context.Background()
	s := OIDCSettings{Enabled: true, Issuer: "https://id.example.com", ClientID: "dash"}
	if err := f.manager().SaveOIDC(ctx, s, text("x")); err != nil {
		t.Fatal(err)
	}
	f.box, _ = secrets.Open(filepath.Join(t.TempDir(), "secret.key"))
	m := f.manager()
	if m.OIDC() != nil || m.View().OIDC.Error == "" {
		t.Errorf("view = %+v", m.View().OIDC)
	}
	if err := m.SaveOIDC(ctx, s, text("y")); err != nil || m.OIDC() == nil {
		t.Errorf("entering the secret again: %v", err)
	}
	f.box = nil
	if m := f.manager(); m.OIDC() != nil || m.SaveOIDC(ctx, s, text("z")) == nil {
		t.Error("without a key, a secret was stored or used")
	}
}

func TestEnvWins(t *testing.T) {
	f, ctx := setup(t), context.Background()
	if err := f.manager().SaveOIDC(ctx, OIDCSettings{Enabled: true, Issuer: "https://other.example.com", ClientID: "saved"}, nil); err != nil {
		t.Fatal(err)
	}
	m := NewManager(ctx, f.Store, f.box, OIDCConfig{Issuer: "https://id.example.com", ClientID: "env", ClientSecret: "s3cret"},
		AccessSettings{TeamDomain: team, Audience: "aud"}, "dash.example.com")
	v := m.View()
	if m.OIDC().cfg.ClientID != "env" || !v.OIDC.FromEnv || !v.OIDC.HasSecret || m.Access() == nil || !v.Access.FromEnv {
		t.Errorf("view = %+v", v)
	}
	if err := m.SaveOIDC(ctx, OIDCSettings{}, nil); !errors.Is(err, ErrInEnv) {
		t.Errorf("OIDC: %v", err)
	}
	if err := m.SaveAccess(ctx, AccessSettings{}, httptest.NewRequest("GET", "/", nil)); !errors.Is(err, ErrInEnv) {
		t.Errorf("Access: %v", err)
	}
	// A mistake in .env is shown, and doesn't fall back to the saved one.
	m = NewManager(ctx, f.Store, f.box, OIDCConfig{Issuer: "https://id.example.com"}, AccessSettings{}, "dash.example.com")
	if v := m.View(); m.OIDC() != nil || v.OIDC.Active || v.OIDC.Error == "" {
		t.Errorf("view = %+v", v.OIDC)
	}
}

func TestAccessSettings(t *testing.T) {
	f, ctx := setup(t), context.Background()
	m := f.manager()
	r := httptest.NewRequest("GET", "/", nil)
	if _, ok := Detect(r); ok {
		t.Error("detected Access without its header")
	}
	good := AccessSettings{Enabled: true, TeamDomain: "https://" + team + "/", Audience: "aud"}
	for name, s := range map[string]AccessSettings{
		"no audience": {Enabled: true, TeamDomain: team},
		"unreachable": {Enabled: true, TeamDomain: "typo.cloudflareaccess.com", Audience: "aud"},
		"not a team":  {Enabled: true, TeamDomain: "nothing.example.com", Audience: "aud"},
	} {
		if err := m.SaveAccess(ctx, s, r); err == nil || m.Access() != nil {
			t.Errorf("%s: accepted (%v)", name, err)
		}
	}
	if err := m.SaveAccess(ctx, good, r); err != nil || f.manager().Access() == nil {
		t.Fatalf("saving: %v", err)
	}

	r.Header.Set(AccessHeader, sign(t, jose.RS256, jose.JSONWebKey{Key: f.key, KeyID: "k"}, map[string]any{
		"iss": "https://" + team, "aud": []string{"aud"}, "sub": "u1", "exp": time.Now().Add(time.Hour).Unix()}))
	if d, ok := Detect(r); !ok || d.TeamDomain != team || d.Audience != "aud" {
		t.Errorf("detected %+v, %v", d, ok)
	}
	if err := m.SaveAccess(ctx, good, r); err != nil {
		t.Errorf("own connection refused: %v", err)
	}
	wrong := good
	wrong.Audience = "another-app"
	if err := m.SaveAccess(ctx, wrong, r); err == nil || m.View().Access.Audience != "aud" {
		t.Errorf("accepted settings the admin's own token fails: %v", err)
	}
	r.Header.Set(AccessHeader, sign(t, jose.RS256, f.key, map[string]any{"iss": "https://evil.example.com", "aud": "x"}))
	if d, ok := Detect(r); ok {
		t.Errorf("suggested %+v", d)
	}
}

func TestSSOCannotLockEveryoneOut(t *testing.T) {
	f, ctx := setup(t), context.Background()
	m := f.manager()
	r := httptest.NewRequest("GET", "/", nil)
	on := AccessSettings{Enabled: true, TeamDomain: team, Audience: "aud"}
	if err := m.SaveAccess(ctx, on, r); err != nil {
		t.Fatal(err)
	}
	// The only admin signs in through Access and has no password.
	_ = f.SeenIdentity(ctx, store.Identity{Issuer: "https://" + team, Subject: "u1"})
	list, _ := f.ListIdentities(ctx)
	u, err := f.ApproveIdentity(ctx, list[0].ID, store.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.SaveAccess(ctx, AccessSettings{}, r); !errors.Is(err, ErrLockout) || m.Access() == nil {
		t.Errorf("turned off: %v", err)
	}
	if err := f.SetUserPassword(ctx, u.ID, "password1"); err != nil {
		t.Fatal(err)
	}
	if err := m.SaveAccess(ctx, AccessSettings{}, r); err != nil || m.Access() != nil {
		t.Errorf("with a password set: %v", err)
	}
}
