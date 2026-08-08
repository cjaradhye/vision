package storage

import (
	"database/sql"
	"fmt"
	"time"
)

// migration is one forward-only, idempotent schema change applied inside its
// own transaction.
type migration struct {
	version int
	name    string
	sql     string
}

// migrations holds the full Vision metadata schema, applied in order. Later
// phases add behavior on top of these tables; they do not need further
// schema migrations for the entities already defined in data-model.md.
var migrations = []migration{
	{
		version: 1,
		name:    "initial_schema",
		sql: `
CREATE TABLE repositories (
	repository_id  TEXT PRIMARY KEY,
	root_path      TEXT NOT NULL UNIQUE,
	git_dir        TEXT NOT NULL,
	created_at     TEXT NOT NULL,
	schema_version INTEGER NOT NULL
);

CREATE TABLE tasks (
	task_id       TEXT PRIMARY KEY,
	repository_id TEXT NOT NULL REFERENCES repositories(repository_id),
	title         TEXT NOT NULL CHECK (length(title) > 0),
	state         TEXT NOT NULL CHECK (state IN ('active', 'stopped')),
	started_at    TEXT NOT NULL,
	stopped_at    TEXT
);

-- At most one active task per repository.
CREATE UNIQUE INDEX idx_tasks_one_active_per_repository
	ON tasks(repository_id)
	WHERE state = 'active';

CREATE TABLE blobs (
	digest     TEXT PRIMARY KEY,
	media_type TEXT NOT NULL,
	byte_count INTEGER NOT NULL CHECK (byte_count >= 0),
	created_at TEXT NOT NULL,
	path       TEXT NOT NULL
);

-- task_id is nullable: vision run never blocks command execution on
-- task-boundary enforcement (Safe Failure), so a session started with no
-- active task is still recorded, just left uncorrelated with any task.
CREATE TABLE sessions (
	session_id      TEXT PRIMARY KEY,
	task_id         TEXT REFERENCES tasks(task_id),
	command         TEXT NOT NULL,
	started_at      TEXT NOT NULL,
	ended_at        TEXT,
	exit_code       INTEGER,
	terminal_size   TEXT,
	pty_blob_digest TEXT REFERENCES blobs(digest)
);

CREATE TABLE events (
	event_id      TEXT PRIMARY KEY,
	repository_id TEXT NOT NULL REFERENCES repositories(repository_id),
	task_id       TEXT REFERENCES tasks(task_id),
	session_id    TEXT REFERENCES sessions(session_id),
	timestamp     TEXT NOT NULL,
	sequence      INTEGER NOT NULL,
	actor         TEXT NOT NULL CHECK (actor IN ('vision', 'claude', 'human', 'system', 'unknown')),
	event_type    TEXT NOT NULL,
	status        TEXT NOT NULL CHECK (status IN ('started', 'completed', 'failed', 'observed', 'unknown')),
	payload_json  TEXT NOT NULL,
	blob_digest   TEXT REFERENCES blobs(digest)
);

-- sequence is strictly increasing and unique within a repository.
CREATE UNIQUE INDEX idx_events_repository_sequence ON events(repository_id, sequence);
CREATE INDEX idx_events_task_sequence ON events(task_id, sequence);
CREATE INDEX idx_events_session_sequence ON events(session_id, sequence);
CREATE INDEX idx_events_type_timestamp ON events(event_type, timestamp);
-- Deterministic read ordering per the event contract: timestamp ASC,
-- sequence ASC, event_id ASC.
CREATE INDEX idx_events_order ON events(timestamp, sequence, event_id);

CREATE TABLE workspace_snapshots (
	snapshot_id      TEXT PRIMARY KEY,
	task_id          TEXT REFERENCES tasks(task_id),
	session_id       TEXT REFERENCES sessions(session_id),
	captured_at      TEXT NOT NULL,
	tree_digest      TEXT NOT NULL,
	diff_blob_digest TEXT REFERENCES blobs(digest)
);

CREATE TABLE file_changes (
	change_id     TEXT PRIMARY KEY,
	snapshot_id   TEXT NOT NULL REFERENCES workspace_snapshots(snapshot_id),
	path          TEXT NOT NULL,
	change_type   TEXT NOT NULL CHECK (change_type IN ('created', 'modified', 'deleted', 'unchanged')),
	attribution   TEXT NOT NULL CHECK (attribution IN ('session-associated', 'unattributed')),
	before_digest TEXT REFERENCES blobs(digest),
	after_digest  TEXT REFERENCES blobs(digest)
);

CREATE TABLE commit_links (
	link_id       TEXT PRIMARY KEY,
	repository_id TEXT NOT NULL REFERENCES repositories(repository_id),
	task_id       TEXT REFERENCES tasks(task_id),
	commit_sha    TEXT NOT NULL,
	branch        TEXT NOT NULL,
	committed_at  TEXT NOT NULL,
	linked_at     TEXT NOT NULL
);

CREATE INDEX idx_commit_links_commit_sha ON commit_links(commit_sha);
`,
	},
}

// Migrate applies every pending migration, in order, each inside its own
// transaction. It is safe to call repeatedly: migrations already recorded
// in schema_migrations are skipped, so re-running against an
// already-migrated database is a no-op.
func Migrate(db *sql.DB) error {
	if _, err := db.Exec(`
CREATE TABLE IF NOT EXISTS schema_migrations (
	version    INTEGER PRIMARY KEY,
	name       TEXT NOT NULL,
	applied_at TEXT NOT NULL
);`); err != nil {
		return fmt.Errorf("storage: create schema_migrations table: %w", err)
	}

	applied, err := appliedVersions(db)
	if err != nil {
		return err
	}

	for _, m := range migrations {
		if applied[m.version] {
			continue
		}
		if err := applyMigration(db, m); err != nil {
			return err
		}
	}

	return nil
}

func appliedVersions(db *sql.DB) (map[int]bool, error) {
	rows, err := db.Query(`SELECT version FROM schema_migrations`)
	if err != nil {
		return nil, fmt.Errorf("storage: read schema_migrations: %w", err)
	}
	defer rows.Close()

	applied := make(map[int]bool)
	for rows.Next() {
		var v int
		if err := rows.Scan(&v); err != nil {
			return nil, fmt.Errorf("storage: scan schema_migrations: %w", err)
		}
		applied[v] = true
	}
	return applied, rows.Err()
}

func applyMigration(db *sql.DB, m migration) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("storage: begin migration %d (%s): %w", m.version, m.name, err)
	}
	defer tx.Rollback()

	if _, err := tx.Exec(m.sql); err != nil {
		return fmt.Errorf("storage: apply migration %d (%s): %w", m.version, m.name, err)
	}

	if _, err := tx.Exec(
		`INSERT INTO schema_migrations (version, name, applied_at) VALUES (?, ?, ?)`,
		m.version, m.name, time.Now().UTC().Format(time.RFC3339Nano),
	); err != nil {
		return fmt.Errorf("storage: record migration %d (%s): %w", m.version, m.name, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("storage: commit migration %d (%s): %w", m.version, m.name, err)
	}
	return nil
}

// SchemaVersion returns the highest applied migration version, or 0 if no
// migrations have been applied.
func SchemaVersion(db *sql.DB) (int, error) {
	var version sql.NullInt64
	err := db.QueryRow(`SELECT MAX(version) FROM schema_migrations`).Scan(&version)
	if err != nil {
		return 0, fmt.Errorf("storage: read schema version: %w", err)
	}
	return int(version.Int64), nil
}
