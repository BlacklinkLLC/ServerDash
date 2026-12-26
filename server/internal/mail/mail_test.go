package mail

import (
	"bufio"
	"context"
	"crypto/x509"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"crypto/tls"
)

var msg = Message{ID: "alert-1", From: "Dash <dash@example.com>", To: []string{"ops@example.com"}, Subject: "Disk\r\nBcc: evil@example.com", Text: "Größe\n.\nend"}

type reply struct {
	status     int
	retryAfter string
	body       string
}

func resendServer(t *testing.T, replies ...reply) (*Resend, *[]string, *[]time.Duration) {
	t.Helper()
	var keys []string
	var waits []time.Duration
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer re_secret" {
			t.Errorf("Authorization = %q", r.Header.Get("Authorization"))
		}
		rep := replies[min(len(keys), len(replies)-1)]
		keys = append(keys, r.Header.Get("Idempotency-Key"))
		if rep.retryAfter != "" {
			w.Header().Set("Retry-After", rep.retryAfter)
		}
		w.WriteHeader(rep.status)
		_, _ = io.WriteString(w, rep.body)
	}))
	t.Cleanup(srv.Close)
	r := &Resend{Key: "re_secret", url: srv.URL, sleep: func(_ context.Context, d time.Duration) error { waits = append(waits, d); return nil }}
	return r, &keys, &waits
}

func TestResendRetriesWithSameIdempotencyKey(t *testing.T) {
	r, keys, waits := resendServer(t, reply{status: 429, retryAfter: "4"}, reply{status: 500}, reply{status: 200, body: `{"id":"x"}`})
	if err := r.Send(context.Background(), msg); err != nil {
		t.Fatal(err)
	}
	if len(*keys) != 3 || (*keys)[0] != "alert-1" || (*keys)[1] != "alert-1" || (*keys)[2] != "alert-1" {
		t.Fatalf("idempotency keys = %q", *keys)
	}
	if (*waits)[0] != 4*time.Second || (*waits)[1] != 2*time.Second {
		t.Fatalf("waits = %v", *waits)
	}
}

func TestResendHandsLongWaitsBack(t *testing.T) {
	r, keys, _ := resendServer(t, reply{status: 429, retryAfter: "120", body: `{"message":"Too many requests"}`})
	err := r.Send(context.Background(), msg)
	var e *Error
	if !errors.As(err, &e) || e.RetryAfter != 2*time.Minute || len(*keys) != 1 {
		t.Fatalf("err = %v, attempts = %d", err, len(*keys))
	}
}

func TestResendShowsErrorWithoutKey(t *testing.T) {
	r, keys, _ := resendServer(t, reply{status: 403, body: `{"name":"validation_error","message":"re_secret may not send from example.com"}`})
	err := r.Send(context.Background(), msg)
	if err == nil || !strings.Contains(err.Error(), "may not send from example.com") || strings.Contains(err.Error(), "re_secret") {
		t.Fatalf("err = %v", err)
	}
	if len(*keys) != 1 {
		t.Fatalf("a permanent error was retried: %d attempts", len(*keys))
	}
}

// smtpServer is a one-connection SMTP server. mode is a Security* value.
func smtpServer(t *testing.T, mode, mechs string, rejectAuth bool) (*SMTP, chan string) {
	t.Helper()
	ts := httptest.NewUnstartedServer(nil) // borrowed for its certificate
	ts.StartTLS()
	cert, pool := ts.TLS.Certificates[0], x509.NewCertPool()
	pool.AddCert(ts.Certificate())
	ts.Close()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	seen := make(chan string, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		cfg := &tls.Config{Certificates: []tls.Certificate{cert}}
		secure := mode == SecurityTLS
		if secure {
			conn = tls.Server(conn, cfg)
		}
		defer func() { conn.Close() }()
		var log strings.Builder
		defer func() { seen <- log.String() }()
		rd := bufio.NewReader(conn)
		say := func(s string) { _, _ = io.WriteString(conn, s+"\r\n") }
		say("220 test")
		data := false
		for {
			line, err := rd.ReadString('\n')
			if err != nil {
				return
			}
			log.WriteString(line)
			up := strings.ToUpper(strings.TrimSpace(line))
			switch {
			case data:
				if up == "." {
					data = false
					say("250 queued")
				}
			case strings.HasPrefix(up, "EHLO"):
				say("250-test")
				if mode == SecurityStartTLS && !secure {
					say("250-STARTTLS")
				}
				say("250 AUTH " + mechs)
			case up == "STARTTLS":
				say("220 go")
				conn, secure = tls.Server(conn, cfg), true
				rd = bufio.NewReader(conn)
			case strings.HasPrefix(up, "AUTH LOGIN"):
				say("334 VXNlcm5hbWU6")
				l, _ := rd.ReadString('\n')
				say("334 UGFzc3dvcmQ6")
				p, _ := rd.ReadString('\n')
				log.WriteString(l + p)
				say("235 ok")
			case strings.HasPrefix(up, "AUTH"):
				if rejectAuth {
					say("535 bad password hunter2")
				} else {
					say("235 ok")
				}
			case up == "DATA":
				data = true
				say("354 go")
			case up == "QUIT":
				say("221 bye")
				return
			default:
				say("250 ok")
			}
		}
	}()
	port := ln.Addr().(*net.TCPAddr).Port
	return &SMTP{Host: "127.0.0.1", Port: port, Security: mode, Username: "dash", Password: "hunter2", rootCAs: pool}, seen
}

func TestSMTPDelivers(t *testing.T) {
	for _, tc := range []struct{ mode, mechs string }{{SecurityStartTLS, "PLAIN LOGIN"}, {SecurityTLS, "PLAIN"}, {SecurityTLS, "LOGIN"}} {
		s, seen := smtpServer(t, tc.mode, tc.mechs, false)
		if err := s.Send(context.Background(), msg); err != nil {
			t.Fatalf("%v: %v", tc, err)
		}
		got := <-seen
		for _, want := range []string{"MAIL FROM:<dash@example.com>", "RCPT TO:<ops@example.com>", "Subject: Disk Bcc: evil@example.com\r\n", "Message-ID: <alert-1@example.com>", "Gr=C3=B6=C3=9Fe"} {
			if !strings.Contains(got, want) {
				t.Errorf("%v: missing %q in:\n%s", tc, want, got)
			}
		}
		if strings.Contains(got, "\r\nBcc:") {
			t.Errorf("%v: a subject line added a header", tc)
		}
	}
}

func TestSMTPErrorsHidePassword(t *testing.T) {
	s, _ := smtpServer(t, SecurityTLS, "PLAIN", true)
	err := s.Send(context.Background(), msg)
	if err == nil || !strings.Contains(err.Error(), "bad password") || strings.Contains(err.Error(), "hunter2") {
		t.Fatalf("err = %v", err)
	}
}

func TestSMTPRefusesToSendPasswordInTheClear(t *testing.T) {
	s, seen := smtpServer(t, SecurityNone, "PLAIN", false)
	s.Security = SecurityStartTLS // but the server doesn't offer it
	if err := s.Send(context.Background(), msg); err == nil || !strings.Contains(err.Error(), "STARTTLS") {
		t.Fatalf("err = %v", err)
	}
	if strings.Contains(<-seen, "AUTH") {
		t.Fatal("tried to sign in without encryption")
	}
}
