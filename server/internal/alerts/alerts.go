package alerts

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"serverdash/internal/mail"
	"serverdash/internal/secrets"
	"serverdash/internal/store"
	"serverdash/internal/system"
)

const (
	checkEvery = 30 * time.Second
	// Resend remembers idempotency keys for 24 hours; retrying past that
	// could send a second copy, and the news is stale by then anyway.
	giveUpAfter = 23 * time.Hour
)

type Manager struct {
	settings settingsStore
	store    *store.Store
	sampler  *system.Sampler
	docker   ContainerLister
	watch    containerWatch
	wake     chan struct{}

	// mu serializes checks, deliveries and settings changes.
	mu         sync.Mutex
	lastSentAt time.Time

	newSender func(context.Context, Settings) (mail.Sender, error) // tests replace it
}

func NewManager(st *store.Store, box *secrets.Box, sampler *system.Sampler, docker ContainerLister) *Manager {
	m := &Manager{store: st, settings: settingsStore{st, box}, sampler: sampler, docker: docker, wake: make(chan struct{}, 1)}
	m.newSender = m.settings.sender
	return m
}

func (m *Manager) Start(ctx context.Context) {
	go func() {
		t := time.NewTicker(checkEvery)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			case <-m.wake:
			}
			m.tick(ctx, time.Now())
		}
	}()
}

func (m *Manager) tick(ctx context.Context, now time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, err := m.settings.load(ctx)
	if err != nil {
		log.Printf("alerts: settings: %v", err)
		return
	}
	if !s.Enabled {
		return
	}
	if err := m.check(ctx, s, now); err != nil {
		log.Printf("alerts: %v", err)
	}
	m.deliver(ctx, s, now)
}

// check compares what's wrong now with what's stored, and queues emails
// for what changed.
func (m *Manager) check(ctx context.Context, s Settings, now time.Time) error {
	stored, err := m.store.Alerts(ctx)
	if err != nil {
		return err
	}
	before := len(stored)
	// A rule that was switched off just stops; that isn't a fix to announce.
	for key := range stored {
		if !s.watches(key) {
			delete(stored, key)
		}
	}
	samples := m.sampler.History()

	var found []problem
	// unknown marks groups that couldn't be checked this time. Their open
	// alerts are left alone: no answer isn't the same as "fixed".
	unknown := func(string) bool { return false }
	skip := func(match func(string) bool) {
		prev := unknown
		unknown = func(k string) bool { return prev(k) || match(k) }
	}
	if s.Disks {
		if len(samples) == 0 {
			skip(func(k string) bool { return strings.HasPrefix(k, "disk:") })
		} else {
			found = append(found, diskProblems(s, samples[len(samples)-1].Disks, stored)...)
		}
	}
	load, known := loadProblems(s, samples, now)
	found = append(found, load...)
	if !known {
		skip(func(k string) bool { return k == "cpu" || k == "memory" })
	}
	if s.Containers && m.docker != nil {
		dctx, cancel := context.WithTimeout(ctx, 15*time.Second)
		p, err := m.watch.problems(dctx, m.docker, stored)
		cancel()
		if err != nil {
			skip(func(k string) bool { return strings.HasPrefix(k, "container:") })
		}
		found = append(found, p...)
	}

	next, started, resolved := step(stored, found, unknown, time.Duration(s.CooldownMinutes)*time.Minute, now)
	var emails []store.QueuedEmail
	if len(started) > 0 {
		emails = append(emails, compose("Problem", started, now))
	}
	if len(resolved) > 0 {
		emails = append(emails, compose("Resolved", resolved, now))
	}
	if before == 0 && len(next) == 0 {
		return nil
	}
	return m.store.SaveAlerts(ctx, next, emails)
}

// step works out the new state. It returns the alerts to email as started
// and as resolved.
func step(stored map[string]store.Alert, found []problem, unknown func(string) bool, cooldown time.Duration, now time.Time) (next map[string]store.Alert, started, resolved []store.Alert) {
	next = map[string]store.Alert{}
	current := map[string]bool{}
	for _, p := range found {
		current[p.key] = true
		a := stored[p.key]
		a.Key, a.Title, a.ClearSince = p.key, p.title, time.Time{}
		if !a.Active {
			a.Active, a.Notified, a.Since = true, false, now
		}
		// In cooldown it stays quiet, but if it's still broken when the
		// cooldown ends, it's worth an email after all.
		if !a.Notified && (a.LastEmailed.IsZero() || now.Sub(a.LastEmailed) >= cooldown) {
			a.Notified, a.LastEmailed = true, now
			started = append(started, a)
		}
		next[p.key] = a
	}
	for key, a := range stored {
		if current[key] {
			continue
		}
		if !a.Active {
			if now.Sub(a.LastEmailed) < cooldown {
				next[key] = a // only kept to remember the cooldown
			}
			continue
		}
		if unknown(key) {
			next[key] = a
			continue
		}
		if a.ClearSince.IsZero() {
			a.ClearSince = now
		}
		hold := clearAfter
		if strings.HasSuffix(key, ":crashed") {
			hold = crashClearAfter
		}
		if now.Sub(a.ClearSince) >= hold {
			a.Active = false
			// Nobody heard about the problem, so nobody needs the all-clear.
			if a.Notified {
				resolved = append(resolved, a)
			}
		}
		next[key] = a
	}
	byTitle := func(l []store.Alert) { sort.Slice(l, func(i, j int) bool { return l[i].Title < l[j].Title }) }
	byTitle(started)
	byTitle(resolved)
	return next, started, resolved
}

