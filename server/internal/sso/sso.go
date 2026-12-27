// Package sso verifies sign-ins made elsewhere: with an OpenID Connect
// provider, or by Cloudflare Access in front of the dashboard. It only says
// who someone is; which account that maps to is the store's business.
package sso

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

// Identity is a verified external user. Issuer and Subject identify them;
// the rest is for people to read, because emails and names can change hands.
type Identity struct {
	Issuer        string
	Subject       string
	Email         string
	EmailVerified bool
	Name          string // a username or display name, if the provider sent one
	Picture       string // the address of a profile picture, likewise
}

// Label is what to call the identity when nobody has named it yet.
func (i Identity) Label() string {
	for _, v := range []string{i.Email, i.Name, i.Subject} {
		if v != "" {
			return v
		}
	}
	return ""
}

var httpClient = &http.Client{Timeout: 10 * time.Second}

type claims struct {
	Nonce             string `json:"nonce"`
	Email             string `json:"email"`
	EmailVerified     any    `json:"email_verified"` // some providers send "true"
	PreferredUsername string `json:"preferred_username"`
	Name              string `json:"name"`
	Picture           string `json:"picture"`
	// Cloudflare Access puts the extra claims an admin asked for in here.
	Custom struct {
		Picture string `json:"picture"`
	} `json:"custom"`
}

func (c claims) identity(issuer, subject string) Identity {
	id := Identity{Issuer: issuer, Subject: subject, Email: clip(c.Email), Name: clip(c.PreferredUsername)}
	if id.Name == "" {
		id.Name = clip(c.Name)
	}
	for _, p := range []string{c.Picture, c.Custom.Picture} {
		// Some providers put the whole image in here instead.
		if id.Picture == "" && strings.HasPrefix(p, "http") && len(p) <= 2048 {
			id.Picture = p
		}
	}
	id.EmailVerified = c.EmailVerified == true || c.EmailVerified == "true"
	return id
}

// fill adds what c doesn't have yet.
func (c *claims) fill(more claims) {
	if c.Email == "" {
		c.Email, c.EmailVerified = more.Email, more.EmailVerified
	}
	if c.PreferredUsername == "" && c.Name == "" {
		c.PreferredUsername, c.Name = more.PreferredUsername, more.Name
	}
	if c.Picture == "" {
		c.Picture = more.Picture
	}
}

func clip(s string) string {
	r := []rune(strings.TrimSpace(s))
	return string(r[:min(len(r), 200)])
}

// --- OpenID Connect ---

type OIDCConfig struct {
	Issuer       string
	ClientID     string
	ClientSecret string
	RedirectURL  string
	Name         string // shown on the sign-in button
}

type OIDC struct {
	cfg OIDCConfig

	mu       sync.Mutex
	provider *oidc.Provider
}

// CallbackPath is where the provider sends people back to.
const CallbackPath = "/api/auth/oidc/callback"

// NewOIDC returns nil without an error when OIDC isn't configured. It
// doesn't contact the provider: one that's down must not stop the dashboard
// from starting, since local sign-in still works.
func NewOIDC(cfg OIDCConfig, publicHost string) (*OIDC, error) {
	if cfg.Issuer == "" && cfg.ClientID == "" {
		return nil, nil
	}
	if cfg.Issuer == "" || cfg.ClientID == "" {
		return nil, errOIDCFields
	}
	if err := secureURL(cfg.Issuer); err != nil {
		return nil, fmt.Errorf("the issuer URL %w", err)
	}
	if cfg.RedirectURL == "" {
		if publicHost == "" || publicHost == "localhost" {
			return nil, errors.New("add a redirect URL, or set SERVERDASH_PUBLIC_HOST in .env, so the provider knows where to send people back")
		}
		cfg.RedirectURL = "https://" + publicHost + CallbackPath
	}
	if err := secureURL(cfg.RedirectURL); err != nil {
		return nil, fmt.Errorf("the redirect URL %w", err)
	}
	if u, _ := url.Parse(cfg.RedirectURL); u.Path != CallbackPath {
		return nil, fmt.Errorf("the redirect URL must end in %s", CallbackPath)
	}
	if cfg.Name == "" {
		cfg.Name = "SSO"
	}
	return &OIDC{cfg: cfg}, nil
}

