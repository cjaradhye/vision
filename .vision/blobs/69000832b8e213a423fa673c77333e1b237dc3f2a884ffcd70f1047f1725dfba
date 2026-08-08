package recorder

import (
	"database/sql"
	"path/filepath"
	"testing"

	"vision/internal/storage"
)

func newTestDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	dir := t.TempDir()
	db, err := storage.Open(filepath.Join(dir, "vision.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := storage.Migrate(db); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	repoID := storage.NewID("repo")
	if _, err := db.Exec(
		`INSERT INTO repositories (repository_id, root_path, git_dir, created_at, schema_version)
		 VALUES (?, ?, ?, datetime('now'), 1)`,
		repoID, dir, filepath.Join(dir, ".git"),
	); err != nil {
		t.Fatalf("insert repository: %v", err)
	}
	return db, repoID
}

func TestAppend_ReadBack(t *testing.T) {
	db, repoID := newTestDB(t)

	event, err := Append(db, AppendParams{
		RepositoryID: repoID,
		Actor:        ActorVision,
		EventType:    EventTaskStarted,
		Status:       StatusStarted,
		Payload:      map[string]any{"title": "Fix bug"},
	})
	if err != nil {
		t.Fatalf("Append: %v", err)
	}
	if event.EventID == "" {
		t.Error("expected non-empty EventID")
	}
	if event.Sequence != 1 {
		t.Errorf("Sequence = %d, want 1", event.Sequence)
	}

	events, err := ListByRepository(db, repoID)
	if err != nil {
		t.Fatalf("ListByRepository: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("len(events) = %d, want 1", len(events))
	}
	if events[0].EventID != event.EventID {
		t.Errorf("EventID = %q, want %q", events[0].EventID, event.EventID)
	}
	if events[0].EventType != EventTaskStarted {
		t.Errorf("EventType = %q, want %q", events[0].EventType, EventTaskStarted)
	}
}

func TestAppend_SequenceIncreases(t *testing.T) {
	db, repoID := newTestDB(t)

	var lastSeq int64
	for i := 0; i < 5; i++ {
		e, err := Append(db, AppendParams{
			RepositoryID: repoID,
			Actor:        ActorSystem,
			EventType:    "hook_unknown",
			Status:       StatusObserved,
			Payload:      map[string]any{"i": i},
		})
		if err != nil {
			t.Fatalf("Append %d: %v", i, err)
		}
		if e.Sequence <= lastSeq {
			t.Errorf("sequence did not increase: %d <= %d", e.Sequence, lastSeq)
		}
		lastSeq = e.Sequence
	}
}

func TestAppend_NullableRelationships(t *testing.T) {
	db, repoID := newTestDB(t)

	event, err := Append(db, AppendParams{
		RepositoryID: repoID,
		Actor:        ActorUnknown,
		EventType:    "hook_unknown",
		Status:       StatusUnknown,
		Payload:      map[string]any{},
	})
	if err != nil {
		t.Fatalf("Append: %v", err)
	}
	if event.TaskID != nil {
		t.Errorf("TaskID = %v, want nil", event.TaskID)
	}
	if event.SessionID != nil {
		t.Errorf("SessionID = %v, want nil", event.SessionID)
	}
	if event.BlobDigest != nil {
		t.Errorf("BlobDigest = %v, want nil", event.BlobDigest)
	}

	events, err := ListByRepository(db, repoID)
	if err != nil {
		t.Fatalf("ListByRepository: %v", err)
	}
	if events[0].TaskID != nil || events[0].SessionID != nil || events[0].BlobDigest != nil {
		t.Errorf("expected nullable fields to round-trip as nil, got task=%v session=%v blob=%v",
			events[0].TaskID, events[0].SessionID, events[0].BlobDigest)
	}
}

func TestAppend_OrderingByTimestampSequenceEventID(t *testing.T) {
	db, repoID := newTestDB(t)

	for i := 0; i < 3; i++ {
		if _, err := Append(db, AppendParams{
			RepositoryID: repoID,
			Actor:        ActorVision,
			EventType:    "hook_unknown",
			Status:       StatusObserved,
			Payload:      map[string]any{"i": i},
		}); err != nil {
			t.Fatalf("Append %d: %v", i, err)
		}
	}

	events, err := ListByRepository(db, repoID)
	if err != nil {
		t.Fatalf("ListByRepository: %v", err)
	}
	for i := 1; i < len(events); i++ {
		if events[i].Sequence <= events[i-1].Sequence {
			t.Errorf("events not ordered by increasing sequence at index %d", i)
		}
	}
}

func TestAppend_MissingRequiredFields(t *testing.T) {
	db, repoID := newTestDB(t)

	_, err := Append(db, AppendParams{
		RepositoryID: repoID,
		EventType:    "task_started",
		Status:       StatusStarted,
	})
	if err == nil {
		t.Error("expected error when Actor is missing")
	}
}
