package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type Role string

const (
	RoleAdmin    Role = "admin"
	RoleOperator Role = "operator"
	RoleViewer   Role = "viewer"
)

// Original reports whether r is one of the three roles every version knows.
func (r Role) Original() bool {
	return r == RoleAdmin || r == RoleOperator || r == RoleViewer
}

type User struct {
	ID        int64
	Username  string
	Role      Role
	CreatedAt time.Time

	RoleName    string
	Permissions PermissionSet // looked up on every request, so changes apply at once
}

func (u User) Can(p Permission) bool { return u.Permissions.Has(p) }

var ErrNotFound = errors.New("not found")
var ErrConflict = errors.New("already exists")

// UserCount is used to decide whether the first-run setup wizard should
// still be shown.
func (s *Store) UserCount(ctx context.Context) (int, error) {
	var n int
	err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&n)
	return n, err
}

func (s *Store) CreateUser(ctx context.Context, username, password string, role Role) (User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, fmt.Errorf("hash password: %w", err)
	}

	base, custom := role.columns()
	res, err := s.DB.ExecContext(ctx,
		`INSERT INTO users (username, password_hash, role, custom_role) VALUES (?, ?, ?, ?)`,
		username, string(hash), base, custom)
	if err != nil {
		return User{}, ErrConflict
	}
	id, _ := res.LastInsertId()
	return s.withPermissions(ctx, User{ID: id, Username: username, Role: role, CreatedAt: time.Now()})
}

func (s *Store) VerifyPassword(ctx context.Context, username, password string) (User, error) {
	var u User
	var hash string
	err := s.DB.QueryRowContext(ctx,
		`SELECT u.id, u.username, u.password_hash, `+effectiveRole+`, u.created_at FROM users u WHERE u.username = ?`, username,
	).Scan(&u.ID, &u.Username, &hash, &u.Role, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		// Still run bcrypt so login timing doesn't reveal whether the
		// username exists.
		_ = bcrypt.CompareHashAndPassword([]byte("$2a$10$invalidinvalidinvalidinvalidinvalidinvalidinvalidinva"), []byte(password))
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return User{}, ErrNotFound
	}
	return s.withPermissions(ctx, u)
}

// UserByID returns one user, or ErrNotFound.
func (s *Store) UserByID(ctx context.Context, id int64) (User, error) {
	return s.scanUser(ctx, s.DB.QueryRowContext(ctx, `SELECT u.id, u.username, `+effectiveRole+`, u.created_at FROM users u WHERE u.id = ?`, id))
}

func (s *Store) scanUser(ctx context.Context, row *sql.Row) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Username, &u.Role, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	} else if err != nil {
		return User{}, err
	}
	return s.withPermissions(ctx, u)
}

func (s *Store) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT u.id, u.username, `+effectiveRole+`, u.created_at FROM users u ORDER BY u.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.Role, &u.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close() // the pool has one connection, and the lookups need it
	for i := range users {
		if users[i], err = s.withPermissions(ctx, users[i]); err != nil {
			return nil, err
		}
	}
	return users, nil
}

// noOtherAdmin is true when the user is the only admin left.
const noOtherAdmin = `(SELECT role FROM users WHERE id = ?1) = 'admin' AND (SELECT COUNT(*) FROM users WHERE role = 'admin') = 1`

// AdminHasPassword reports whether some admin can sign in without SSO.
func (s *Store) AdminHasPassword(ctx context.Context) (ok bool, err error) {
	err = s.DB.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE role = 'admin' AND password_hash <> '!')`).Scan(&ok)
	return ok, err
}

func (s *Store) isLastAdmin(ctx context.Context, id int64) bool {
	var last bool
	_ = s.DB.QueryRowContext(ctx, `SELECT `+noOtherAdmin, id).Scan(&last)
	return last
}

func (s *Store) SetUserRole(ctx context.Context, id int64, role Role) error {
	base, custom := role.columns()
	// Checked in the same statement, so that two admins demoting each other
	// at once can't leave none.
	res, err := s.DB.ExecContext(ctx, `UPDATE users SET role = ?2, custom_role = ?3 WHERE id = ?1 AND (?2 = 'admin' OR NOT (`+noOtherAdmin+`))`, id, base, custom)
	if err != nil {
		return err
	}
	if err := checkRowsAffected(res); err != nil {
		if s.isLastAdmin(ctx, id) {
			return ErrLastAdmin
		}
		return err
	}
	return nil
}

func (s *Store) SetUserPassword(ctx context.Context, id int64, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	res, err := s.DB.ExecContext(ctx, `UPDATE users SET password_hash = ? WHERE id = ?`, string(hash), id)
	if err != nil {
		return err
	}
	return checkRowsAffected(res)
}

func (s *Store) DeleteUser(ctx context.Context, id int64) error {
	res, err := s.DB.ExecContext(ctx, `DELETE FROM users WHERE id = ?1 AND NOT (`+noOtherAdmin+`)`, id)
	if err != nil {
		return err
	}
	if err := checkRowsAffected(res); err != nil {
		if s.isLastAdmin(ctx, id) {
			return ErrLastAdmin
		}
		return err
	}
	return nil
}

func checkRowsAffected(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// --- Sessions ---

type Session struct {
	Token     string
	UserID    int64
	ExpiresAt time.Time
}

const sessionTTL = 7 * 24 * time.Hour

func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func (s *Store) CreateSession(ctx context.Context, userID int64) (Session, error) {
	token, err := newToken()
	if err != nil {
		return Session{}, err
	}
	sess := Session{Token: token, UserID: userID, ExpiresAt: time.Now().Add(sessionTTL)}
	_, err = s.DB.ExecContext(ctx,
		`INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, ?)`,
		sess.Token, sess.UserID, sess.ExpiresAt)
	if err != nil {
		return Session{}, err
	}
	return sess, nil
}

// UserBySession resolves a session token to its user, treating an expired
// or unknown token as "not found" rather than a distinct error, since
// callers only care whether the caller is authenticated.
func (s *Store) UserBySession(ctx context.Context, token string) (User, error) {
	return s.scanUser(ctx, s.DB.QueryRowContext(ctx, `
		SELECT u.id, u.username, `+effectiveRole+`, u.created_at
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token = ? AND s.expires_at > CURRENT_TIMESTAMP
	`, token))
}

func (s *Store) DeleteSession(ctx context.Context, token string) error {
	_, err := s.DB.ExecContext(ctx, `DELETE FROM sessions WHERE token = ?`, token)
	return err
}

// DeleteExpiredSessions is run periodically to keep the table from growing
// without bound.
func (s *Store) DeleteExpiredSessions(ctx context.Context) error {
	_, err := s.DB.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at <= CURRENT_TIMESTAMP`)
	return err
}
