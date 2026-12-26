package store

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
)

// A database from before custom roles, with its CHECK on users.role.
func TestUpgradeKeepsUsersAndRoles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`CREATE TABLE users (id INTEGER PRIMARY KEY AUTOINCREMENT, username TEXT NOT NULL UNIQUE, password_hash TEXT NOT NULL,
			role TEXT NOT NULL CHECK (role IN ('admin','operator','viewer')), created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP)`,
		`INSERT INTO users (username, password_hash, role) VALUES ('ada', 'x', 'admin'), ('oli', 'x', 'operator'), ('vic', 'x', 'viewer')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	db.Close()

	ctx := context.Background()
	for range 2 { // the second start has nothing left to do
		s, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		users, err := s.ListUsers(ctx)
		if err != nil || len(users) != 3 || users[0].Role != RoleAdmin || users[1].Role != RoleOperator || users[2].Role != RoleViewer {
			t.Fatalf("after the upgrade: %+v, %v", users, err)
		}
		if err := s.SetUserRole(ctx, users[2].ID, "auditor"); err != nil {
			t.Fatal(err)
		}
		if u, _ := s.UserByID(ctx, users[2].ID); u.Role != "auditor" || !u.Can(PermAuditView) {
			t.Errorf("a new role on an old database: %+v", u)
		}
		if err := s.SetUserRole(ctx, users[2].ID, RoleViewer); err != nil {
			t.Fatal(err)
		}
		s.Close()
	}
}

func TestRoleNamesAndIDs(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	for _, c := range [][2]string{{"Night shift", "night-shift"}, {"Night-shift", "night-shift-2"}, {"Admin!", "admin-2"}, {"夜勤", "role"}} {
		if r, err := s.CreateRole(ctx, RoleInfo{Name: c[0]}); err != nil || string(r.ID) != c[1] {
			t.Errorf("%s: %q, %v", c[0], r.ID, err)
		}
	}
	for _, name := range []string{"admin", "NIGHT SHIFT"} {
		if _, err := s.CreateRole(ctx, RoleInfo{Name: name}); !errors.Is(err, ErrRoleExists) {
			t.Errorf("%s: %v", name, err)
		}
	}
	// A missing role allows nothing, rather than something.
	if u, err := s.CreateUser(ctx, "ana", "password1", "gone"); err != nil || len(u.Permissions) != 0 {
		t.Errorf("%+v, %v", u, err)
	}
}
