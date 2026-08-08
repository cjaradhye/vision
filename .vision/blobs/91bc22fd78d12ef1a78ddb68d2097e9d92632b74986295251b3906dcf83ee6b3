package storage

import (
	"path/filepath"
	"testing"
)

func TestMigrate_CreatesAllTables(t *testing.T) {
	dir := t.TempDir()
	sqlDB, err := Open(filepath.Join(dir, "vision.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer sqlDB.Close()

	if err := Migrate(sqlDB); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	wantTables := []string{
		"repositories", "tasks", "sessions", "blobs", "events",
		"workspace_snapshots", "file_changes", "commit_links", "schema_migrations",
	}
	for _, table := range wantTables {
		var name string
		err := sqlDB.QueryRow(
			`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, table,
		).Scan(&name)
		if err != nil {
			t.Errorf("table %q missing: %v", table, err)
		}
	}

	wantIndexes := []string{
		"idx_tasks_one_active_per_repository",
		"idx_events_repository_sequence",
		"idx_events_task_sequence",
		"idx_events_session_sequence",
		"idx_events_type_timestamp",
		"idx_commit_links_commit_sha",
	}
	for _, idx := range wantIndexes {
		var name string
		err := sqlDB.QueryRow(
			`SELECT name FROM sqlite_master WHERE type = 'index' AND name = ?`, idx,
		).Scan(&name)
		if err != nil {
			t.Errorf("index %q missing: %v", idx, err)
		}
	}

	version, err := SchemaVersion(sqlDB)
	if err != nil {
		t.Fatalf("SchemaVersion: %v", err)
	}
	if version != len(migrations) {
		t.Errorf("SchemaVersion = %d, want %d", version, len(migrations))
	}
}

func TestMigrate_IsIdempotent(t *testing.T) {
	dir := t.TempDir()
	sqlDB, err := Open(filepath.Join(dir, "vision.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer sqlDB.Close()

	if err := Migrate(sqlDB); err != nil {
		t.Fatalf("first Migrate: %v", err)
	}
	if err := Migrate(sqlDB); err != nil {
		t.Fatalf("second Migrate: %v", err)
	}

	var count int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&count); err != nil {
		t.Fatalf("count schema_migrations: %v", err)
	}
	if count != len(migrations) {
		t.Errorf("schema_migrations row count = %d, want %d (re-applying must not duplicate)", count, len(migrations))
	}
}
