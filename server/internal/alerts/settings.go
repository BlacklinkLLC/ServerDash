// Package alerts watches the server and emails about problems: full disks,
// unhealthy or crashed containers, and sustained high CPU or memory. Each
// problem gets one email when it starts and one when it's resolved.
package alerts

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"serverdash/internal/mail"
	"serverdash/internal/secrets"
	"serverdash/internal/store"
)

const (
	settingsKey  = "alerts_config"
	resendSecret = "alerts_resend_key"
	smtpSecret   = "alerts_smtp_password"

	maxRecipients = 20
)

// Settings is everything an admin can change, without the secrets.
type Settings struct {
	Enabled    bool     `json:"enabled"`
	Provider   string   `json:"provider"` // resend | smtp
	From       string   `json:"from"`
	Recipients []string `json:"recipients"`

	SMTPHost     string `json:"smtpHost"`
	SMTPPort     int    `json:"smtpPort"`
	SMTPSecurity string `json:"smtpSecurity"` // starttls | tls | none
	SMTPUsername string `json:"smtpUsername"`

	Disks            bool `json:"disks"`
	DiskPercent      int  `json:"diskPercent"`
	Containers       bool `json:"containers"`
	CPU              bool `json:"cpu"`
	CPUPercent       int  `json:"cpuPercent"`
	Memory           bool `json:"memory"`
	MemoryPercent    int  `json:"memoryPercent"`
	SustainedMinutes int  `json:"sustainedMinutes"`
	CooldownMinutes  int  `json:"cooldownMinutes"`
}

func Defaults() Settings {
	return Settings{
		Provider: mail.ProviderResend, Recipients: []string{},
		SMTPPort: 587, SMTPSecurity: mail.SecurityStartTLS,
		Disks: true, DiskPercent: 90, Containers: true,
		CPU: true, CPUPercent: 90, Memory: true, MemoryPercent: 90,
		SustainedMinutes: 10, CooldownMinutes: 60,
	}
}

// watches reports whether the rule behind an alert key is on.
func (s Settings) watches(key string) bool {
	switch {
	case strings.HasPrefix(key, "disk:"):
		return s.Disks
	case strings.HasPrefix(key, "container:"):
		return s.Containers
	case key == "cpu":
		return s.CPU
	case key == "memory":
		return s.Memory
	}
	return false
}

func (s *Settings) validate() error {
	s.From, s.SMTPHost, s.SMTPUsername = strings.TrimSpace(s.From), strings.TrimSpace(s.SMTPHost), strings.TrimSpace(s.SMTPUsername)
	if s.Provider != mail.ProviderResend && s.Provider != mail.ProviderSMTP {
		return errors.New("choose Resend or SMTP")
	}
	switch s.SMTPSecurity {
	case mail.SecurityStartTLS, mail.SecurityTLS, mail.SecurityNone:
	default:
		return errors.New("SMTP security must be starttls, tls or none")
	}
	if s.From != "" {
		if _, err := mail.ParseAddress(s.From); err != nil {
			return err
		}
	}
	seen := map[string]bool{}
	clean := []string{}
	for _, r := range s.Recipients {
		if strings.TrimSpace(r) == "" {
			continue
		}
		a, err := mail.ParseAddress(r)
		if err != nil {
			return err
		}
		if k := strings.ToLower(a.Address); !seen[k] {
			seen[k] = true
			clean = append(clean, strings.TrimSpace(r))
		}
	}
	s.Recipients = clean
	if len(clean) > maxRecipients {
		return fmt.Errorf("at most %d recipients", maxRecipients)
	}
	for _, f := range []struct {
		name      string
		v, lo, hi int
	}{
		{"SMTP port", s.SMTPPort, 1, 65535},
		{"disk threshold", s.DiskPercent, 1, 100},
		{"CPU threshold", s.CPUPercent, 1, 100},
		{"memory threshold", s.MemoryPercent, 1, 100},
		// The sampler keeps an hour in memory.
		{"sustained minutes", s.SustainedMinutes, 1, 55},
		{"cooldown minutes", s.CooldownMinutes, 0, 7 * 24 * 60},
	} {
		if f.v < f.lo || f.v > f.hi {
			return fmt.Errorf("%s must be from %d to %d", f.name, f.lo, f.hi)
		}
	}
	return nil
}

