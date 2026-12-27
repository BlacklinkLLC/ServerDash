package sso

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"serverdash/internal/secrets"
	"serverdash/internal/store"
)

const (
	oidcKey    = "sso_oidc"
	accessKey  = "sso_access"
	secretName = "sso_oidc_secret"
)

var (
	// ErrInEnv refuses edits to a provider that .env sets up. Those settings
	// win, so whoever runs the server always has the last word.
	ErrInEnv = errors.New("this is set in .env; change it there, or remove those lines and restart ServerDash to manage it here")
	// ErrLockout refuses a change that could leave nobody able to sign in.
	ErrLockout = errors.New("no admin has a password, so this could lock everyone out; set one under Admin → Users first")
)

type OIDCSettings struct {
	Enabled  bool   `json:"enabled"`
	Issuer   string `json:"issuer"`
	ClientID string `json:"clientId"`
	// RedirectURL is empty when it follows the public host.
	RedirectURL string `json:"redirectUrl"`
	Name        string `json:"name"`
}

type AccessSettings struct {
	Enabled    bool   `json:"enabled"`
	TeamDomain string `json:"teamDomain"`
	Audience   string `json:"audience"`
}

// storedOIDC keeps the encrypted secret with the settings it belongs to, so
// they're always replaced together.
type storedOIDC struct {
	OIDCSettings
	Secret string `json:"secret,omitempty"`
}

// View is what the settings page shows. It never includes the secret.
type View struct {
	OIDC struct {
		OIDCSettings
		HasSecret bool `json:"hasSecret"`
		status
	} `json:"oidc"`
	Access struct {
		AccessSettings
		status
	} `json:"access"`
	// DefaultRedirectURL is empty when the public host isn't known.
	DefaultRedirectURL string `json:"defaultRedirectUrl"`
}

type status struct {
	FromEnv bool   `json:"fromEnv"`
	Active  bool   `json:"active"`
	Error   string `json:"error,omitempty"` // why it's not active
}

// Manager holds the providers in use, and lets an admin change them while
// ServerDash runs.
type Manager struct {
	store      *store.Store
	box        *secrets.Box // nil when the key file can't be used
	publicHost string

	save sync.Mutex // one change at a time

	mu     sync.RWMutex
	oidc   *OIDC
	access *Access
	view   View
}

// NewManager loads the settings. A mistake in them turns that provider off
// rather than stopping the dashboard: passwords still work.
func NewManager(ctx context.Context, st *store.Store, box *secrets.Box, env OIDCConfig, envAccess AccessSettings, publicHost string) *Manager {
	m := &Manager{store: st, box: box, publicHost: publicHost}
	if publicHost != "" && publicHost != "localhost" {
		m.view.DefaultRedirectURL = "https://" + publicHost + CallbackPath
	}

	if env.Issuer != "" || env.ClientID != "" {
		o, err := NewOIDC(env, publicHost)
		m.setOIDC(OIDCSettings{true, env.Issuer, env.ClientID, env.RedirectURL, env.Name}, env.ClientSecret != "", true, o, err)
	} else if s, secret, err := m.loadOIDC(ctx); err != nil || !s.Enabled {
		m.setOIDC(s.OIDCSettings, s.Secret != "", false, nil, err)
	} else {
		o, err := NewOIDC(s.config(secret), publicHost)
		m.setOIDC(s.OIDCSettings, s.Secret != "", false, o, err)
	}

	if envAccess.TeamDomain != "" || envAccess.Audience != "" {
		envAccess.Enabled = true
		a, err := NewAccess(envAccess.TeamDomain, envAccess.Audience)
		m.setAccess(envAccess, true, a, err)
	} else if s, err := m.loadAccess(ctx); err != nil || !s.Enabled {
		m.setAccess(s, false, nil, err)
	} else {
		a, err := NewAccess(s.TeamDomain, s.Audience)
		m.setAccess(s, false, a, err)
	}
	return m
}

// Fixed is a manager for providers that are already built.
func Fixed(o *OIDC, a *Access) *Manager { return &Manager{oidc: o, access: a} }

// OIDC and Access return nil when that provider is off.
func (m *Manager) OIDC() *OIDC {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.oidc
}

func (m *Manager) Access() *Access {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.access
}

