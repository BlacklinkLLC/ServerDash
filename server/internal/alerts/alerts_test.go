package alerts

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"serverdash/internal/containers"
	"serverdash/internal/mail"
	"serverdash/internal/secrets"
	"serverdash/internal/store"
	"serverdash/internal/system"
)

type fakeDocker struct {
	list []containers.Container
	oom  bool
	err  error
}

func (f *fakeDocker) List(context.Context) ([]containers.Container, error) { return f.list, f.err }
func (f *fakeDocker) OOMKilled(context.Context, string) (bool, error)      { return f.oom, nil }
func (f *fakeDocker) set(state, status string) {
	f.list = []containers.Container{{ID: "1", Name: "web", State: state, Status: status}}
}

type fakeSender struct {
	sent []mail.Message
	err  error
}

func (f *fakeSender) Send(_ context.Context, m mail.Message) error {
	if f.err != nil {
		return f.err
	}
	f.sent = append(f.sent, m)
	return nil
}

func (f *fakeSender) subjects() string {
	var s []string
	for _, m := range f.sent {
		s = append(s, m.Subject)
	}
	return strings.Join(s, " | ")
}

func ptr(s string) *string { return &s }

func setup(t *testing.T) (*Manager, *fakeDocker, *fakeSender) {
	t.Helper()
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
	docker, sender := &fakeDocker{}, &fakeSender{}
	docker.set("running", "Up 1 hour")
	m := NewManager(st, box, system.NewSampler(time.Second, 10, ""), docker)
	m.newSender = func(context.Context, Settings) (mail.Sender, error) { return sender, nil }
	s := Defaults()
	s.Enabled, s.From, s.Recipients = true, "dash@example.com", []string{"ops@example.com"}
	if err := m.Save(context.Background(), s, Secrets{ResendKey: ptr("re_secret")}); err != nil {
		t.Fatal(err)
	}
	return m, docker, sender
}

func TestOneEmailPerProblemThenResolved(t *testing.T) {
	m, docker, sender := setup(t)
	ctx, now := context.Background(), time.Now()
	tick := func(d time.Duration) { now = now.Add(d); m.tick(ctx, now) }

	tick(0)
	docker.set("running", "Up 1 hour (unhealthy)")
	for range 10 {
		tick(30 * time.Second)
	}
	if len(sender.sent) != 1 || !strings.Contains(sender.sent[0].Subject, "Problem: Container web is unhealthy") {
		t.Fatalf("after 5 minutes unhealthy: %s", sender.subjects())
	}
	docker.set("running", "Up 1 hour (healthy)")
	tick(30 * time.Second)
	if len(sender.sent) != 1 {
		t.Fatal("resolved before it had stayed healthy")
	}
	for range 5 {
		tick(30 * time.Second)
	}
	if len(sender.sent) != 2 || !strings.Contains(sender.sent[1].Subject, "Resolved: Container web is unhealthy") {
		t.Fatalf("after recovery: %s", sender.subjects())
	}

	// Failing again inside the cooldown stays quiet, both ways...
	docker.set("running", "Up 1 hour (unhealthy)")
	tick(time.Minute)
	docker.set("running", "Up 1 hour (healthy)")
	tick(time.Minute)
	tick(3 * time.Minute)
	if len(sender.sent) != 2 {
		t.Fatalf("during cooldown: %s", sender.subjects())
	}
	// ...but a problem still there when it ends is reported.
	docker.set("running", "Up 1 hour (unhealthy)")
	tick(time.Minute)
	tick(time.Hour)
	if len(sender.sent) != 3 {
		t.Fatalf("after cooldown: %s", sender.subjects())
	}
}

func TestCrashDetection(t *testing.T) {
	for _, tc := range []struct {
		name, state, status string
		oom, alert          bool
	}{
		{"error exit", "exited", "Exited (1) 3 seconds ago", false, true},
		{"crash loop", "restarting", "Restarting (1) 2 seconds ago", false, true},
		{"out of memory", "exited", "Exited (137) 1 second ago", true, true},
		{"docker stop", "exited", "Exited (143) 1 second ago", false, false},
		{"forced stop", "exited", "Exited (137) 1 second ago", false, false},
		{"finished", "exited", "Exited (0) 1 second ago", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, docker, sender := setup(t)
			now := time.Now()
			m.tick(context.Background(), now)
			docker.set(tc.state, tc.status)
			docker.oom = tc.oom
			m.tick(context.Background(), now.Add(time.Minute))
			if got := len(sender.sent) == 1; got != tc.alert {
				t.Fatalf("alerted = %v, want %v (%s)", got, tc.alert, sender.subjects())
			}
		})
	}
}

func TestOldCrashIsNotNews(t *testing.T) {
	m, docker, sender := setup(t)
	docker.set("exited", "Exited (1) 3 weeks ago")
	m.tick(context.Background(), time.Now())
	m.tick(context.Background(), time.Now().Add(time.Minute))
	if len(sender.sent) != 0 {
		t.Fatal(sender.subjects())
	}
}