// secureURL requires HTTPS, except on this machine for trying things out.
func secureURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return errors.New("must be a full URL, such as https://id.example.com")
	}
	ip := net.ParseIP(u.Hostname())
	local := u.Hostname() == "localhost" || ip != nil && ip.IsLoopback()
	if u.Scheme != "https" && !(u.Scheme == "http" && local) {
		return errors.New("must use https://")
	}
	return nil
}

func (o *OIDC) Name() string        { return o.cfg.Name }
func (o *OIDC) RedirectURL() string { return o.cfg.RedirectURL }

// discover fetches the provider's endpoints on first use, and again next
// time if that failed.
func (o *OIDC) discover() (*oidc.Provider, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.provider == nil {
		p, err := oidc.NewProvider(oidc.ClientContext(context.Background(), httpClient), o.cfg.Issuer)
		if err != nil {
			return nil, err
		}
		o.provider = p
	}
	return o.provider, nil
}

func (o *OIDC) oauth(p *oidc.Provider) *oauth2.Config {
	return &oauth2.Config{
		ClientID: o.cfg.ClientID, ClientSecret: o.cfg.ClientSecret, RedirectURL: o.cfg.RedirectURL,
		Endpoint: p.Endpoint(), Scopes: []string{oidc.ScopeOpenID, "profile", "email"},
	}
}

// Flow is one sign-in attempt. It stays in the browser that started it, so
// a callback URL made by someone else can't complete there.
type Flow struct{ State, Nonce, Verifier string }

func (f Flow) Encode() string { return f.State + "." + f.Nonce + "." + f.Verifier }

func DecodeFlow(s string) (Flow, bool) {
	p := strings.Split(s, ".")
	if len(p) != 3 || p[0] == "" || p[1] == "" || p[2] == "" {
		return Flow{}, false
	}
	return Flow{p[0], p[1], p[2]}, true
}

// Begin returns the provider URL to send the browser to.
func (o *OIDC) Begin() (string, Flow, error) {
	p, err := o.discover()
	if err != nil {
		return "", Flow{}, err
	}
	// GenerateVerifier is 32 random bytes, which suits all three.
	f := Flow{State: oauth2.GenerateVerifier(), Nonce: oauth2.GenerateVerifier(), Verifier: oauth2.GenerateVerifier()}
	return o.oauth(p).AuthCodeURL(f.State, oidc.Nonce(f.Nonce), oauth2.S256ChallengeOption(f.Verifier)), f, nil
}

var ErrState = errors.New("the sign-in was started in another browser, or its state doesn't match")

