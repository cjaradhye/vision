package integration

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"vision/internal/config"
	"vision/internal/query"
	"vision/internal/recorder"
	"vision/internal/render"
	"vision/internal/repository"
	"vision/internal/storage"
)

// newDeterminismStore initializes a real Vision store in a fresh temp Git
// repository, for tests that exercise internal/query and internal/render
// directly against a real SQLite-backed store rather than the built
// binary.
func newDeterminismStore(t *testing.T) *storage.Store {
	t.Helper()
	dir := t.TempDir()

	initCmd := exec.Command("git", "init", "-q", dir)
	if out, err := initCmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v (%s)", err, out)
	}
	commitCmd := exec.Command("git", "-C", dir, "-c", "user.email=test@vision.local", "-c", "user.name=Vision Test", "commit", "--allow-empty", "-q", "-m", "init")
	if out, err := commitCmd.CombinedOutput(); err != nil {
		t.Fatalf("git commit: %v (%s)", err, out)
	}

	cfg := config.Resolve(dir)
	store, _, err := storage.Initialize(cfg, filepath.Join(dir, ".git"))
	if err != nil {
		t.Fatalf("storage.Initialize: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	return store
}

// TestQueryDeterminism_TieBreaksOnSequenceThenEventID proves that events
// sharing the exact same forced timestamp still come back in a stable,
// reproducible order: first by sequence (allocated at append time), which
// here also happens to line up with insertion order, then by event_id as
// the final tie-break, exactly as event-contract.md's ordering rule
// requires. This is checked by running the same query twice and comparing
// results, not just checking one run's output, since a map- or
// database-incidental order could still happen to look sorted once.
func TestQueryDeterminism_TieBreaksOnSequenceThenEventID(t *testing.T) {
	store := newDeterminismStore(t)
	db := store.DB
	repoID := store.RepositoryID

	shared := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	var ids []string
	for i := 0; i < 5; i++ {
		ids = append(ids, insertEventAtTimestamp(t, db, repoID, shared, "custom_event"))
	}

	first, _, err := query.Timeline(db, repoID, query.Filter{})
	if err != nil {
		t.Fatalf("Timeline (first run): %v", err)
	}
	second, _, err := query.Timeline(db, repoID, query.Filter{})
	if err != nil {
		t.Fatalf("Timeline (second run): %v", err)
	}

	if len(first) != len(ids) || len(second) != len(ids) {
		t.Fatalf("expected %d entries, got %d and %d", len(ids), len(first), len(second))
	}
	for i := range ids {
		if first[i].Event.EventID != ids[i] {
			t.Fatalf("entry %d: got %s, want %s (insertion/sequence order)", i, first[i].Event.EventID, ids[i])
		}
		if second[i].Event.EventID != ids[i] {
			t.Fatalf("second run entry %d: got %s, want %s", i, second[i].Event.EventID, ids[i])
		}
	}
}

// TestQueryDeterminism_MissingBlobDoesNotCrash proves a dangling
// blob_digest reference produces an explicit Limitation from Timeline
// rather than an error or a panic, and the event carrying it is still
// returned.
func TestQueryDeterminism_MissingBlobDoesNotCrash(t *testing.T) {
	store := newDeterminismStore(t)
	db := store.DB
	repoID := store.RepositoryID

	if _, err := db.Exec(`PRAGMA foreign_keys = OFF;`); err != nil {
		t.Fatalf("disable foreign_keys: %v", err)
	}
	t.Cleanup(func() {
		if _, err := db.Exec(`PRAGMA foreign_keys = ON;`); err != nil {
			t.Fatalf("re-enable foreign_keys: %v", err)
		}
	})

	digest := "deadbeef00000000000000000000000000000000000000000000000000000000"
	eventID := insertEventAtTimestampWithBlob(t, db, repoID, time.Now().UTC(), "hook_unknown", &digest)

	entries, limitations, err := query.Timeline(db, repoID, query.Filter{})
	if err != nil {
		t.Fatalf("Timeline: %v", err)
	}
	if len(entries) != 1 || entries[0].Event.EventID != eventID {
		t.Fatalf("expected the event to still be returned despite the missing blob, got %+v", entries)
	}
	if len(limitations) != 1 || limitations[0].Kind != query.LimitationMissingBlob {
		t.Fatalf("expected exactly one LimitationMissingBlob, got %+v", limitations)
	}
}

// TestQueryDeterminism_CorruptPayloadSkippedNotFatal proves one event row
// with unparseable payload_json is skipped (with an explicit Limitation)
// while every other event in the same repository remains fully readable —
// a single corrupt record must never take down the whole query.
func TestQueryDeterminism_CorruptPayloadSkippedNotFatal(t *testing.T) {
	store := newDeterminismStore(t)
	db := store.DB
	repoID := store.RepositoryID

	now := time.Now().UTC()
	good1 := insertEventAtTimestamp(t, db, repoID, now, "task_started")
	corrupt := insertRawPayloadEvent(t, db, repoID, now.Add(time.Second), "task_started", `{"unterminated`)
	good2 := insertEventAtTimestamp(t, db, repoID, now.Add(2*time.Second), "task_started")

	entries, limitations, err := query.Timeline(db, repoID, query.Filter{})
	if err != nil {
		t.Fatalf("Timeline: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 readable entries, got %d: %+v", len(entries), entries)
	}
	if entries[0].Event.EventID != good1 || entries[1].Event.EventID != good2 {
		t.Fatalf("expected good1 then good2, got %s then %s", entries[0].Event.EventID, entries[1].Event.EventID)
	}
	for _, e := range entries {
		if e.Event.EventID == corrupt {
			t.Fatal("corrupt event must not appear in entries")
		}
	}
	if len(limitations) != 1 || limitations[0].Kind != query.LimitationCorruptPayload || limitations[0].EventID == nil || *limitations[0].EventID != corrupt {
		t.Fatalf("expected exactly one LimitationCorruptPayload referencing %s, got %+v", corrupt, limitations)
	}
}

// TestQueryDeterminism_EmptyResultIsExplicitNotError proves that querying
// a repository with no recorded evidence at all returns an empty (not
// nil-panicking, not error) result set, so an empty task's timeline/export
// is unambiguous rather than looking like a failure.
func TestQueryDeterminism_EmptyResultIsExplicitNotError(t *testing.T) {
	store := newDeterminismStore(t)

	entries, limitations, err := query.Timeline(store.DB, store.RepositoryID, query.Filter{})
	if err != nil {
		t.Fatalf("Timeline on empty repository: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected 0 entries, got %d", len(entries))
	}
	if len(limitations) != 0 {
		t.Fatalf("expected 0 limitations, got %d", len(limitations))
	}

	set, err := query.RepositoryEvidence(store.DB, store.RepositoryID)
	if err != nil {
		t.Fatalf("RepositoryEvidence on empty repository: %v", err)
	}

	var jsonBuf, mdBuf bytes.Buffer
	if err := render.ExportJSON(&jsonBuf, set); err != nil {
		t.Fatalf("ExportJSON: %v", err)
	}
	if err := render.ExportMarkdown(&mdBuf, set); err != nil {
		t.Fatalf("ExportMarkdown: %v", err)
	}
	if jsonBuf.Len() == 0 || mdBuf.Len() == 0 {
		t.Fatal("expected non-empty (explicit empty-state) export output even for an empty repository")
	}
}

// TestQueryDeterminism_JSONMarkdownParity proves JSON and Markdown export
// of the same EvidenceSet reference the exact same set of event IDs, in
// the exact same order, per query-export-contract.md's "both formats
// contain the same identifiers... and event order" requirement.
func TestQueryDeterminism_JSONMarkdownParity(t *testing.T) {
	store := newDeterminismStore(t)
	db := store.DB
	repoID := store.RepositoryID

	task, err := repository.StartTask(db, repoID, "parity task")
	if err != nil {
		t.Fatalf("StartTask: %v", err)
	}
	for i := 0; i < 4; i++ {
		if _, err := recorder.Append(db, recorder.AppendParams{
			RepositoryID: repoID, TaskID: &task.TaskID, Actor: recorder.ActorVision,
			EventType: "custom_step", Status: recorder.StatusObserved,
		}); err != nil {
			t.Fatalf("Append: %v", err)
		}
	}
	if _, err := repository.StopTask(db, repoID); err != nil {
		t.Fatalf("StopTask: %v", err)
	}

	set, err := query.InspectTask(db, repoID, task.TaskID)
	if err != nil {
		t.Fatalf("InspectTask: %v", err)
	}

	var jsonBuf, mdBuf bytes.Buffer
	if err := render.ExportJSON(&jsonBuf, set); err != nil {
		t.Fatalf("ExportJSON: %v", err)
	}
	if err := render.ExportMarkdown(&mdBuf, set); err != nil {
		t.Fatalf("ExportMarkdown: %v", err)
	}

	var jsonRoot struct {
		Events []struct {
			EventID string `json:"event_id"`
		} `json:"events"`
	}
	if err := json.Unmarshal(jsonBuf.Bytes(), &jsonRoot); err != nil {
		t.Fatalf("unmarshal json export: %v", err)
	}
	if len(jsonRoot.Events) != len(set.Events) {
		t.Fatalf("expected %d JSON events, got %d", len(set.Events), len(jsonRoot.Events))
	}

	mdText := mdBuf.String()
	lastIndex := -1
	for i, e := range jsonRoot.Events {
		idx := bytes.Index(mdBuf.Bytes(), []byte(e.EventID))
		if idx < 0 {
			t.Fatalf("JSON event %d (%s) missing from markdown export:\n%s", i, e.EventID, mdText)
		}
		if idx <= lastIndex {
			t.Fatalf("event %s appears out of order in markdown export relative to JSON order", e.EventID)
		}
		lastIndex = idx
	}
}

func insertEventAtTimestamp(t *testing.T, db *sql.DB, repositoryID string, timestamp time.Time, eventType string) string {
	t.Helper()
	return insertEventAtTimestampWithBlob(t, db, repositoryID, timestamp, eventType, nil)
}

func insertEventAtTimestampWithBlob(t *testing.T, db *sql.DB, repositoryID string, timestamp time.Time, eventType string, blobDigest *string) string {
	t.Helper()
	return insertRawEventRow(t, db, repositoryID, timestamp, eventType, `{}`, blobDigest)
}

func insertRawPayloadEvent(t *testing.T, db *sql.DB, repositoryID string, timestamp time.Time, eventType, payloadJSON string) string {
	t.Helper()
	return insertRawEventRow(t, db, repositoryID, timestamp, eventType, payloadJSON, nil)
}

func insertRawEventRow(t *testing.T, db *sql.DB, repositoryID string, timestamp time.Time, eventType, payloadJSON string, blobDigest *string) string {
	t.Helper()

	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer tx.Rollback()

	seq, err := storage.NextSequence(tx, repositoryID)
	if err != nil {
		t.Fatalf("NextSequence: %v", err)
	}

	eventID := storage.NewID("evt")
	_, err = tx.Exec(
		`INSERT INTO events (event_id, repository_id, task_id, session_id, timestamp, sequence, actor, event_type, status, payload_json, blob_digest)
		 VALUES (?, ?, NULL, NULL, ?, ?, ?, ?, ?, ?, ?)`,
		eventID, repositoryID, timestamp.UTC().Format(time.RFC3339Nano), seq,
		string(recorder.ActorVision), eventType, string(recorder.StatusObserved), payloadJSON, blobDigest,
	)
	if err != nil {
		t.Fatalf("insert raw event: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit: %v", err)
	}
	return eventID
}