func (m *Manager) View() View {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.view
}

// LogStatus says at startup which providers are on, and why one isn't.
func (m *Manager) LogStatus() {
	v := m.View()
	for _, p := range []struct {
		name, where string
		status
	}{
		{"OIDC", v.OIDC.Issuer, v.OIDC.status},
		{"Cloudflare Access", v.Access.TeamDomain, v.Access.status},
	} {
		if p.Error != "" {
			log.Printf("serverdash: %s sign-in is off: %s", p.name, p.Error)
		} else if p.Active {
			log.Printf("serverdash: %s sign-in is on (%s)", p.name, p.where)
		}
	}
}

func newStatus(fromEnv, active bool, err error) status {
	s := status{FromEnv: fromEnv, Active: active && err == nil}
	if err != nil {
		s.Error = err.Error()
	}
	return s
}

func (m *Manager) setOIDC(s OIDCSettings, hasSecret, fromEnv bool, o *OIDC, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.oidc = o
	m.view.OIDC.OIDCSettings, m.view.OIDC.HasSecret, m.view.OIDC.status = s, hasSecret, newStatus(fromEnv, o != nil, err)
}

func (m *Manager) setAccess(s AccessSettings, fromEnv bool, a *Access, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.access = a
	m.view.Access.AccessSettings, m.view.Access.status = s, newStatus(fromEnv, a != nil, err)
}

func (s OIDCSettings) config(secret string) OIDCConfig {
	return OIDCConfig{Issuer: s.Issuer, ClientID: s.ClientID, ClientSecret: secret, RedirectURL: s.RedirectURL, Name: s.Name}
}

func (m *Manager) load(ctx context.Context, key string, v any) error {
	raw, ok, err := m.store.GetSetting(ctx, key)
	if err != nil || !ok {
		return err
	}
	return json.Unmarshal([]byte(raw), v)
}

func (m *Manager) put(ctx context.Context, key string, v any) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return m.store.SetSetting(ctx, key, string(raw))
}

func (m *Manager) loadOIDC(ctx context.Context) (s storedOIDC, secret string, err error) {
	if err = m.load(ctx, oidcKey, &s); err != nil || s.Secret == "" {
		return s, "", err
	}
	if m.box == nil {
		return s, "", errNoBox
	}
	secret, err = m.box.Open(secretName, s.Secret)
	return s, secret, err
}

var errNoBox = errors.New("the key that protects saved secrets can't be used; see the ServerDash log")

func (m *Manager) loadAccess(ctx context.Context) (s AccessSettings, err error) {
	return s, m.load(ctx, accessKey, &s)
}

// SaveOIDC checks and applies new settings. A nil secret keeps the saved
// one, and "" removes it.
func (m *Manager) SaveOIDC(ctx context.Context, s OIDCSettings, secret *string) error {
	m.save.Lock()
	defer m.save.Unlock()
	if m.View().OIDC.FromEnv {
		return ErrInEnv
	}
	s.Issuer, s.ClientID, s.RedirectURL, s.Name = clip(s.Issuer), clip(s.ClientID), clip(s.RedirectURL), clip(s.Name)
	// People often copy the address of the settings document instead.
	s.Issuer = strings.TrimSuffix(s.Issuer, "/.well-known/openid-configuration")
	if s.RedirectURL == m.View().DefaultRedirectURL {
		s.RedirectURL = ""
	}
	old, plain, err := m.loadOIDC(ctx)
	next := storedOIDC{OIDCSettings: s, Secret: old.Secret}
	moved := s.Issuer != old.Issuer || s.ClientID != old.ClientID
	if secret != nil {
		plain, next.Secret = strings.TrimSpace(*secret), ""
		if plain != "" {
			if m.box == nil {
				return errNoBox
			}
			if next.Secret, err = m.box.Seal(secretName, plain); err != nil {
				return err
			}
		}
	} else if old.Secret != "" && moved {
		// Otherwise a new issuer would be sent the old one's secret, which
		// would reveal a secret the page never shows.
		return errors.New("enter the client secret again: the issuer or client ID changed")
	} else if err != nil && s.Enabled {
		return err
	}

	var o *OIDC
	if s.Enabled {
		if s.Issuer == "" || s.ClientID == "" {
			return errOIDCFields
		}
		if o, err = NewOIDC(s.config(plain), m.publicHost); err != nil {
			return err
		}
		if _, err := o.discover(); err != nil {
			return discoveryError(err)
		}
	}
	if m.OIDC() != nil && (o == nil || moved) {
		if err := m.checkLockout(ctx); err != nil {
			return err
		}
	}
	if err := m.put(ctx, oidcKey, next); err != nil {
		return err
	}
	m.setOIDC(s, next.Secret != "", false, o, nil)
	return nil
}

