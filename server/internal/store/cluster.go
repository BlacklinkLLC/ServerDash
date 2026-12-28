package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"
)

type ClusterNode struct {
	ID         string          `json:"id"`
	Name       string          `json:"name"`
	URL        string          `json:"url"`
	Role       string          `json:"role"`
	Secret     string          `json:"-"`
	LastSeen   *time.Time      `json:"lastSeen"`
	LastStatus json.RawMessage `json:"status"`
	CreatedAt  time.Time       `json:"createdAt"`
}

func hashToken(t string) string {
	sum := sha256.Sum256([]byte(t))
	return hex.EncodeToString(sum[:])
}

// CreateJoinToken stores a hash of a freshly generated join token and
// returns the plaintext once; it can't be recovered afterwards.
func (s *Store) CreateJoinToken(ctx context.Context, role string, ttl time.Duration) (string, time.Time, error) {
	tok, err := newToken()
	if err != nil {
		return "", time.Time{}, err
	}
	exp := time.Now().Add(ttl).UTC()
	_, err = s.DB.ExecContext(ctx, `INSERT INTO cluster_tokens (token_hash, role, expires_at) VALUES (?, ?, ?)`, hashToken(tok), role, exp)
	return tok, exp, err
}

// ConsumeJoinToken validates and deletes a join token in one step, so a
// token can only ever admit one node. It returns the role it grants.
func (s *Store) ConsumeJoinToken(ctx context.Context, tok string) (string, error) {
	var role string
	var exp time.Time
	h := hashToken(tok)
	err := s.DB.QueryRowContext(ctx, `SELECT role, expires_at FROM cluster_tokens WHERE token_hash = ?`, h).Scan(&role, &exp)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	if _, err := s.DB.ExecContext(ctx, `DELETE FROM cluster_tokens WHERE token_hash = ?`, h); err != nil {
		return "", err
	}
	if time.Now().After(exp) {
		return "", ErrNotFound
	}
	return role, nil
}

func (s *Store) CreateClusterNode(ctx context.Context, n ClusterNode) error {
	_, err := s.DB.ExecContext(ctx, `INSERT INTO cluster_nodes (id, name, url, role, secret) VALUES (?, ?, ?, ?, ?)`,
		n.ID, n.Name, n.URL, n.Role, n.Secret)
	return err
}

func (s *Store) ClusterNodes(ctx context.Context) ([]ClusterNode, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT id, name, url, role, secret, last_seen, last_status, created_at FROM cluster_nodes ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ClusterNode{}
	for rows.Next() {
		var n ClusterNode
		var seen sql.NullTime
		var status string
		if err := rows.Scan(&n.ID, &n.Name, &n.URL, &n.Role, &n.Secret, &seen, &status, &n.CreatedAt); err != nil {
			return nil, err
		}
		if seen.Valid {
			t := seen.Time
			n.LastSeen = &t
		}
		n.LastStatus = json.RawMessage(status)
		out = append(out, n)
	}
	return out, rows.Err()
}

func (s *Store) ClusterNode(ctx context.Context, id string) (ClusterNode, error) {
	nodes, err := s.ClusterNodes(ctx)
	if err != nil {
		return ClusterNode{}, err
	}
	for _, n := range nodes {
		if n.ID == id {
			return n, nil
		}
	}
	return ClusterNode{}, ErrNotFound
}

func (s *Store) RecordHeartbeat(ctx context.Context, id, name, url string, status []byte) error {
	_, err := s.DB.ExecContext(ctx, `UPDATE cluster_nodes SET name = ?, url = ?, last_seen = ?, last_status = ? WHERE id = ?`,
		name, url, time.Now().UTC(), string(status), id)
	return err
}

func (s *Store) UpdateClusterNode(ctx context.Context, id, name, url, role string) error {
	res, err := s.DB.ExecContext(ctx, `UPDATE cluster_nodes SET name = ?, url = ?, role = ? WHERE id = ?`, name, url, role, id)
	if err != nil {
		return err
	}
	return checkRowsAffected(res)
}

func (s *Store) DeleteClusterNode(ctx context.Context, id string) error {
	res, err := s.DB.ExecContext(ctx, `DELETE FROM cluster_nodes WHERE id = ?`, id)
	if err != nil {
		return err
	}
	return checkRowsAffected(res)
}

// ReplicatedUser carries a user's bcrypt hash (never a plaintext password)
// from a primary to its replicas.
type ReplicatedUser struct {
	Username     string `json:"username"`
	PasswordHash string `json:"passwordHash"`
	Role         string `json:"role"`
	CustomRole   string `json:"customRole,omitempty"`
	// Identities are the user's single sign-on links. nil (as opposed to
	// empty) means the primary is too old to send them.
	Identities []ReplicatedIdentity `json:"identities"`
	// TwoStep is nil from a primary too old to send it.
	TwoStep *ReplicatedTwoStep `json:"twoStep"`
}