func TestNoAnswerIsNotResolved(t *testing.T) {
	m, docker, sender := setup(t)
	ctx, now := context.Background(), time.Now()
	docker.set("running", "Up (unhealthy)")
	m.tick(ctx, now)
	docker.err = errors.New("socket gone")
	for i := range 20 {
		m.tick(ctx, now.Add(time.Duration(i)*time.Minute))
	}
	if len(sender.sent) != 1 {
		t.Fatal(sender.subjects())
	}
}

func TestSwitchingARuleOffIsNotResolved(t *testing.T) {
	m, docker, sender := setup(t)
	ctx, now := context.Background(), time.Now()
	docker.set("running", "Up (unhealthy)")
	m.tick(ctx, now)
	s, _ := m.settings.load(ctx)
	s.Containers = false
	if err := m.Save(ctx, s, Secrets{}); err != nil {
		t.Fatal(err)
	}
	m.tick(ctx, now.Add(time.Minute))
	m.tick(ctx, now.Add(10*time.Minute))
	if len(sender.sent) != 1 {
		t.Fatal(sender.subjects())
	}
}

func TestFailedEmailIsRetriedWithSameID(t *testing.T) {
	m, docker, sender := setup(t)
	ctx, now := context.Background(), time.Now()
	docker.set("running", "Up (unhealthy)")
	sender.err = &mail.Error{Err: errors.New("Resend: Too many requests (429)"), RetryAfter: 5 * time.Minute}
	m.tick(ctx, now)
	v, err := m.View(ctx)
	if err != nil || v.WaitingEmails != 1 || !strings.Contains(v.LastError, "429") {
		t.Fatalf("view = %+v, %v", v, err)
	}
	sender.err = nil
	m.tick(ctx, now.Add(2*time.Minute))
	if len(sender.sent) != 0 {
		t.Fatal("retried before the provider said to")
	}
	m.tick(ctx, now.Add(6*time.Minute))
	m.tick(ctx, now.Add(7*time.Minute))
	if len(sender.sent) != 1 || sender.sent[0].ID == "" {
		t.Fatalf("sent %d", len(sender.sent))
	}
}

func TestDiskHysteresisAndSustainedLoad(t *testing.T) {
	s := Defaults()
	if p := diskProblems(s, map[string]float64{"/": 89}, nil); len(p) != 0 {
		t.Fatalf("89%% = %v", p)
	}
	open := map[string]store.Alert{"disk:/": {Active: true}}
	if p := diskProblems(s, map[string]float64{"/": 89}, open); len(p) != 1 {
		t.Fatal("an open disk alert closed just under its limit")
	}

	now := time.Now()
	series := func(minutes int, cpu float64) (out []system.Sample) {
		for i := minutes * 12; i >= 0; i-- {
			out = append(out, system.Sample{At: now.Add(-time.Duration(i) * 5 * time.Second), CPUPercent: cpu})
		}
		return out
	}
	if _, known := loadProblems(s, series(3, 100), now); known {
		t.Fatal("judged 10 minutes from 3 minutes of data")
	}
	if p, _ := loadProblems(s, series(12, 97), now); len(p) != 1 || p[0].key != "cpu" {
		t.Fatalf("sustained = %v", p)
	}
	spike := series(12, 20)
	for i := len(spike) - 12; i < len(spike); i++ {
		spike[i].CPUPercent = 100
	}
	if p, _ := loadProblems(s, spike, now); len(p) != 0 {
		t.Fatalf("a one-minute spike alerted: %v", p)
	}
}

func TestSecretsStayHidden(t *testing.T) {
	m, _, _ := setup(t)
	ctx := context.Background()
	s, _ := m.settings.load(ctx)
	s.Provider, s.SMTPHost, s.SMTPUsername = mail.ProviderSMTP, "smtp.example.com", "dash"
	if err := m.Save(ctx, s, Secrets{SMTPPassword: ptr("hunter2")}); err != nil {
		t.Fatal(err)
	}
	v, err := m.View(ctx)
	if err != nil || !v.HasResendKey || !v.HasSMTPPassword {
		t.Fatalf("view = %+v, %v", v, err)
	}
	raw, _ := json.Marshal(v)
	if strings.Contains(string(raw), "hunter2") || strings.Contains(string(raw), "re_secret") {
		t.Fatalf("a secret reached the API: %s", raw)
	}
	for _, name := range []string{resendSecret, smtpSecret} {
		if stored, _, _ := m.store.GetSetting(ctx, name); strings.Contains(stored, "hunter2") || strings.Contains(stored, "re_secret") {
			t.Fatalf("%s is stored in the clear", name)
		}
	}
	// Pointing the saved password at another server would reveal it.
	s.SMTPHost = "evil.example.com"
	if err := m.Save(ctx, s, Secrets{}); err == nil {
		t.Fatal("moved the saved password to a new server without asking for it")
	}
}

func TestOffByDefault(t *testing.T) {
	if Defaults().Enabled {
		t.Fatal("alerts must be off until an admin turns them on")
	}
	m, _, _ := setup(t)
	s := Defaults()
	s.Enabled = true
	if err := m.Save(context.Background(), s, Secrets{}); err == nil {
		t.Fatal("turned on without a from address or recipients")
	}
}
