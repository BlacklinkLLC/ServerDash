package store

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"serverdash/internal/secrets"
	"serverdash/internal/twostep"
)

// SetSecrets gives the store the key for what it keeps encrypted.
func (s *Store) SetSecrets(b *secrets.Box) { s.box = b }

var ErrNoSecrets = errors.New("this server's secret.key file can't be used, so authenticator apps are unavailable; the ServerDash log has the reason")

// Passkey is one of someone's passkeys.
type Passkey struct {
	twostep.Passkey
	Name     string
	Created  time.Time
	LastUsed time.Time // zero if never
}

// TwoStep is what someone can use for the second step.
type TwoStep struct {
	App      bool
	Passkeys []Passkey
	Recovery int // unused recovery codes
}

func (t TwoStep) On() bool { return t.App || len(t.Passkeys) > 0 }

func (s *Store) TwoStep(ctx context.Context, userID int64) (TwoStep, error) {
	var t TwoStep
	err := s.DB.QueryRowContext(ctx, `
		SELECT EXISTS (SELECT 1 FROM user_totp WHERE user_id = ?1), (SELECT COUNT(*) FROM recovery_codes WHERE user_id = ?1)
	`, userID).Scan(&t.App, &t.Recovery)
	if err != nil {
		return t, err
	}
	rows, err := s.DB.QueryContext(ctx, `
		SELECT id, public_key, host, sign_count, name, created_at, last_used FROM passkeys WHERE user_id = ? ORDER BY created_at, id
	`, userID)
	if err != nil {
		return t, err
	}
	defer rows.Close()
	for rows.Next() {
		var p Passkey
		var created, used int64
		if err := rows.Scan(&p.ID, &p.PublicKey, &p.Host, &p.Count, &p.Name, &created, &used); err != nil {
			return t, err
		}
		p.Created = time.Unix(created, 0)
		if used > 0 {
			p.LastUsed = time.Unix(used, 0)
		}
		t.Passkeys = append(t.Passkeys, p)
	}
	return t, rows.Err()
}

// TwoStepUsers returns the IDs of everyone who has it on.
func (s *Store) TwoStepUsers(ctx context.Context) (map[int64]bool, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT user_id FROM user_totp UNION SELECT user_id FROM passkeys`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]bool{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

func totpName(username string) string { return "totp:" + username }

// SetApp turns the authenticator app on. step is the code's that was just
// used to confirm it, so that it can't be used again to sign in.
func (s *Store) SetApp(ctx context.Context, u User, secret string, step int64) error {
	if s.box == nil {
		return ErrNoSecrets
	}
	sealed, err := s.box.Seal(totpName(u.Username), secret)
	if err != nil {
		return err
	}
	_, err = s.DB.ExecContext(ctx, `
		INSERT INTO user_totp (user_id, secret, last_step) VALUES (?, ?, ?)
		ON CONFLICT (user_id) DO UPDATE SET secret = excluded.secret, last_step = excluded.last_step
	`, u.ID, sealed, step)
	return err
}

// UseAppCode checks a code and makes sure it works only once.
func (s *Store) UseAppCode(ctx context.Context, u User, code string) (bool, error) {
	var sealed string
	err := s.DB.QueryRowContext(ctx, `SELECT secret FROM user_totp WHERE user_id = ?`, u.ID).Scan(&sealed)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	if s.box == nil {
		return false, ErrNoSecrets
	}
	secret, err := s.box.Open(totpName(u.Username), sealed)
	if err != nil {
		return false, fmt.Errorf("the authenticator app can't be checked (%w); use a passkey or a recovery code", err)
	}
	step, ok := twostep.CheckCode(secret, code, time.Now())
	if !ok {
		return false, nil
	}
	return s.changed(ctx, `UPDATE user_totp SET last_step = ?2 WHERE user_id = ?1 AND last_step < ?2`, u.ID, step)
}

func (s *Store) changed(ctx context.Context, query string, args ...any) (bool, error) {
	res, err := s.DB.ExecContext(ctx, query, args...)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// UseRecoveryCode checks one and uses it up.
func (s *Store) UseRecoveryCode(ctx context.Context, userID int64, code string) (bool, error) {
	return s.changed(ctx, `DELETE FROM recovery_codes WHERE user_id = ? AND hash = ?`, userID, twostep.HashRecoveryCode(code))
}

// ReplaceRecoveryCodes makes new codes; the old ones stop working. They can
// only be shown now.
func (s *Store) ReplaceRecoveryCodes(ctx context.Context, userID int64) ([]string, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM recovery_codes WHERE user_id = ?`, userID); err != nil {
		return nil, err
	}
	codes := twostep.NewRecoveryCodes()
	for _, c := range codes {
		if _, err := tx.ExecContext(ctx, `INSERT INTO recovery_codes (user_id, hash) VALUES (?, ?)`, userID, twostep.HashRecoveryCode(c)); err != nil {
			return nil, err
		}
	}
	return codes, tx.Commit()
}

const maxPasskeys = 20

func (s *Store) AddPasskey(ctx context.Context, userID int64, p twostep.Passkey, name string) error {
	ok, err := s.changed(ctx, `
		INSERT INTO passkeys (id, user_id, name, public_key, host, sign_count, created_at)
		SELECT ?1, ?2, ?3, ?4, ?5, ?6, ?7 WHERE (SELECT COUNT(*) FROM passkeys WHERE user_id = ?2) < ?8
		ON CONFLICT (id) DO NOTHING
	`, p.ID, userID, name, p.PublicKey, p.Host, p.Count, time.Now().Unix(), maxPasskeys)
	if err == nil && !ok {
		err = ErrConflict
	}
	return err
}

