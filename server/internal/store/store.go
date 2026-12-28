// Package store is ServerDash's persistence layer: users, sessions,
// nicknames, automation rules, and scripts, all in a single embedded
// SQLite database file.
package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"

	"serverdash/internal/secrets"
)

type Store struct {
	DB  *sql.DB
	box *secrets.Box // nil if there's no key; see SetSecrets
}

const schema = `
CREATE TABLE IF NOT EXISTS users (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	username      TEXT UNIQUE NOT NULL,
	password_hash TEXT NOT NULL,
	role          TEXT NOT NULL CHECK(role IN ('admin','operator','viewer')),
	created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS sessions (
	token      TEXT PRIMARY KEY,
	user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	expires_at DATETIME NOT NULL
);

-- Two-step sign-in. The secret is encrypted, and last_step stops a code from
-- being used twice. Recovery codes are only kept as hashes.
CREATE TABLE IF NOT EXISTS user_totp (
	user_id   INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
	secret    TEXT NOT NULL,
	last_step INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS passkeys (
	id         TEXT PRIMARY KEY,
	user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	name       TEXT NOT NULL,
	public_key BLOB NOT NULL,
	host       TEXT NOT NULL,
	sign_count INTEGER NOT NULL DEFAULT 0,
	created_at INTEGER NOT NULL,
	last_used  INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS recovery_codes (
	user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	hash    TEXT NOT NULL,
	PRIMARY KEY (user_id, hash)
);

-- Roles made by an admin. permissions is a JSON list.
CREATE TABLE IF NOT EXISTS roles (
	id          TEXT PRIMARY KEY,
	name        TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	permissions TEXT NOT NULL
);

-- Single sign-on users. user_id is NULL while they wait for approval.
CREATE TABLE IF NOT EXISTS identities (
	id             INTEGER PRIMARY KEY AUTOINCREMENT,
	issuer         TEXT NOT NULL,
	subject        TEXT NOT NULL,
	user_id        INTEGER REFERENCES users(id) ON DELETE CASCADE,
	email          TEXT NOT NULL DEFAULT '',
	email_verified INTEGER NOT NULL DEFAULT 0,
	name           TEXT NOT NULL DEFAULT '',
	last_seen      INTEGER NOT NULL DEFAULT 0,
	UNIQUE (issuer, subject)
);

-- Profile pictures. source is upload, sso, or none when it was removed.
CREATE TABLE IF NOT EXISTS user_avatars (
	user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
	source  TEXT NOT NULL,
	type    TEXT NOT NULL,
	data    BLOB NOT NULL,
	version INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS nicknames (
	runtime      TEXT NOT NULL,
	resource_key TEXT NOT NULL,
	nickname     TEXT NOT NULL,
	updated_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	PRIMARY KEY (runtime, resource_key)
);

CREATE TABLE IF NOT EXISTS automation_rules (
	id         TEXT PRIMARY KEY,
	enabled    INTEGER NOT NULL DEFAULT 0,
	config     TEXT NOT NULL DEFAULT '{}',
	schedule   TEXT,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS scripts (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	name       TEXT NOT NULL,
	content    TEXT NOT NULL,
	schedule   TEXT,
	enabled    INTEGER NOT NULL DEFAULT 1,
	created_by INTEGER REFERENCES users(id) ON DELETE SET NULL,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS script_runs (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	script_id   INTEGER NOT NULL REFERENCES scripts(id) ON DELETE CASCADE,
	started_at  DATETIME NOT NULL,
	finished_at DATETIME,
	exit_code   INTEGER,
	output      TEXT NOT NULL DEFAULT '',
	triggered_by TEXT NOT NULL DEFAULT 'manual'
);

CREATE TABLE IF NOT EXISTS settings (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS user_preferences (
	user_id     INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
	data        TEXT NOT NULL DEFAULT '{}',
	updated_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS managed_containers (
	id          TEXT PRIMARY KEY,
	name        TEXT NOT NULL,
	data        TEXT NOT NULL,
	updated_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS workflows (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	name         TEXT NOT NULL,
	trigger_time TEXT NOT NULL,             -- "HH:MM", 24-hour
	trigger_tz   TEXT NOT NULL DEFAULT 'UTC', -- IANA zone, e.g. America/Chicago
	blocks       TEXT NOT NULL,             -- JSON array of block objects, run in order
	enabled      INTEGER NOT NULL DEFAULT 1,
	created_by   INTEGER REFERENCES users(id) ON DELETE SET NULL,
	created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Cluster (primary side): nodes that joined this instance, and the
-- single-use tokens that let them join.
CREATE TABLE IF NOT EXISTS cluster_nodes (
	id          TEXT PRIMARY KEY,
	name        TEXT NOT NULL,
	url         TEXT NOT NULL DEFAULT '',
	role        TEXT NOT NULL CHECK(role IN ('node','replica')),
	secret      TEXT NOT NULL,
	last_seen   DATETIME,
	last_status TEXT NOT NULL DEFAULT '{}',
	created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS cluster_tokens (
	token_hash TEXT PRIMARY KEY,
	role       TEXT NOT NULL CHECK(role IN ('node','replica')),
	expires_at DATETIME NOT NULL,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS workflow_runs (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	workflow_id  INTEGER NOT NULL REFERENCES workflows(id) ON DELETE CASCADE,
	started_at   DATETIME NOT NULL,
	finished_at  DATETIME,
	success      INTEGER,
	log          TEXT NOT NULL DEFAULT '',
	triggered_by TEXT NOT NULL DEFAULT 'manual'
);

-- Metrics history. "at" is Unix seconds; disks is JSON, mountpoint to
-- percent used. Hourly rows are averages stamped with the hour's start.
CREATE TABLE IF NOT EXISTS metrics_detailed (
	at         INTEGER PRIMARY KEY,
	cpu        REAL NOT NULL,
	mem        REAL NOT NULL,
	load1      REAL NOT NULL,
	rx         REAL NOT NULL,
	tx         REAL NOT NULL,
	disk_read  REAL NOT NULL,
	disk_write REAL NOT NULL,
	disks      TEXT NOT NULL DEFAULT '{}'
);

CREATE TABLE IF NOT EXISTS metrics_hourly (
	at         INTEGER PRIMARY KEY,
	cpu        REAL NOT NULL,
	mem        REAL NOT NULL,
	load1      REAL NOT NULL,
	rx         REAL NOT NULL,
	tx         REAL NOT NULL,
	disk_read  REAL NOT NULL,
	disk_write REAL NOT NULL,
	disks      TEXT NOT NULL DEFAULT '{}'
);

-- Alerts: current problems (and recent ones still in cooldown), and emails
-- waiting to be delivered. Times are Unix seconds, 0 for none.
CREATE TABLE IF NOT EXISTS alerts (
	key          TEXT PRIMARY KEY,
	title        TEXT NOT NULL,
	since        INTEGER NOT NULL,
	active       INTEGER NOT NULL,
	clear_since  INTEGER NOT NULL DEFAULT 0,
	notified     INTEGER NOT NULL DEFAULT 0,
	last_emailed INTEGER NOT NULL DEFAULT 0
);

-- Audit log. The triggers make it append-only for everything that goes
-- through this database, bugs included; only entries old enough for the
-- shortest allowed retention (30 days) can be removed.
CREATE TABLE IF NOT EXISTS audit_log (
	id     INTEGER PRIMARY KEY AUTOINCREMENT,
	at     INTEGER NOT NULL,
	user   TEXT NOT NULL DEFAULT '',
	role   TEXT NOT NULL DEFAULT '',
	action TEXT NOT NULL,
	target TEXT NOT NULL DEFAULT '',
	result TEXT NOT NULL,
	ip     TEXT NOT NULL DEFAULT '',
	detail TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS audit_log_at ON audit_log (at);
CREATE TRIGGER IF NOT EXISTS audit_log_no_update BEFORE UPDATE ON audit_log
BEGIN SELECT RAISE(ABORT, 'the audit log cannot be changed'); END;
CREATE TRIGGER IF NOT EXISTS audit_log_no_delete BEFORE DELETE ON audit_log
WHEN OLD.at > CAST(strftime('%s', 'now') AS INTEGER) - 29 * 86400
BEGIN SELECT RAISE(ABORT, 'recent audit log entries cannot be deleted'); END;

CREATE TABLE IF NOT EXISTS email_queue (
	id         TEXT PRIMARY KEY,
	subject    TEXT NOT NULL,
	body       TEXT NOT NULL,
	created_at INTEGER NOT NULL,
	attempts   INTEGER NOT NULL DEFAULT 0,
	next_try   INTEGER NOT NULL DEFAULT 0,
	last_error TEXT NOT NULL DEFAULT ''
);
`

