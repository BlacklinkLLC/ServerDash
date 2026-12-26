package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// RoleInfo is a role with what it allows.
type RoleInfo struct {
	ID          Role          `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	BuiltIn     bool          `json:"builtIn"`
	Permissions PermissionSet `json:"permissions"`
}

var (
	ErrRoleInUse  = errors.New("people still have this role; give them another one first")
	ErrLastAdmin  = errors.New("this is the last admin; make someone else an admin first")
	ErrRoleExists = errors.New("a role with that name already exists")
)

// users.role only accepts the original three roles. Any other is stored in
// users.custom_role, with "viewer" in users.role: that needs no rebuild of
// the table, and a server or replica on an older version, which doesn't know
// custom_role, treats those people as viewers instead of failing.
const effectiveRole = `COALESCE(NULLIF(u.custom_role, ''), u.role)`

func (r Role) columns() (role, custom string) {
	if r == RoleAdmin || r == RoleOperator || r == RoleViewer {
		return string(r), ""
	}
	return string(RoleViewer), string(r)
}

func builtInRole(id Role) (RoleInfo, bool) {
	for _, r := range builtInRoles {
		if r.ID == id {
			return r, true
		}
	}
	return RoleInfo{}, false
}

// GetRole returns a built-in or custom role, or ErrNotFound.
func (s *Store) GetRole(ctx context.Context, id Role) (RoleInfo, error) {
	if r, ok := builtInRole(id); ok {
		return r, nil
	}
	return scanRole(s.DB.QueryRowContext(ctx, `SELECT id, name, description, permissions FROM roles WHERE id = ?`, string(id)))
}

func scanRole(row interface{ Scan(...any) error }) (RoleInfo, error) {
	var r RoleInfo
	var raw string
	err := row.Scan(&r.ID, &r.Name, &r.Description, &raw)
	if errors.Is(err, sql.ErrNoRows) {
		return r, ErrNotFound
	} else if err != nil {
		return r, err
	}
	var list []Permission
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		return r, fmt.Errorf("role %s: %w", r.ID, err)
	}
	r.Permissions = KnownPermissions(list)
	return r, nil
}

func (s *Store) customRoles(ctx context.Context) ([]RoleInfo, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT id, name, description, permissions FROM roles ORDER BY name COLLATE NOCASE, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RoleInfo{}
	for rows.Next() {
		r, err := scanRole(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// ListRoles returns the built-in roles, then the custom ones by name.
func (s *Store) ListRoles(ctx context.Context) ([]RoleInfo, error) {
	custom, err := s.customRoles(ctx)
	return append(append([]RoleInfo{}, builtInRoles...), custom...), err
}

var notSlug = regexp.MustCompile(`[^a-z0-9]+`)

func (s *Store) CreateRole(ctx context.Context, r RoleInfo) (RoleInfo, error) {
	if err := s.roleNameFree(ctx, r); err != nil {
		return r, err
	}
	base := strings.Trim(notSlug.ReplaceAllString(strings.ToLower(r.Name), "-"), "-")
	if base == "" {
		base = "role"
	}
	r.ID = Role(base)
	for n := 2; ; n++ {
		if _, err := s.GetRole(ctx, r.ID); errors.Is(err, ErrNotFound) {
			break
		} else if err != nil {
			return r, err
		}
		r.ID = Role(fmt.Sprintf("%s-%d", base, n))
	}
	raw, _ := json.Marshal(r.Permissions)
	_, err := s.DB.ExecContext(ctx, `INSERT INTO roles (id, name, description, permissions) VALUES (?, ?, ?, ?)`, string(r.ID), r.Name, r.Description, string(raw))
	return r, err
}

func (s *Store) UpdateRole(ctx context.Context, r RoleInfo) error {
	if err := s.roleNameFree(ctx, r); err != nil {
		return err
	}
	raw, _ := json.Marshal(r.Permissions)
	res, err := s.DB.ExecContext(ctx, `UPDATE roles SET name = ?, description = ?, permissions = ? WHERE id = ?`, r.Name, r.Description, string(raw), string(r.ID))
	if err != nil {
		return err
	}
	return checkRowsAffected(res)
}

func (s *Store) roleNameFree(ctx context.Context, r RoleInfo) error {
	all, err := s.ListRoles(ctx)
	for _, other := range all {
		if other.ID != r.ID && strings.EqualFold(other.Name, r.Name) {
			return ErrRoleExists
		}
	}
	return err
}

// DeleteRole removes a custom role nobody has.
func (s *Store) DeleteRole(ctx context.Context, id Role) error {
	res, err := s.DB.ExecContext(ctx, `DELETE FROM roles WHERE id = ? AND NOT EXISTS (SELECT 1 FROM users WHERE custom_role = ?)`, string(id), string(id))
	if err != nil {
		return err
	}
	if err := checkRowsAffected(res); err != nil {
		if _, gerr := s.GetRole(ctx, id); gerr == nil {
			return ErrRoleInUse
		}
		return err
	}
	return nil
}

// withPermissions fills in what the user's role allows right now. A role
// that no longer exists allows nothing.
func (s *Store) withPermissions(ctx context.Context, u User) (User, error) {
	r, err := s.GetRole(ctx, u.Role)
	if errors.Is(err, ErrNotFound) {
		u.RoleName, u.Permissions = string(u.Role), PermissionSet{}
		return u, nil
	}
	u.RoleName, u.Permissions = r.Name, r.Permissions
	return u, err
}

// replaceRoles mirrors a primary's custom roles.
func replaceRoles(ctx context.Context, tx *sql.Tx, roles []RoleInfo) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM roles`); err != nil {
		return err
	}
	for _, r := range roles {
		raw, _ := json.Marshal(r.Permissions)
		if _, err := tx.ExecContext(ctx, `INSERT INTO roles (id, name, description, permissions) VALUES (?, ?, ?, ?)`, string(r.ID), r.Name, r.Description, string(raw)); err != nil {
			return err
		}
	}
	return nil
}
