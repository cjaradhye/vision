package query

import (
	"database/sql"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"vision/internal/config"
	"vision/internal/recorder"
	"vision/internal/repository"
	"vision/internal/storage"
)

// newTestStore initializes a real Vision-initialized Git repository in a
// temp dir, mirroring the pattern used across internal/workspace's tests.
func newTestStore(t *testing.T) *storage.Store {
	t.Helper()
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "-c", "user.email=test@vision.local", "-c", "user.name=Vision Test", "commit", "--allow-empty", "-q", "-m", "init")

	cfg := config.Resolve(dir)
	store, _, err := storage.Initialize(cfg, filepath.Join(dir, ".git"))
	if err != nil {
		t.Fatalf("storage.Initialize: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	return store
}

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func startTask(t *testing.T, db *sql.DB, repositoryID, title string) *repository.Task {
	t.Helper()
	task, err := repository.StartTask(db, repositoryID, title)
	if err != nil {
		t.Fatalf("StartTask: %v", err)
	}
	return task
}

func appendEvent(t *testing.T, db *sql.DB, params recorder.AppendParams) *recorder.Event {
	t.Helper()
	event, err := recorder.Append(db, params)
	if err != nil {
		t.Fatalf("Append: %v", err)
	}
	return event
}

// insertRawEvent inserts an events row directly via SQL, bypassing
// recorder.Append, so tests can control the timestamp precisely (to force
// timestamp collisions) and inject deliberately corrupt payload_json.
func insertRawEvent(t *testing.T, db *sql.DB, repositoryID string, taskID *string, timestamp time.Time, eventType, payloadJSON string, blobDigest *string) string {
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
		 VALUES (?, ?, ?, NULL, ?, ?, ?, ?, ?, ?, ?)`,
		eventID, repositoryID, taskID, timestamp.UTC().Format(time.RFC3339Nano), seq,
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

func mustMarshal(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return string(b)
}