func compose(kind string, list []store.Alert, now time.Time) store.QueuedEmail {
	host, _ := os.Hostname()
	subject := fmt.Sprintf("[%s] %s: %s", host, kind, list[0].Title)
	if len(list) > 1 {
		subject += fmt.Sprintf(" (and %d more)", len(list)-1)
	}
	var b strings.Builder
	for _, a := range list {
		if kind == "Resolved" {
			fmt.Fprintf(&b, "Resolved: %s\n  Started %s, lasted %s\n\n", a.Title, stamp(a.Since), a.ClearSince.Sub(a.Since).Round(time.Minute))
		} else {
			fmt.Fprintf(&b, "%s\n  Since %s\n\n", a.Title, stamp(a.Since))
		}
	}
	fmt.Fprintf(&b, "Server: %s\nSent by ServerDash. An admin can change these alerts under Admin > Alerts.\n", host)
	return store.QueuedEmail{ID: newID(), Subject: subject, Body: b.String(), CreatedAt: now}
}

func stamp(t time.Time) string { return t.Format("Mon 2 Jan 15:04 MST") }

func newID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// deliver sends queued emails until one fails, so an outage costs one
// attempt per check rather than one per email.
func (m *Manager) deliver(ctx context.Context, s Settings, now time.Time) {
	for {
		e, ok, err := m.store.NextEmail(ctx, now)
		if err != nil || !ok {
			return
		}
		if now.Sub(e.CreatedAt) > giveUpAfter {
			log.Printf("alerts: giving up on email %q after %d attempts: %s", e.Subject, e.Attempts, e.LastError)
			_ = m.store.DeleteEmail(ctx, e.ID)
			continue
		}
		if err := m.send(ctx, s, e.ID, e.Subject, e.Body); err != nil {
			log.Printf("alerts: send email: %v", err)
			_ = m.store.RetryEmail(ctx, e.ID, now.Add(retryIn(e.Attempts, err)), err.Error())
			return
		}
		m.lastSentAt = time.Now()
		if err := m.store.DeleteEmail(ctx, e.ID); err != nil {
			log.Printf("alerts: %v", err)
			return
		}
	}
}

// retryIn doubles from one minute to an hour, or longer if the provider
// asked for it.
func retryIn(attempts int, err error) time.Duration {
	d := min(time.Hour, time.Minute<<min(attempts, 6))
	var e *mail.Error
	if errors.As(err, &e) {
		d = max(d, e.RetryAfter)
	}
	return d
}

func (m *Manager) send(ctx context.Context, s Settings, id, subject, body string) error {
	sender, err := m.newSender(ctx, s)
	if err != nil {
		return err
	}
	// The key covers the addresses too: Resend rejects a key reused with
	// different content, which would block retries after a settings fix.
	sum := sha256.Sum256([]byte(id + "\n" + s.From + "\n" + strings.Join(s.Recipients, "\n")))
	return sender.Send(ctx, mail.Message{ID: hex.EncodeToString(sum[:16]), From: s.From, To: s.Recipients, Subject: subject, Text: body})
}

// --- API ---

// View is what the admin page shows. Secrets appear only as "is it set".
type View struct {
	Settings
	HasResendKey    bool     `json:"hasResendKey"`
	HasSMTPPassword bool     `json:"hasSmtpPassword"`
	Active          []string `json:"active"`
	WaitingEmails   int      `json:"waitingEmails"`
	LastError       string   `json:"lastError,omitempty"`
	LastSentAt      string   `json:"lastSentAt,omitempty"`
}

func (m *Manager) View(ctx context.Context) (View, error) {
	s, err := m.settings.load(ctx)
	if err != nil {
		return View{}, err
	}
	v := View{Settings: s, Active: []string{}, HasResendKey: m.settings.hasSecret(ctx, resendSecret), HasSMTPPassword: m.settings.hasSecret(ctx, smtpSecret)}
	list, err := m.store.Alerts(ctx)
	if err != nil {
		return View{}, err
	}
	for _, a := range list {
		if a.Active {
			v.Active = append(v.Active, a.Title)
		}
	}
	sort.Strings(v.Active)
	v.WaitingEmails, v.LastError, err = m.store.EmailQueueStatus(ctx)
	if m.mu.TryLock() { // don't hold the page up behind a slow delivery
		if !m.lastSentAt.IsZero() {
			v.LastSentAt = m.lastSentAt.Format(time.RFC3339)
		}
		m.mu.Unlock()
	}
	return v, err
}

func (m *Manager) Save(ctx context.Context, s Settings, sec Secrets) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.settings.save(ctx, s, sec); err != nil {
		return err
	}
	if !s.Enabled {
		m.watch = containerWatch{}
		return m.store.ClearAlerts(ctx)
	}
	select {
	case m.wake <- struct{}{}:
	default:
	}
	return nil
}

// SendTest sends one email with the saved settings and returns the
// provider's own error if that fails.
func (m *Manager) SendTest(ctx context.Context) error {
	s, err := m.settings.load(ctx)
	if err != nil {
		return err
	}
	if s.From == "" || len(s.Recipients) == 0 {
		return errors.New("save a from address and at least one recipient first")
	}
	host, _ := os.Hostname()
	return m.send(ctx, s, newID(), fmt.Sprintf("[%s] Test email from ServerDash", host),
		fmt.Sprintf("Email alerts from ServerDash on %s are working.\n", host))
}