// Finish trades the code for a verified identity.
func (o *OIDC) Finish(ctx context.Context, f Flow, state, code string) (Identity, error) {
	if subtle.ConstantTimeCompare([]byte(f.State), []byte(state)) != 1 {
		return Identity{}, ErrState
	}
	p, err := o.discover()
	if err != nil {
		return Identity{}, err
	}
	ctx = oidc.ClientContext(ctx, httpClient)
	conf := o.oauth(p)
	tok, err := conf.Exchange(ctx, code, oauth2.VerifierOption(f.Verifier))
	if err != nil {
		// The full error can quote the response, which might hold a token.
		var re *oauth2.RetrieveError
		if errors.As(err, &re) {
			return Identity{}, fmt.Errorf("the provider refused the sign-in: %s %s", re.Response.Status, re.ErrorCode)
		}
		return Identity{}, err
	}
	raw, _ := tok.Extra("id_token").(string)
	if raw == "" {
		return Identity{}, errors.New("the provider didn't return an ID token")
	}
	idt, err := p.VerifierContext(oidc.ClientContext(context.Background(), httpClient), &oidc.Config{ClientID: o.cfg.ClientID}).Verify(ctx, raw)
	if err != nil {
		return Identity{}, err
	}
	var c claims
	if err := idt.Claims(&c); err != nil {
		return Identity{}, err
	}
	if subtle.ConstantTimeCompare([]byte(c.Nonce), []byte(f.Nonce)) != 1 {
		return Identity{}, errors.New("the ID token belongs to another sign-in (nonce mismatch)")
	}
	if idt.Subject == "" {
		return Identity{}, errors.New("the ID token has no subject")
	}
	if (c.Email == "" || c.Picture == "") && p.UserInfoEndpoint() != "" {
		// Many providers keep these out of the ID token. They're only for
		// display, so a failure here doesn't matter.
		var more claims
		if info, err := p.UserInfo(ctx, conf.TokenSource(ctx, tok)); err == nil && info.Subject == idt.Subject && info.Claims(&more) == nil {
			c.fill(more)
		}
	}
	return c.identity(idt.Issuer, idt.Subject), nil
}

// --- Cloudflare Access ---

// AccessHeader carries the token Cloudflare Access adds to each request.
// Anyone who can reach the dashboard directly can send this header too, so
// it means nothing until its signature has been checked.
const AccessHeader = "Cf-Access-Jwt-Assertion"

// AccessLogoutPath is served by Cloudflare on every protected hostname.
const AccessLogoutPath = "/cdn-cgi/access/logout"

const certsPath = "/cdn-cgi/access/certs"

var (
	errOIDCFields   = errors.New("add both the issuer URL and the client ID")
	errAccessFields = errors.New("add both the team domain and the Audience (AUD) tag")
	errTeamDomain   = errors.New("the team domain must look like your-team.cloudflareaccess.com")
)

func cleanTeamDomain(s string) string {
	return strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(s), "https://"), "/")
}

type Access struct{ verifier *oidc.IDTokenVerifier }

// NewAccess returns nil without an error when Access mode is off.
func NewAccess(teamDomain, audience string) (*Access, error) {
	teamDomain = cleanTeamDomain(teamDomain)
	audience = strings.TrimSpace(audience)
	if teamDomain == "" && audience == "" {
		return nil, nil
	}
	if teamDomain == "" || audience == "" {
		return nil, errAccessFields
	}
	if strings.ContainsAny(teamDomain, "/:@?# ") || !strings.Contains(teamDomain, ".") {
		return nil, errTeamDomain
	}
	issuer := "https://" + teamDomain
	keys := oidc.NewRemoteKeySet(oidc.ClientContext(context.Background(), httpClient), issuer+certsPath)
	return NewAccessWithKeys(issuer, audience, keys), nil
}

// NewAccessWithKeys is NewAccess with the signing keys supplied by the caller.
func NewAccessWithKeys(issuer, audience string, keys oidc.KeySet) *Access {
	// The verifier checks signature, issuer, audience and expiry.
	return &Access{oidc.NewVerifier(issuer, keys, &oidc.Config{ClientID: audience, SupportedSigningAlgs: []string{oidc.RS256}})}
}

// Identify returns the verified identity behind a request. ok is false when
// the request didn't come through Access.
func (a *Access) Identify(r *http.Request) (id Identity, ok bool, err error) {
	raw := r.Header.Get(AccessHeader)
	if raw == "" {
		return Identity{}, false, nil
	}
	tok, err := a.verifier.Verify(r.Context(), raw)
	if err != nil {
		return Identity{}, false, err
	}
	if tok.Subject == "" {
		// Service tokens identify a program, not a person.
		return Identity{}, false, errors.New("the Access token has no user")
	}
	var c claims
	if err := tok.Claims(&c); err != nil {
		return Identity{}, false, err
	}
	// Access only issues tokens for emails it has checked itself.
	c.EmailVerified = true
	return c.identity(tok.Issuer, tok.Subject), true, nil
}