// Secrets carries new values on save: nil keeps what's stored, "" removes it.
type Secrets struct {
	ResendKey    *string `json:"resendKey"`
	SMTPPassword *string `json:"smtpPassword"`
}

type settingsStore struct {
	store *store.Store
	box   *secrets.Box
}

func (c settingsStore) load(ctx context.Context) (Settings, error) {
	s := Defaults()
	raw, ok, err := c.store.GetSetting(ctx, settingsKey)
	if err != nil || !ok {
		return s, err
	}
	return s, json.Unmarshal([]byte(raw), &s)
}

func (c settingsStore) hasSecret(ctx context.Context, name string) bool {
	v, ok, _ := c.store.GetSetting(ctx, name)
	return ok && v != ""
}

func (c settingsStore) secret(ctx context.Context, name string) (string, error) {
	v, ok, err := c.store.GetSetting(ctx, name)
	if err != nil || !ok || v == "" {
		return "", err
	}
	return c.box.Open(name, v)
}

func (c settingsStore) setSecret(ctx context.Context, name string, v *string) error {
	if v == nil {
		return nil
	}
	plain := strings.TrimSpace(*v)
	if plain == "" {
		return c.store.DeleteSetting(ctx, name)
	}
	sealed, err := c.box.Seal(name, plain)
	if err != nil {
		return err
	}
	return c.store.SetSetting(ctx, name, sealed)
}

func (c settingsStore) save(ctx context.Context, s Settings, sec Secrets) error {
	if err := s.validate(); err != nil {
		return err
	}
	old, err := c.load(ctx)
	if err != nil {
		old = Defaults()
	}
	// Otherwise changing the server would send the saved password to it,
	// which would reveal a password the page never shows.
	moved := s.SMTPHost != old.SMTPHost || s.SMTPPort != old.SMTPPort || s.SMTPUsername != old.SMTPUsername ||
		s.SMTPSecurity != old.SMTPSecurity && s.SMTPSecurity == mail.SecurityNone
	if moved && sec.SMTPPassword == nil && c.hasSecret(ctx, smtpSecret) {
		return errors.New("enter the SMTP password again: the server, port, username or encryption changed")
	}
	if s.Enabled {
		if err := c.ready(ctx, s, sec); err != nil {
			return err
		}
	}
	if err := c.setSecret(ctx, resendSecret, sec.ResendKey); err != nil {
		return err
	}
	if err := c.setSecret(ctx, smtpSecret, sec.SMTPPassword); err != nil {
		return err
	}
	raw, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return c.store.SetSetting(ctx, settingsKey, string(raw))
}

// ready reports what's missing before alerts can be turned on.
func (c settingsStore) ready(ctx context.Context, s Settings, sec Secrets) error {
	hasKey := c.hasSecret(ctx, resendSecret)
	if sec.ResendKey != nil {
		hasKey = strings.TrimSpace(*sec.ResendKey) != ""
	}
	switch {
	case s.From == "":
		return errors.New("add a from address before turning alerts on")
	case len(s.Recipients) == 0:
		return errors.New("add at least one recipient before turning alerts on")
	case s.Provider == mail.ProviderResend && !hasKey:
		return errors.New("add a Resend API key before turning alerts on")
	case s.Provider == mail.ProviderSMTP && s.SMTPHost == "":
		return errors.New("add an SMTP server before turning alerts on")
	}
	return nil
}

func (c settingsStore) sender(ctx context.Context, s Settings) (mail.Sender, error) {
	cfg := mail.Config{Provider: s.Provider}
	var err error
	if s.Provider == mail.ProviderResend {
		cfg.ResendKey, err = c.secret(ctx, resendSecret)
	} else {
		cfg.SMTP = mail.SMTP{Host: s.SMTPHost, Port: s.SMTPPort, Security: s.SMTPSecurity, Username: s.SMTPUsername}
		cfg.SMTP.Password, err = c.secret(ctx, smtpSecret)
	}
	if err != nil {
		return nil, err
	}
	return mail.New(cfg)
}
