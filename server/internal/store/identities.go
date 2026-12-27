package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Identity links a single sign-on user to an account. Without one it's a
// request waiting for an admin.
type Identity struct {
	ID            int64
	Issuer        string
	Subject       string
	Email         string
	EmailVerified bool
	Name          string
	Picture       string // its address at the provider
	UserID        int64  // 0 while waiting
	Username      string
	LastSeen      time.Time
}

// maxPendingIdentities caps the waiting list: with a public provider,
// anyone at all can sign in there and end up on it.
const maxPendingIdentities = 100

// UserByIdentity finds the account linked to exactly this issuer and
// subject, or ErrNotFound.
func (s *Store) UserByIdentity(ctx context.Context, issuer, subject string) (User, error) {
	return s.scanUser(ctx, s.DB.QueryRowContext(ctx, `
		SELECT u.id, u.username, `+effectiveRole+`, u.created_at
		FROM identities i JOIN users u ON u.id = i.user_id
		WHERE i.issuer = ? AND i.subject = ?
	`, issuer, subject))
}

// SeenIdentity records a verified sign-in, adding unknown ones to the
// waiting list. At most one write a minute per identity: with Cloudflare
// Access this runs on every request.
func (s *Store) SeenIdentity(ctx context.Context, i Identity) error {
	now := time.Now().Unix()
	_, err := s.DB.ExecContext(ctx, `
		INSERT INTO identities (issuer, subject, email, email_verified, name, picture, last_seen)
		SELECT ?, ?, ?, ?, ?, ?, ?
		WHERE (SELECT COUNT(*) FROM identities WHERE user_id IS NULL) < ?
			OR EXISTS (SELECT 1 FROM identities WHERE issuer = ? AND subject = ?)
		ON CONFLICT (issuer, subject) DO UPDATE SET
			email = excluded.email, email_verified = excluded.email_verified, name = excluded.name, picture = excluded.picture, last_seen = excluded.last_seen
		WHERE last_seen <= excluded.last_seen - 60
	`, i.Issuer, i.Subject, i.Email, boolToInt(i.EmailVerified), i.Name, i.Picture, now, maxPendingIdentities, i.Issuer, i.Subject)
	return err
}

func (s *Store) ListIdentities(ctx context.Context) ([]Identity, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT i.id, i.issuer, i.subject, i.email, i.email_verified, i.name, COALESCE(i.user_id, 0), COALESCE(u.username, ''), i.last_seen
		FROM identities i LEFT JOIN users u ON u.id = i.user_id
		ORDER BY i.user_id IS NOT NULL, i.last_seen DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Identity{}
	for rows.Next() {
		var i Identity
		var seen int64
		if err := rows.Scan(&i.ID, &i.Issuer, &i.Subject, &i.Email, &i.EmailVerified, &i.Name, &i.UserID, &i.Username, &seen); err != nil {
			return nil, err
		}
		i.LastSeen = time.Unix(seen, 0)
		out = append(out, i)
	}
	return out, rows.Err()
}

// LinkIdentity approves a waiting identity for an existing account.
func (s *Store) LinkIdentity(ctx context.Context, id, userID int64) error {
	res, err := s.DB.ExecContext(ctx, `
		UPDATE identities SET user_id = ? WHERE id = ? AND user_id IS NULL AND EXISTS (SELECT 1 FROM users WHERE id = ?)
	`, userID, id, userID)
	if err != nil {
		return err
	}
	return checkRowsAffected(res)
}

// ApproveIdentity creates an account for a waiting identity. The account has
// no password, so it can't sign in locally unless an admin sets one.
func (s *Store) ApproveIdentity(ctx context.Context, id int64, role Role) (User, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return User{}, err
	}
	defer tx.Rollback()
	var email, name, subject string
	err = tx.QueryRowContext(ctx, `SELECT email, name, subject FROM identities WHERE id = ? AND user_id IS NULL`, id).Scan(&email, &name, &subject)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	} else if err != nil {
		return User{}, err
	}
	base := subject
	for _, v := range []string{name, email} {
		if strings.TrimSpace(v) != "" {
			base = strings.TrimSpace(v)
		}
	}
	// Never reuse an existing account because its name happens to match.
	username := base
	for n := 2; ; n++ {
		var taken int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE username = ? COLLATE NOCASE`, username).Scan(&taken); err != nil {
			return User{}, err
		}
		if taken == 0 {
			break
		}
		username = fmt.Sprintf("%s-%d", base, n)
	}
	// "!" is not a bcrypt hash, so no password matches it.
	column, custom := role.columns()
	res, err := tx.ExecContext(ctx, `INSERT INTO users (username, password_hash, role, custom_role) VALUES (?, '!', ?, ?)`, username, column, custom)
	if err != nil {
		return User{}, err
	}
	u := User{Username: username, Role: role, CreatedAt: time.Now()}
	u.ID, _ = res.LastInsertId()
	if _, err := tx.ExecContext(ctx, `UPDATE identities SET user_id = ? WHERE id = ?`, u.ID, id); err != nil {
		return User{}, err
	}
	return u, tx.Commit()
}

// DeleteIdentity dismisses a request or unlinks an account. Unlinking also
// ends the account's sessions, since any of them may have come from it.
func (s *Store) DeleteIdentity(ctx context.Context, id int64) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = (SELECT user_id FROM identities WHERE id = ?)`, id); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM identities WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if err := checkRowsAffected(res); err != nil {
		return err
	}
	return tx.Commit()
}
