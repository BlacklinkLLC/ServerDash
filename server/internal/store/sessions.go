package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"time"
)

// Device is where a session was started, as far as ServerDash can tell.
type Device struct {
	IP    string
	Agent string // the browser's own description of itself
	Via   string // password | sso
}

type Session struct {
	Token     string
	UserID    int64
	ExpiresAt time.Time
	CreatedAt time.Time
	LastSeen  time.Time // zero for ones from before this was kept
	Device
}

// PublicID names a session without giving away its token.
func (s Session) PublicID() string {
	sum := sha256.Sum256([]byte("session " + s.Token))
	return hex.EncodeToString(sum[:12])
}

const sessionTTL = 7 * 24 * time.Hour

func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

const maxAgent = 300

func (s *Store) CreateSession(ctx context.Context, userID int64, d Device) (Session, error) {
	token, err := newToken()
	if err != nil {
		return Session{}, err
	}
	d.Agent = d.Agent[:min(len(d.Agent), maxAgent)]
	now := time.Now()
	sess := Session{Token: token, UserID: userID, ExpiresAt: now.Add(sessionTTL), CreatedAt: now, LastSeen: now, Device: d}
	_, err = s.DB.ExecContext(ctx,
		`INSERT INTO sessions (token, user_id, expires_at, last_seen, ip, agent, via) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		sess.Token, sess.UserID, sess.ExpiresAt, now.Unix(), d.IP, d.Agent, d.Via)
	if err != nil {
		return Session{}, err
	}
	return sess, nil
}

// UserBySession resolves a session token to its user, treating an expired
// or unknown token as "not found" rather than a distinct error, since
// callers only care whether the caller is authenticated.
func (s *Store) UserBySession(ctx context.Context, token string) (User, error) {
	u, _, err := s.SessionUser(ctx, token)
	return u, err
}

// SessionUser is UserBySession, and when the session was last seen.
func (s *Store) SessionUser(ctx context.Context, token string) (User, time.Time, error) {
	var seen int64
	u, err := s.scanUser(ctx, s.DB.QueryRowContext(ctx, `
		SELECT u.id, u.username, `+effectiveRole+`, u.created_at, s.last_seen
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token = ? AND s.expires_at > CURRENT_TIMESTAMP
	`, token), &seen)
	return u, time.Unix(seen, 0), err
}

// SawSession notes that a session is still in use, and from where.
func (s *Store) SawSession(ctx context.Context, token, ip string) error {
	_, err := s.DB.ExecContext(ctx, `UPDATE sessions SET last_seen = ?, ip = ? WHERE token = ?`, time.Now().Unix(), ip, token)
	return err
}

// Sessions lists where someone is signed in, the most recently used first.
func (s *Store) Sessions(ctx context.Context, userID int64) ([]Session, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT token, created_at, last_seen, ip, agent, via FROM sessions
		WHERE user_id = ? AND expires_at > CURRENT_TIMESTAMP ORDER BY last_seen DESC, created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Session
	for rows.Next() {
		sess := Session{UserID: userID}
		var seen int64
		if err := rows.Scan(&sess.Token, &sess.CreatedAt, &seen, &sess.IP, &sess.Agent, &sess.Via); err != nil {
			return nil, err
		}
		if seen > 0 {
			sess.LastSeen = time.Unix(seen, 0)
		}
		out = append(out, sess)
	}
	return out, rows.Err()
}

func (s *Store) DeleteSession(ctx context.Context, token string) error {
	_, err := s.DB.ExecContext(ctx, `DELETE FROM sessions WHERE token = ?`, token)
	return err
}

// DeleteSessions signs someone out everywhere, except where the token is
// except.
func (s *Store) DeleteSessions(ctx context.Context, userID int64, except string) error {
	_, err := s.DB.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ? AND token <> ?`, userID, except)
	return err
}

// DeleteExpiredSessions is run periodically to keep the table from growing
// without bound.
func (s *Store) DeleteExpiredSessions(ctx context.Context) error {
	_, err := s.DB.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at <= CURRENT_TIMESTAMP`)
	return err
}
