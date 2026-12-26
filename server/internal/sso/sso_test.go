package sso

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

func sign(t *testing.T, alg jose.SignatureAlgorithm, key any, claims map[string]any) string {
	t.Helper()
	s, err := jose.NewSigner(jose.SigningKey{Algorithm: alg, Key: key}, nil)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := jwt.Signed(s).Claims(claims).Serialize()
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestAccessTokensAreVerified(t *testing.T) {
	good, _ := rsa.GenerateKey(rand.Reader, 2048)
	other, _ := rsa.GenerateKey(rand.Reader, 2048)
	const issuer, aud = "https://team.cloudflareaccess.com", "app-aud"
	a := NewAccessWithKeys(issuer, aud, &oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&good.PublicKey}})

	claims := func(change map[string]any) map[string]any {
		c := map[string]any{"iss": issuer, "aud": []string{aud}, "sub": "u1", "email": "a@example.com", "exp": time.Now().Add(time.Hour).Unix()}
		for k, v := range change {
			c[k] = v
		}
		return c
	}
	for name, tc := range map[string]struct {
		token string
		ok    bool
	}{
		"valid":          {sign(t, jose.RS256, good, claims(nil)), true},
		"wrong key":      {sign(t, jose.RS256, other, claims(nil)), false},
		"wrong issuer":   {sign(t, jose.RS256, good, claims(map[string]any{"iss": "https://evil.cloudflareaccess.com"})), false},
		"wrong audience": {sign(t, jose.RS256, good, claims(map[string]any{"aud": []string{"another-app"}})), false},
		"expired":        {sign(t, jose.RS256, good, claims(map[string]any{"exp": time.Now().Add(-time.Minute).Unix()})), false},
		"no expiry":      {sign(t, jose.RS256, good, claims(map[string]any{"exp": nil})), false},
		"service token":  {sign(t, jose.RS256, good, claims(map[string]any{"sub": ""})), false},
		"HMAC":           {sign(t, jose.HS256, []byte("0123456789abcdef0123456789abcdef"), claims(nil)), false},
		"unsigned":       {"eyJhbGciOiJub25lIn0.eyJzdWIiOiJ1MSJ9.", false},
		"garbage":        {"admin", false},
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set(AccessHeader, tc.token)
		id, ok, err := a.Identify(r)
		if ok != tc.ok || ok == (err != nil) {
			t.Errorf("%s: ok = %v, err = %v", name, ok, err)
		}
		if ok && (id.Subject != "u1" || id.Issuer != issuer || id.Email != "a@example.com") {
			t.Errorf("%s: identity = %+v", name, id)
		}
	}
	if _, ok, err := a.Identify(httptest.NewRequest("GET", "/", nil)); ok || err != nil {
		t.Errorf("without a token: %v, %v", ok, err)
	}
}

func TestConfiguration(t *testing.T) {
	if o, err := NewOIDC(OIDCConfig{}, "dash.example.com"); o != nil || err != nil {
		t.Errorf("OIDC should be off by default: %v, %v", o, err)
	}
	if a, err := NewAccess("", ""); a != nil || err != nil {
		t.Errorf("Access should be off by default: %v, %v", a, err)
	}
	if _, err := NewAccess("team.cloudflareaccess.com", ""); err == nil {
		t.Error("Access without an audience would accept tokens for any app")
	}
	for name, c := range map[string]OIDCConfig{
		"no client": {Issuer: "https://id.example.com"},
		"http":      {Issuer: "http://id.example.com", ClientID: "x"},
		"bad path":  {Issuer: "https://id.example.com", ClientID: "x", RedirectURL: "https://dash.example.com/callback"},
	} {
		if _, err := NewOIDC(c, "dash.example.com"); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	o, err := NewOIDC(OIDCConfig{Issuer: "https://id.example.com", ClientID: "x"}, "dash.example.com")
	if err != nil || o.RedirectURL() != "https://dash.example.com/api/auth/oidc/callback" {
		t.Errorf("redirect = %v, %v", o, err)
	}
}