// UsedPasskey saves the count, unless someone else got there first with the
// same one.
func (s *Store) UsedPasskey(ctx context.Context, id string, was, count uint32) (bool, error) {
	return s.changed(ctx, `UPDATE passkeys SET sign_count = ?, last_used = ? WHERE id = ? AND sign_count = ?`, count, time.Now().Unix(), id, was)
}

// RemoveApp and RemovePasskey also throw the recovery codes away when that
// was the last way: there's nothing left to recover.
func (s *Store) RemoveApp(ctx context.Context, userID int64) error {
	return s.removeStep(ctx, userID, `DELETE FROM user_totp WHERE user_id = ?`, userID)
}

func (s *Store) RemovePasskey(ctx context.Context, userID int64, id string) error {
	return s.removeStep(ctx, userID, `DELETE FROM passkeys WHERE user_id = ? AND id = ?`, userID, id)
}

const unusedRecovery = `
	DELETE FROM recovery_codes WHERE user_id = ?1
	AND NOT EXISTS (SELECT 1 FROM user_totp WHERE user_id = ?1) AND NOT EXISTS (SELECT 1 FROM passkeys WHERE user_id = ?1)`

func (s *Store) removeStep(ctx context.Context, userID int64, query string, args ...any) error {
	ok, err := s.changed(ctx, query, args...)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	_, err = s.DB.ExecContext(ctx, unusedRecovery, userID)
	return err
}

// RemoveTwoStep turns all of it off, for someone who lost everything.
func (s *Store) RemoveTwoStep(ctx context.Context, userID int64) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := clearTwoStep(ctx, tx, userID); err != nil {
		return err
	}
	return tx.Commit()
}

func clearTwoStep(ctx context.Context, tx *sql.Tx, userID int64) error {
	for _, table := range []string{"user_totp", "passkeys", "recovery_codes"} {
		if _, err := tx.ExecContext(ctx, `DELETE FROM `+table+` WHERE user_id = ?`, userID); err != nil {
			return err
		}
	}
	return nil
}

// --- Replicas ---

// ReplicatedTwoStep lets a replica ask for the same second step. Without it,
// a stolen password would be enough there.
type ReplicatedTwoStep struct {
	App bool `json:"app"`
	// AppSecret is empty if this server can't read it. The replica then
	// still asks for a second step, and takes the other ways.
	AppSecret string              `json:"appSecret,omitempty"`
	Passkeys  []ReplicatedPasskey `json:"passkeys,omitempty"`
	Recovery  []string            `json:"recovery,omitempty"` // hashes
}

type ReplicatedPasskey struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	PublicKey string `json:"publicKey"`
	Host      string `json:"host"`
}

func (s *Store) exportTwoStep(ctx context.Context, u User) (*ReplicatedTwoStep, error) {
	t, err := s.TwoStep(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	out := &ReplicatedTwoStep{App: t.App}
	if t.App && s.box != nil {
		var sealed string
		if err := s.DB.QueryRowContext(ctx, `SELECT secret FROM user_totp WHERE user_id = ?`, u.ID).Scan(&sealed); err != nil {
			return nil, err
		}
		out.AppSecret, _ = s.box.Open(totpName(u.Username), sealed)
	}
	for _, p := range t.Passkeys {
		out.Passkeys = append(out.Passkeys, ReplicatedPasskey{p.ID, p.Name, base64.StdEncoding.EncodeToString(p.PublicKey), p.Host})
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT hash FROM recovery_codes WHERE user_id = ? ORDER BY hash`, u.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var h string
		if err := rows.Scan(&h); err != nil {
			return nil, err
		}
		out.Recovery = append(out.Recovery, h)
	}
	return out, rows.Err()
}

func (s *Store) replaceTwoStep(ctx context.Context, tx *sql.Tx, username string, t *ReplicatedTwoStep) error {
	var id, lastStep int64
	if err := tx.QueryRowContext(ctx, `
		SELECT u.id, COALESCE(t.last_step, 0) FROM users u LEFT JOIN user_totp t ON t.user_id = u.id WHERE u.username = ?
	`, username).Scan(&id, &lastStep); err != nil {
		return err
	}
	counts := map[string]uint32{} // this server's own
	rows, err := tx.QueryContext(ctx, `SELECT id, sign_count FROM passkeys WHERE user_id = ?`, id)
	if err != nil {
		return err
	}
	for rows.Next() {
		var key string
		var n uint32
		if err := rows.Scan(&key, &n); err == nil {
			counts[key] = n
		}
	}
	rows.Close()
	if err := clearTwoStep(ctx, tx, id); err != nil {
		return err
	}
	if t.App {
		sealed := "" // can't be opened, so no code is right
		if t.AppSecret != "" && s.box != nil {
			if sealed, err = s.box.Seal(totpName(username), t.AppSecret); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO user_totp (user_id, secret, last_step) VALUES (?, ?, ?)`, id, sealed, lastStep); err != nil {
			return err
		}
	}
	for _, p := range t.Passkeys {
		key, err := base64.StdEncoding.DecodeString(p.PublicKey)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT OR REPLACE INTO passkeys (id, user_id, name, public_key, host, sign_count, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)
		`, p.ID, id, p.Name, key, p.Host, counts[p.ID], time.Now().Unix()); err != nil {
			return err
		}
	}
	for _, h := range t.Recovery {
		if _, err := tx.ExecContext(ctx, `INSERT INTO recovery_codes (user_id, hash) VALUES (?, ?)`, id, h); err != nil {
			return err
		}
	}
	return nil
}