// SaveAccess checks and applies new settings. If r itself came through
// Access, its token has to pass them.
func (m *Manager) SaveAccess(ctx context.Context, s AccessSettings, r *http.Request) error {
	m.save.Lock()
	defer m.save.Unlock()
	if m.View().Access.FromEnv {
		return ErrInEnv
	}
	s.TeamDomain, s.Audience = cleanTeamDomain(s.TeamDomain), clip(s.Audience)
	var a *Access
	if s.Enabled {
		if s.TeamDomain == "" || s.Audience == "" {
			return errAccessFields
		}
		var err error
		if a, err = NewAccess(s.TeamDomain, s.Audience); err != nil {
			return err
		}
		if err := checkTeam(ctx, s.TeamDomain); err != nil {
			return err
		}
		if _, _, err := a.Identify(r); err != nil {
			return errors.New("you're connected through Cloudflare Access, but its token doesn't match these settings; check the team domain and Audience tag")
		}
	}
	if m.Access() != nil && (a == nil || s.TeamDomain != m.View().Access.TeamDomain) {
		if err := m.checkLockout(ctx); err != nil {
			return err
		}
	}
	if err := m.put(ctx, accessKey, s); err != nil {
		return err
	}
	m.setAccess(s, false, a, nil)
	return nil
}

func (m *Manager) checkLockout(ctx context.Context) error {
	ok, err := m.store.AdminHasPassword(ctx)
	if err == nil && !ok {
		err = ErrLockout
	}
	return err
}

// discoveryError explains a failure without quoting the response, which
// could come from anything the server can reach.
func discoveryError(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return fmt.Errorf("can't reach the provider: %w", ue.Err)
	}
	if strings.Contains(err.Error(), "did not match the issuer") {
		return errors.New("the provider calls itself something slightly different; copy its issuer URL exactly, including any / at the end")
	}
	return errors.New("no OpenID Connect provider answered at that issuer URL")
}

// checkTeam makes sure the team domain has signing keys, to catch typos.
func checkTeam(ctx context.Context, domain string) error {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://"+domain+certsPath, nil)
	if err != nil {
		return errTeamDomain
	}
	res, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("can't reach %s: %w", domain, errors.Unwrap(err))
	}
	defer res.Body.Close()
	var body struct {
		Keys []json.RawMessage `json:"keys"`
	}
	if res.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&body) != nil || len(body.Keys) == 0 {
		return fmt.Errorf("%s isn't a Cloudflare Access team domain", domain)
	}
	return nil
}

// Detect reads the Access settings a request arrived with, to suggest them.
// Nothing here has been verified, so it must never be used to sign in.
func Detect(r *http.Request) (AccessSettings, bool) {
	parts := strings.Split(r.Header.Get(AccessHeader), ".")
	if len(parts) != 3 {
		return AccessSettings{}, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return AccessSettings{}, false
	}
	var c struct {
		Issuer   string          `json:"iss"`
		Audience json.RawMessage `json:"aud"`
	}
	if json.Unmarshal(raw, &c) != nil {
		return AccessSettings{}, false
	}
	// "aud" is a list from Access, though the standard also allows a string.
	var list []string
	if json.Unmarshal(c.Audience, &list) != nil {
		var one string
		if json.Unmarshal(c.Audience, &one) != nil {
			return AccessSettings{}, false
		}
		list = []string{one}
	}
	domain := cleanTeamDomain(c.Issuer)
	if len(list) == 0 || list[0] == "" || !strings.HasSuffix(domain, ".cloudflareaccess.com") {
		return AccessSettings{}, false
	}
	return AccessSettings{TeamDomain: domain, Audience: clip(list[0])}, true
}
