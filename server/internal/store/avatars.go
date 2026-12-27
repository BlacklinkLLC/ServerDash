package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Where someone's profile picture came from.
const (
	AvatarUpload = "upload"
	AvatarSSO    = "sso"
	AvatarNone   = "none" // removed on purpose, so signing in doesn't bring it back
)

type Avatar struct {
	Source  string
	Type    string // the image's content type
	Data    []byte
	Version int64 // changes along with the picture, so browsers can cache it
}

// GetAvatar returns someone's picture, or ErrNotFound.
func (s *Store) GetAvatar(ctx context.Context, userID int64) (Avatar, error) {
	var a Avatar
	err := s.DB.QueryRowContext(ctx, `SELECT source, type, data, version FROM user_avatars WHERE user_id = ?`, userID).Scan(&a.Source, &a.Type, &a.Data, &a.Version)
	if errors.Is(err, sql.ErrNoRows) {
		return a, ErrNotFound
	}
	return a, err
}

// Avatars lists everyone's picture by user id, without the images.
func (s *Store) Avatars(ctx context.Context) (map[int64]Avatar, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT user_id, source, version FROM user_avatars`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]Avatar{}
	for rows.Next() {
		var id int64
		var a Avatar
		if err := rows.Scan(&id, &a.Source, &a.Version); err != nil {
			return nil, err
		}
		out[id] = a
	}
	return out, rows.Err()
}

// SetAvatar saves a picture. One from a sign-in provider never replaces
// what someone chose here themselves.
func (s *Store) SetAvatar(ctx context.Context, userID int64, a Avatar) error {
	if a.Data == nil {
		a.Data = []byte{}
	}
	_, err := s.DB.ExecContext(ctx, `
		INSERT INTO user_avatars (user_id, source, type, data, version) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (user_id) DO UPDATE SET source = excluded.source, type = excluded.type, data = excluded.data, version = excluded.version
		WHERE excluded.source <> 'sso' OR (user_avatars.source = 'sso' AND user_avatars.data <> excluded.data)
	`, userID, a.Source, a.Type, a.Data, time.Now().UnixMilli())
	return err
}

// ForgetAvatar goes back to whatever the sign-in provider has.
func (s *Store) ForgetAvatar(ctx context.Context, userID int64) error {
	_, err := s.DB.ExecContext(ctx, `DELETE FROM user_avatars WHERE user_id = ?`, userID)
	return err
}

// IdentityPicture is the picture address from the user's latest sign-in
// that had one, and who issued it. Both are empty without one.
func (s *Store) IdentityPicture(ctx context.Context, userID int64) (issuer, picture string, err error) {
	err = s.DB.QueryRowContext(ctx, `
		SELECT issuer, picture FROM identities WHERE user_id = ? AND picture <> '' ORDER BY last_seen DESC LIMIT 1
	`, userID).Scan(&issuer, &picture)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	return issuer, picture, err
}
