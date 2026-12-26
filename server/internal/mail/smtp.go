package mail

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"time"
)

const (
	SecurityStartTLS = "starttls" // usually port 587
	SecurityTLS      = "tls"      // usually port 465
	SecurityNone     = "none"     // a relay on a trusted network
)

type SMTP struct {
	Host     string
	Port     int
	Security string
	Username string
	Password string

	rootCAs *x509.CertPool // tests
}

func (s *SMTP) Send(ctx context.Context, m Message) error {
	if err := s.send(ctx, m); err != nil {
		return errors.New(redact("SMTP: "+oneLine(err.Error()), s.Password))
	}
	return nil
}

func (s *SMTP) send(ctx context.Context, m Message) error {
	from, err := ParseAddress(m.From)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	addr := net.JoinHostPort(s.Host, strconv.Itoa(s.Port))
	tlsConfig := &tls.Config{ServerName: s.Host, RootCAs: s.rootCAs, MinVersion: tls.VersionTLS12}
	conn, err := (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("couldn't connect to %s: %w", addr, err)
	}
	defer conn.Close()
	if d, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(d)
	}
	if s.Security == SecurityTLS {
		conn = tls.Client(conn, tlsConfig)
	}
	c, err := smtp.NewClient(conn, s.Host)
	if err != nil {
		return err
	}
	defer c.Close()

	if s.Security == SecurityStartTLS {
		// Refuse rather than fall back: carrying on would send the password
		// in the clear.
		if ok, _ := c.Extension("STARTTLS"); !ok {
			return errors.New("the server doesn't offer STARTTLS; choose TLS, or no encryption for a trusted local relay")
		}
		if err := c.StartTLS(tlsConfig); err != nil {
			return err
		}
	}
	if s.Username != "" {
		if s.Security == SecurityNone && !isLoopback(s.Host) {
			return errors.New("signing in needs TLS or STARTTLS, so the password isn't sent in the clear")
		}
		_, mechs := c.Extension("AUTH")
		var auth smtp.Auth = smtp.PlainAuth("", s.Username, s.Password, s.Host)
		if up := " " + strings.ToUpper(mechs) + " "; !strings.Contains(up, " PLAIN ") && strings.Contains(up, " LOGIN ") {
			auth = &loginAuth{s.Username, s.Password}
		}
		if err := c.Auth(auth); err != nil {
			return fmt.Errorf("sign-in failed: %w", err)
		}
	}
	if err := c.Mail(from.Address); err != nil {
		return err
	}
	for _, to := range m.To {
		a, err := ParseAddress(to)
		if err != nil {
			return err
		}
		if err := c.Rcpt(a.Address); err != nil {
			return fmt.Errorf("%s: %w", a.Address, err)
		}
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	body, err := render(m, time.Now())
	if err != nil {
		return err
	}
	if _, err := w.Write(body); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	// Accepted: an error saying goodbye mustn't cause a second copy.
	_ = c.Quit()
	return nil
}

func isLoopback(host string) bool {
	ip := net.ParseIP(host)
	return host == "localhost" || ip != nil && ip.IsLoopback()
}

func render(m Message, now time.Time) ([]byte, error) {
	from, err := ParseAddress(m.From)
	if err != nil {
		return nil, err
	}
	var to []string
	for _, t := range m.To {
		a, err := ParseAddress(t)
		if err != nil {
			return nil, err
		}
		to = append(to, a.String())
	}
	var b bytes.Buffer
	domain := from.Address[strings.LastIndex(from.Address, "@")+1:]
	for _, h := range [][2]string{
		{"From", from.String()},
		{"To", strings.Join(to, ", ")},
		{"Subject", mime.QEncoding.Encode("utf-8", oneLine(m.Subject))},
		{"Date", now.Format(time.RFC1123Z)},
		{"Message-ID", "<" + m.ID + "@" + domain + ">"},
		{"Auto-Submitted", "auto-generated"},
		{"MIME-Version", "1.0"},
		{"Content-Type", "text/plain; charset=utf-8"},
		{"Content-Transfer-Encoding", "quoted-printable"},
	} {
		fmt.Fprintf(&b, "%s: %s\r\n", h[0], h[1])
	}
	b.WriteString("\r\n")
	q := quotedprintable.NewWriter(&b)
	if _, err := q.Write([]byte(strings.ReplaceAll(m.Text, "\n", "\r\n"))); err != nil {
		return nil, err
	}
	err = q.Close()
	return b.Bytes(), err
}

// loginAuth is the older LOGIN mechanism some servers offer instead of
// PLAIN. Send only reaches it over TLS or loopback.
type loginAuth struct{ username, password string }

func (a *loginAuth) Start(*smtp.ServerInfo) (string, []byte, error) { return "LOGIN", nil, nil }

func (a *loginAuth) Next(prompt []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}
	switch p := strings.ToLower(string(prompt)); {
	case strings.Contains(p, "username"):
		return []byte(a.username), nil
	case strings.Contains(p, "password"):
		return []byte(a.password), nil
	}
	return nil, errors.New("unexpected prompt during sign-in")
}
