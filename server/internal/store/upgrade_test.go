package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

// A database from before devices were listed keeps everyone signed in.
func TestOlderSessionsKeepWorking(t *testing.T) {
	path, ctx := filepath.Join(t.TempDir(), "old.db"), context.Background()
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	u, err := s.CreateUser(ctx, "ana", "password1", RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`DROP TABLE sessions`, `DROP TABLE user_totp`, `DROP TABLE passkeys`, `DROP TABLE recovery_codes`,
		`CREATE TABLE sessions (token TEXT PRIMARY KEY, user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, expires_at DATETIME NOT NULL)`,
	} {
		if _, err := s.DB.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.DB.Exec(`INSERT INTO sessions (token, user_id, expires_at) VALUES ('old', ?, ?)`, u.ID, time.Now().Add(time.Hour*24)); err != nil {
		t.Fatal(err)
	}
	s.Close()
	if s, err = Open(path); err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if got, err := s.UserBySession(ctx, "old"); err != nil || got.Username != "ana" {
		t.Errorf("%+v, %v", got, err)
	}
	list, err := s.Sessions(ctx, u.ID)
	if err != nil || len(list) != 1 || !list[0].LastSeen.IsZero() || list[0].CreatedAt.IsZero() {
		t.Errorf("%+v, %v", list, err)
	}
	if two, err := s.TwoStep(ctx, u.ID); err != nil || two.On() {
		t.Errorf("%+v, %v", two, err)
	}
}
