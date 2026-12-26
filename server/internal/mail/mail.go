// Package mail sends plain-text email through interchangeable providers. To
// add one, implement Sender and return it from New.
package mail

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
)

type Message struct {
	// ID identifies this email across retries, so a provider that supports
	// it can drop duplicates. Use the same ID only for the same content.
	ID      string
	From    string
	To      []string
	Subject string
	Text    string
}

type Sender interface {
	Send(ctx context.Context, m Message) error
}

const (
	ProviderResend = "resend"
	ProviderSMTP   = "smtp"
)

// Config selects and configures a provider. Its secrets must never be
// logged or returned by the API.
type Config struct {
	Provider  string
	ResendKey string
	SMTP      SMTP
}

func New(c Config) (Sender, error) {
	switch c.Provider {
	case ProviderResend:
		if c.ResendKey == "" {
			return nil, errors.New("add a Resend API key first")
		}
		return &Resend{Key: c.ResendKey}, nil
	case ProviderSMTP:
		if c.SMTP.Host == "" {
			return nil, errors.New("add an SMTP server first")
		}
		s := c.SMTP
		return &s, nil
	}
	return nil, fmt.Errorf("unknown email provider %q", c.Provider)
}

// Error is a failed send. RetryAfter is set when the provider said how long
// to wait.
type Error struct {
	Err        error
	RetryAfter time.Duration
}

func (e *Error) Error() string { return e.Err.Error() }
func (e *Error) Unwrap() error { return e.Err }

// ParseAddress accepts "a@example.com" or "Name <a@example.com>".
func ParseAddress(s string) (*mail.Address, error) {
	a, err := mail.ParseAddress(strings.TrimSpace(s))
	if err != nil {
		return nil, fmt.Errorf("%q isn't a valid email address", s)
	}
	return a, nil
}

// oneLine keeps names from containers and hosts from adding email headers.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// redact removes a secret from text a server sent back.
func redact(s string, secrets ...string) string {
	for _, x := range secrets {
		if x != "" {
			s = strings.ReplaceAll(s, x, "[hidden]")
		}
	}
	return s
}
