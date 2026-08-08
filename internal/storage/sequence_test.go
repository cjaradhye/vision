package storage

import (
	"path/filepath"
	"testing"
	"time"
)

func TestNextSequence_MonotonicAndUnique(t *testing.T) {
	dir := t.TempDir()
	db, err := Open(filepath.Join(dir, "vision.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()
	if err := Migrate(db); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	repoID := NewID("repo")
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := db.Exec(
		`INSERT INTO repositories (repository_id, root_path, git_dir, created_at, schema_version) VALUES (?, ?, ?, ?, ?)`,
		repoID, "/tmp/repo", "/tmp/repo/.git", now, 1,
	); err != nil {
		t.Fatalf("insert repository: %v", err)
	}

	var sequences []int64
	for i := 0; i < 5; i++ {
		tx, err := db.Begin()
		if err != nil {
			t.Fatalf("begin: %v", err)
		}
		seq, err := NextSequence(tx, repoID)
		if err != nil {
			t.Fatalf("NextSequence: %v", err)
		}
		eventID := NewID("evt")
		if _, err := tx.Exec(
			`INSERT INTO events (event_id, repository_id, timestamp, sequence, actor, event_type, status, payload_json)
			 VALUES (?, ?, ?, ?, 'vision', 'test_event', 'observed', '{}')`,
			eventID, repoID, now, seq,
		); err != nil {
			t.Fatalf("insert event: %v", err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatalf("commit: %v", err)
		}
		sequences = append(sequences, seq)
	}

	for i, seq := range sequences {
		if seq != int64(i+1) {
			t.Errorf("sequences[%d] = %d, want %d", i, seq, i+1)
		}
	}
}