type ReplicatedIdentity struct {
	Issuer  string `json:"issuer"`
	Subject string `json:"subject"`
	Email   string `json:"email"`
}

func (s *Store) ExportUsers(ctx context.Context) ([]ReplicatedUser, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT id, username, password_hash, role, custom_role FROM users ORDER BY username`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ReplicatedUser{}
	var ids []int64
	for rows.Next() {
		var u ReplicatedUser
		var id int64
		if err := rows.Scan(&id, &u.Username, &u.PasswordHash, &u.Role, &u.CustomRole); err != nil {
			return nil, err
		}
		u.Identities = []ReplicatedIdentity{}
		out = append(out, u)
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close() // the pool has one connection, and the next query needs it
	for i := range out {
		if out[i].TwoStep, err = s.exportTwoStep(ctx, User{ID: ids[i], Username: out[i].Username}); err != nil {
			return nil, err
		}
	}
	links, err := s.DB.QueryContext(ctx, `
		SELECT u.username, i.issuer, i.subject, i.email FROM identities i JOIN users u ON u.id = i.user_id ORDER BY i.id
	`)
	if err != nil {
		return nil, err
	}
	defer links.Close()
	byName := map[string]int{}
	for i, u := range out {
		byName[u.Username] = i
	}
	for links.Next() {
		var name string
		var i ReplicatedIdentity
		if err := links.Scan(&name, &i.Issuer, &i.Subject, &i.Email); err != nil {
			return nil, err
		}
		if n, ok := byName[name]; ok {
			out[n].Identities = append(out[n].Identities, i)
		}
	}
	return out, links.Err()
}

// ExportRoles returns the custom roles, for replicas.
func (s *Store) ExportRoles(ctx context.Context) ([]RoleInfo, error) { return s.customRoles(ctx) }

// ReplaceUsers makes this instance's users exactly match users, keyed by
// username: existing accounts keep their id (so their sessions survive a
// password-unchanged sync), new ones are added, missing ones removed.
// roles are the primary's custom roles.
func (s *Store) ReplaceUsers(ctx context.Context, users []ReplicatedUser, roles []RoleInfo) error {
	if len(users) == 0 {
		return errors.New("refusing to replicate an empty user list")
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := replaceRoles(ctx, tx, roles); err != nil {
		return err
	}
	keep := map[string]bool{}
	for _, u := range users {
		if !Role(u.Role).Original() {
			continue
		}
		keep[u.Username] = true
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO users (username, password_hash, role, custom_role) VALUES (?, ?, ?, ?)
			ON CONFLICT (username) DO UPDATE SET password_hash = excluded.password_hash, role = excluded.role, custom_role = excluded.custom_role
		`, u.Username, u.PasswordHash, u.Role, u.CustomRole); err != nil {
			return err
		}
	}
	if err := replaceIdentities(ctx, tx, users); err != nil {
		return err
	}
	for _, u := range users {
		if u.TwoStep != nil && keep[u.Username] {
			if err := s.replaceTwoStep(ctx, tx, u.Username, u.TwoStep); err != nil {
				return err
			}
		}
	}
	rows, err := tx.QueryContext(ctx, `SELECT username FROM users`)
	if err != nil {
		return err
	}
	var drop []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err == nil && !keep[name] {
			drop = append(drop, name)
		}
	}
	rows.Close()
	for _, name := range drop {
		if _, err := tx.ExecContext(ctx, `DELETE FROM users WHERE username = ?`, name); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// replaceIdentities mirrors single sign-on links. Requests still waiting on
// this server are kept unless the primary has linked them.
func replaceIdentities(ctx context.Context, tx *sql.Tx, users []ReplicatedUser) error {
	for _, u := range users {
		if u.Identities == nil || !Role(u.Role).Original() {
			continue
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM identities WHERE user_id = (SELECT id FROM users WHERE username = ?)`, u.Username); err != nil {
			return err
		}
	}
	// Second pass, so an identity can move from one user to another.
	for _, u := range users {
		if !Role(u.Role).Original() {
			continue
		}
		for _, i := range u.Identities {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO identities (issuer, subject, email, user_id) VALUES (?, ?, ?, (SELECT id FROM users WHERE username = ?))
				ON CONFLICT (issuer, subject) DO UPDATE SET user_id = excluded.user_id
			`, i.Issuer, i.Subject, i.Email, u.Username); err != nil {
				return err
			}
		}
	}
	return nil
}
