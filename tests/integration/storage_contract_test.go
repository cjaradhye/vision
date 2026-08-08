package integration

import (
	"path/filepath"
	"testing"
	"time"

	"vision/internal/recorder"
	"vision/internal/storage"
)

func newContractRepo(t *testing.T) (dbPath, repoID string) {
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

	repoID = storage.NewID("repo")
	if _, err := db.Exec(
		`INSERT INTO repositories (repository_id, root_path, git_dir, created_at, schema_version)
		 VALUES (?, ?, ?, datetime('now'), 1)`,
		repoID, dir, filepath.Join(dir, ".git"),
	); err != nil {
		t.Fatalf("insert repository: %v", err)
	}
	return filepath.Join(dir, "vision.db"), repoID
}

// TestEventsAreAppendOnly proves there is no UPDATE path for events: an
// attempt to insert a second row with an already-used event_id fails
// (primary key violation), and Append never reuses an ID.
func TestEventsAreAppendOnly(t *testing.T) {
	dbPath, repoID := newContractRepo(t)
	db, err := storage.Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()

	first, err := recorder.Append(db, recorder.AppendParams{
		RepositoryID: repoID,
		Actor:        recorder.ActorVision,
		EventType:    recorder.EventTaskStarted,
		Status:       recorder.StatusStarted,
		Payload:      map[string]any{"title": "t"},
	})
	if err != nil {
		t.Fatalf("Append: %v", err)
	}

	// Attempting to reuse an existing event_id must fail: there is no
	// supported update path for an existing event row.
	_, err = db.Exec(
		`INSERT INTO events (event_id, repository_id, timestamp, sequence, actor, event_type, status, payload_json)
		 VALUES (?, ?, datetime('now'), 999, 'vision', 'task_started', 'started', '{}')`,
		first.EventID, repoID,
	)
	if err == nil {
		t.Error("expected primary key violation when reusing an event_id, got nil error")
	}

	second, err := recorder.Append(db, recorder.AppendParams{
		RepositoryID: repoID,
		Actor:        recorder.ActorVision,
		EventType:    recorder.EventTaskStopped,
		Status:       recorder.StatusCompleted,
		Payload:      map[string]any{},
	})
	if err != nil {
		t.Fatalf("Append: %v", err)
	}
	if second.EventID == first.EventID {
		t.Error("Append reused an event_id")
	}
}

// TestBlobsAreImmutable proves re-writing identical content returns the
// same digest and leaves the content unchanged.
func TestBlobsAreImmutable(t *testing.T) {
	dbPath, _ := newContractRepo(t)
	db, err := storage.Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()

	blobs := storage.NewBlobStore(filepath.Join(filepath.Dir(dbPath), "blobs"), db)

	content := []byte("immutable evidence")
	digest1, err := blobs.Write(content, "hook-json")
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	digest2, err := blobs.Write(content, "hook-json")
	if err != nil {
		t.Fatalf("Write (second): %v", err)
	}
	if digest1 != digest2 {
		t.Errorf("digest changed across identical writes: %q vs %q", digest1, digest2)
	}

	got, err := blobs.Read(digest1)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if string(got) != string(content) {
		t.Errorf("blob content changed: got %q, want %q", got, content)
	}
}

// TestUnknownEventTypesAreStoredAsIs proves unrecognized event_type strings
// are persisted verbatim rather than rejected.
func TestUnknownEventTypesAreStoredAsIs(t *testing.T) {
	dbPath, repoID := newContractRepo(t)
	db, err := storage.Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()

	const unknownType = "future_event_type_not_yet_documented"
	event, err := recorder.Append(db, recorder.AppendParams{
		RepositoryID: repoID,
		Actor:        recorder.ActorUnknown,
		EventType:    unknownType,
		Status:       recorder.StatusUnknown,
		Payload:      map[string]any{"raw": true},
	})
	if err != nil {
		t.Fatalf("Append with unknown event type: %v", err)
	}
	if event.EventType != unknownType {
		t.Errorf("EventType = %q, want %q", event.EventType, unknownType)
	}

	events, err := recorder.ListByRepository(db, repoID)
	if err != nil {
		t.Fatalf("ListByRepository: %v", err)
	}
	if len(events) != 1 || events[0].EventType != unknownType {
		t.Errorf("unknown event type was not retained as-is: %+v", events)
	}
}

// TestNullableRelationshipsWork proves task_id, session_id, and
// blob_digest can all be null on an event.
func TestNullableRelationshipsWork(t *testing.T) {
	dbPath, repoID := newContractRepo(t)
	db, err := storage.Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()

	event, err := recorder.Append(db, recorder.AppendParams{
		RepositoryID: repoID,
		Actor:        recorder.ActorSystem,
		EventType:    recorder.EventHookUnknown,
		Status:       recorder.StatusObserved,
		Payload:      map[string]any{},
	})
	if err != nil {
		t.Fatalf("Append: %v", err)
	}
	if event.TaskID != nil || event.SessionID != nil || event.BlobDigest != nil {
		t.Errorf("expected all nullable relationships to be nil, got task=%v session=%v blob=%v",
			event.TaskID, event.SessionID, event.BlobDigest)
	}
}

// TestDeterministicOrderingWithCollidingTimestamps proves sequence breaks
// timestamp ties deterministically, per the event contract's ordering
// rule: timestamp ASC, sequence ASC, event_id ASC.
func TestDeterministicOrderingWithCollidingTimestamps(t *testing.T) {
	dbPath, repoID := newContractRepo(t)
	db, err := storage.Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()

	forced := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).Format(time.RFC3339Nano)
	var eventIDs []string
	for i := 0; i < 4; i++ {
		tx, err := db.Begin()
		if err != nil {
			t.Fatalf("begin: %v", err)
		}
		seq, err := storage.NextSequence(tx, repoID)
		if err != nil {
			t.Fatalf("NextSequence: %v", err)
		}
		id := storage.NewID("evt")
		if _, err := tx.Exec(
			`INSERT INTO events (event_id, repository_id, timestamp, sequence, actor, event_type, status, payload_json)
			 VALUES (?, ?, ?, ?, 'vision', 'hook_unknown', 'observed', '{}')`,
			id, repoID, forced, seq,
		); err != nil {
			t.Fatalf("insert: %v", err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatalf("commit: %v", err)
		}
		eventIDs = append(eventIDs, id)
	}

	events, err := recorder.ListByRepository(db, repoID)
	if err != nil {
		t.Fatalf("ListByRepository: %v", err)
	}
	if len(events) != len(eventIDs) {
		t.Fatalf("len(events) = %d, want %d", len(events), len(eventIDs))
	}
	for i, e := range events {
		if e.EventID != eventIDs[i] {
			t.Errorf("event at position %d = %s, want %s (sequence must break identical-timestamp ties)", i, e.EventID, eventIDs[i])
		}
		if int(e.Sequence) != i+1 {
			t.Errorf("event at position %d has sequence %d, want %d", i, e.Sequence, i+1)
		}
	}
}
