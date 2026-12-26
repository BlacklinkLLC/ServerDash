package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Alert is a problem that is happening now, or one that recently ended and
// whose cooldown is still running.
type Alert struct {
	Key         string    // e.g. "disk:/" or "container:web:unhealthy"
	Title       string    // "Disk / is 95% full"
	Since       time.Time // when this occurrence started
	Active      bool
	ClearSince  time.Time // when it stopped being true; zero while it is
	Notified    bool      // a problem email went out for this occurrence
	LastEmailed time.Time // when a problem email was last sent for this key
}

func unix(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.Unix()
}

func fromUnix(n int64) time.Time {
	if n == 0 {
		return time.Time{}
	}
	return time.Unix(n, 0)
}

func (s *Store) Alerts(ctx context.Context) (map[string]Alert, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT key, title, since, active, clear_since, notified, last_emailed FROM alerts`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]Alert{}
	for rows.Next() {
		var a Alert
		var since, clear, emailed int64
		if err := rows.Scan(&a.Key, &a.Title, &since, &a.Active, &clear, &a.Notified, &emailed); err != nil {
			return nil, err
		}
		a.Since, a.ClearSince, a.LastEmailed = fromUnix(since), fromUnix(clear), fromUnix(emailed)
		out[a.Key] = a
	}
	return out, rows.Err()
}

// QueuedEmail waits in the database until it's delivered, so a restart or a
// provider outage doesn't lose it.
type QueuedEmail struct {
	ID        string
	Subject   string
	Body      string
	CreatedAt time.Time
	Attempts  int
	NextTry   time.Time
	LastError string
}

// SaveAlerts replaces the stored alerts and queues emails in one
// transaction, so an email is queued exactly once per state change.
func (s *Store) SaveAlerts(ctx context.Context, alerts map[string]Alert, emails []QueuedEmail) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM alerts`); err != nil {
		return err
	}
	for _, a := range alerts {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO alerts (key, title, since, active, clear_since, notified, last_emailed) VALUES (?, ?, ?, ?, ?, ?, ?)
		`, a.Key, a.Title, unix(a.Since), boolToInt(a.Active), unix(a.ClearSince), boolToInt(a.Notified), unix(a.LastEmailed)); err != nil {
			return err
		}
	}
	for _, e := range emails {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO email_queue (id, subject, body, created_at, next_try) VALUES (?, ?, ?, ?, ?)
		`, e.ID, e.Subject, e.Body, unix(e.CreatedAt), unix(e.CreatedAt)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// NextEmail returns the oldest queued email that's due.
func (s *Store) NextEmail(ctx context.Context, now time.Time) (QueuedEmail, bool, error) {
	var e QueuedEmail
	var created, next int64
	err := s.DB.QueryRowContext(ctx, `
		SELECT id, subject, body, created_at, attempts, next_try, last_error FROM email_queue
		WHERE next_try <= ? ORDER BY created_at, rowid LIMIT 1
	`, now.Unix()).Scan(&e.ID, &e.Subject, &e.Body, &created, &e.Attempts, &next, &e.LastError)
	if errors.Is(err, sql.ErrNoRows) {
		return e, false, nil
	}
	e.CreatedAt, e.NextTry = fromUnix(created), fromUnix(next)
	return e, err == nil, err
}

func (s *Store) RetryEmail(ctx context.Context, id string, next time.Time, lastError string) error {
	_, err := s.DB.ExecContext(ctx, `UPDATE email_queue SET attempts = attempts + 1, next_try = ?, last_error = ? WHERE id = ?`, unix(next), lastError, id)
	return err
}

func (s *Store) DeleteEmail(ctx context.Context, id string) error {
	_, err := s.DB.ExecContext(ctx, `DELETE FROM email_queue WHERE id = ?`, id)
	return err
}

func (s *Store) ClearAlerts(ctx context.Context) error {
	_, err := s.DB.ExecContext(ctx, `DELETE FROM alerts; DELETE FROM email_queue;`)
	return err
}

// EmailQueueStatus reports how many emails are waiting and the latest error.
func (s *Store) EmailQueueStatus(ctx context.Context) (waiting int, lastError string, err error) {
	err = s.DB.QueryRowContext(ctx, `
		SELECT COUNT(*), COALESCE((SELECT last_error FROM email_queue WHERE last_error != '' ORDER BY next_try DESC LIMIT 1), '') FROM email_queue
	`).Scan(&waiting, &lastError)
	return waiting, lastError, err
}