// Open creates (if needed) and migrates the SQLite database at path.
func Open(path string) (*Store, error) {
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create data directory %s: %w", dir, err)
		}
	}

	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	// SQLite only supports one writer at a time; a single connection avoids
	// SQLITE_BUSY errors from concurrent writers within this process.
	db.SetMaxOpenConns(1)

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate schema: %w", err)
	}
	if err := addColumns(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate schema: %w", err)
	}

	return &Store{DB: db}, nil
}

// columnMigrations add columns to tables that existed before the column
// did. CREATE TABLE IF NOT EXISTS won't touch an existing table, so new
// columns on old databases arrive here instead; each is idempotent.
var columnMigrations = []struct{ table, column, ddl string }{
	// JSON: the workflow's trigger (schedule or event) and on-failure alert.
	// Empty means the legacy daily trigger_time/trigger_tz.
	{"workflows", "options", `ALTER TABLE workflows ADD COLUMN options TEXT NOT NULL DEFAULT ''`},
	// A role other than the original three; see effectiveRole.
	{"users", "custom_role", `ALTER TABLE users ADD COLUMN custom_role TEXT NOT NULL DEFAULT ''`},
	// Where someone is signed in. last_seen is Unix seconds.
	{"sessions", "last_seen", `ALTER TABLE sessions ADD COLUMN last_seen INTEGER NOT NULL DEFAULT 0`},
	{"sessions", "ip", `ALTER TABLE sessions ADD COLUMN ip TEXT NOT NULL DEFAULT ''`},
	{"sessions", "agent", `ALTER TABLE sessions ADD COLUMN agent TEXT NOT NULL DEFAULT ''`},
	{"sessions", "via", `ALTER TABLE sessions ADD COLUMN via TEXT NOT NULL DEFAULT ''`},
	// The address of the profile picture at the provider.
	{"identities", "picture", `ALTER TABLE identities ADD COLUMN picture TEXT NOT NULL DEFAULT ''`},
}

func addColumns(db *sql.DB) error {
	for _, m := range columnMigrations {
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = ?`, m.table, m.column).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			if _, err := db.Exec(m.ddl); err != nil {
				return fmt.Errorf("add %s.%s: %w", m.table, m.column, err)
			}
		}
	}
	return nil
}

func (s *Store) Close() error {
	return s.DB.Close()
}
