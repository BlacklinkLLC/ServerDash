package store

import (
	"context"
	"log"
	"strings"
	"time"
)

// Audit results.
const (
	AuditSuccess = "success"
	AuditDenied  = "denied" // not signed in, or not allowed
	AuditFailed  = "failed"
)

// AuditEntry is one line of the audit log. Nothing in it may hold a secret:
// entries can't be edited afterwards.
type AuditEntry struct {
	ID     int64     `json:"id"`
	At     time.Time `json:"at"`
	User   string    `json:"user"`
	Role   string    `json:"role,omitempty"`
	Action string    `json:"action"` // "area.verb", e.g. "container.restart"
	Target string    `json:"target,omitempty"`
	Result string    `json:"result"`
	IP     string    `json:"ip,omitempty"`
	Detail string    `json:"detail,omitempty"`
}

// RecordAudit adds an entry. A failure is logged but doesn't undo or block
// what was done, which has already happened.
func (s *Store) RecordAudit(e AuditEntry) {
	if e.At.IsZero() {
		e.At = time.Now()
	}
	for _, f := range []*string{&e.User, &e.Target, &e.Detail} {
		if r := []rune(*f); len(r) > 300 {
			*f = string(r[:300]) + "…"
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := s.addAudit(ctx, e); err != nil {
		log.Printf("audit: couldn't record %s by %q: %v", e.Action, e.User, err)
	}
}

func (s *Store) addAudit(ctx context.Context, e AuditEntry) error {
	_, err := s.DB.ExecContext(ctx, `
		INSERT INTO audit_log (at, user, role, action, target, result, ip, detail) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, e.At.Unix(), e.User, e.Role, e.Action, e.Target, e.Result, e.IP, e.Detail)
	return err
}

// AuditFilter narrows ListAudit. Empty fields match everything.
type AuditFilter struct {
	User     string // exact
	Area     string // the part of the action before the dot
	Result   string
	Search   string // anywhere in user, action, target, IP or detail
	From, To time.Time
	Before   int64 // only entries with a lower ID, for paging
	Limit    int
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// ListAudit returns matching entries, newest first.
func (s *Store) ListAudit(ctx context.Context, f AuditFilter) ([]AuditEntry, error) {
	where, args := []string{"1 = 1"}, []any{}
	add := func(cond string, v ...any) { where, args = append(where, cond), append(args, v...) }
	if f.User != "" {
		add("user = ?", f.User)
	}
	if f.Area != "" {
		add(`action LIKE ? ESCAPE '\'`, likeEscaper.Replace(f.Area)+".%")
	}
	if f.Result != "" {
		add("result = ?", f.Result)
	}
	if f.Search != "" {
		q := "%" + likeEscaper.Replace(f.Search) + "%"
		add(`(user LIKE ? ESCAPE '\' OR action LIKE ? ESCAPE '\' OR target LIKE ? ESCAPE '\' OR ip LIKE ? ESCAPE '\' OR detail LIKE ? ESCAPE '\')`, q, q, q, q, q)
	}
	if !f.From.IsZero() {
		add("at >= ?", f.From.Unix())
	}
	if !f.To.IsZero() {
		add("at < ?", f.To.Unix())
	}
	if f.Before > 0 {
		add("id < ?", f.Before)
	}
	args = append(args, f.Limit)
	rows, err := s.DB.QueryContext(ctx, `
		SELECT id, at, user, role, action, target, result, ip, detail FROM audit_log
		WHERE `+strings.Join(where, " AND ")+` ORDER BY id DESC LIMIT ?
	`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AuditEntry{}
	for rows.Next() {
		var e AuditEntry
		var at int64
		if err := rows.Scan(&e.ID, &at, &e.User, &e.Role, &e.Action, &e.Target, &e.Result, &e.IP, &e.Detail); err != nil {
			return nil, err
		}
		e.At = time.Unix(at, 0).UTC()
		out = append(out, e)
	}
	return out, rows.Err()
}

// AuditUsers lists every name in the log, for the filter.
func (s *Store) AuditUsers(ctx context.Context) ([]string, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT DISTINCT user FROM audit_log WHERE user != '' ORDER BY user`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var u string
		if err := rows.Scan(&u); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// PruneAudit removes entries past their retention. The database itself
// refuses to delete recent ones (see the audit_log triggers).
func (s *Store) PruneAudit(ctx context.Context, before time.Time) error {
	_, err := s.DB.ExecContext(ctx, `DELETE FROM audit_log WHERE at < ?`, before.Unix())
	return err
}
