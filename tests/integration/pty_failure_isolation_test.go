package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"vision/internal/recorder"
	"vision/internal/storage"
)

// TestRunSurvivesReadOnlyBlobStore proves the Safe Failure contract end to
// end through the real `vision run` CLI: if the repository-local blob
// storage directory cannot be written to (simulating a full or permission
// -denied disk), the wrapped command still runs to completion and Vision
// still returns its exact exit code. Only the transcript blob persistence
// step is expected to silently fail; nothing about the child's execution
// may be affected.
func TestRunSurvivesReadOnlyBlobStore(t *testing.T) {
	dir := mustGitInitRepo(t)
	mustVisionInit(t, dir)

	blobRoot := filepath.Join(dir, ".vision", "blobs")
	if err := os.RemoveAll(blobRoot); err != nil {
		t.Fatalf("remove blob root: %v", err)
	}
	// Replace the blob root with a read-only regular file: BlobStore.Write
	// will fail to os.MkdirAll/create anything under it, but nothing in
	// the run path may treat that as fatal.
	if err := os.WriteFile(blobRoot, []byte("not a directory"), 0o444); err != nil {
		t.Fatalf("create blocking file: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(blobRoot, 0o644) })

	stdin := "echo:still-works\nexit:5\n"
	output, code := runVisionWithTimeout(t, 15*time.Second, dir, stdin, "run", "--", fixtureBinPath)
	if code != 5 {
		t.Fatalf("vision run exit code = %d, want 5 (blob storage failure must not change the child's result); output: %s", code, output)
	}
	if !strings.Contains(output, "still-works") {
		t.Errorf("expected the child's own output to still appear despite blob storage failure, got: %s", output)
	}

	db := openVisionDB(t, dir)
	defer db.Close()

	var exitCode int
	var digest interface{}
	if err := db.QueryRow(
		`SELECT exit_code, pty_blob_digest FROM sessions ORDER BY started_at DESC LIMIT 1`,
	).Scan(&exitCode, &digest); err != nil {
		t.Fatalf("query session: %v", err)
	}
	if exitCode != 5 {
		t.Errorf("recorded exit_code = %d, want 5", exitCode)
	}
	if digest != nil {
		t.Errorf("expected pty_blob_digest to be null after blob storage failure, got %v", digest)
	}
}

// TestRunSurvivesUnwritableDiagnostics proves that even the fail-open
// diagnostics side channel itself being unwritable does not escalate into
// a blocking failure: the child must still run and its exit code must
// still be exact.
func TestRunSurvivesUnwritableDiagnostics(t *testing.T) {
	dir := mustGitInitRepo(t)
	mustVisionInit(t, dir)

	diagPath := filepath.Join(dir, ".vision", "diagnostics.log")
	// Replace the diagnostics log location with a directory, so any
	// attempt to open it for appending fails.
	if err := os.Mkdir(diagPath, 0o755); err != nil {
		t.Fatalf("mkdir diagnostics path: %v", err)
	}

	// Also break the blob store so a diagnostic write is actually
	// attempted during this run (FinalizeTranscriptFailOpen logs on
	// failure), exercising the "diagnostics itself fails" path rather
	// than just the happy path where nothing is ever logged.
	blobRoot := filepath.Join(dir, ".vision", "blobs")
	if err := os.RemoveAll(blobRoot); err != nil {
		t.Fatalf("remove blob root: %v", err)
	}
	if err := os.WriteFile(blobRoot, []byte("not a directory"), 0o444); err != nil {
		t.Fatalf("create blocking file: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(blobRoot, 0o644) })

	stdin := "exit:9\n"
	_, code := runVisionWithTimeout(t, 15*time.Second, dir, stdin, "run", "--", fixtureBinPath)
	if code != 9 {
		t.Fatalf("vision run exit code = %d, want 9 (unwritable diagnostics must not change the child's result)", code)
	}
}

// TestSessionFinalizationSurvivesClosedDatabase proves failure isolation
// at the recorder layer directly: calling the exact session-lifecycle
// recorder functions cmd/vision/run.go relies on (InsertSession,
// FinalizeSession, Append), but against an already-closed *sql.DB
// (simulating a SQLite failure right when Vision tries to persist
// something), must return a plain error to the caller - never panic - so
// recorder.FailOpen can swallow it. The wrapped command's exit code is
// decided entirely by internal/pty before any of this persistence is even
// attempted, so none of these failures can reach it.
func TestSessionFinalizationSurvivesClosedDatabase(t *testing.T) {
	dbPath, repoID := newContractRepo(t)
	db, err := storage.Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close db: %v", err)
	}

	sessionID := storage.NewID("sess")
	taskID := repoID // any non-empty string; the insert will fail before FK checks matter

	if err := recorder.InsertSession(db, sessionID, &taskID, "some-command", time.Now().UTC()); err == nil {
		t.Errorf("expected InsertSession against a closed DB to error")
	}
	if err := recorder.FinalizeSession(db, sessionID, time.Now().UTC(), 0, nil, nil); err == nil {
		t.Errorf("expected FinalizeSession against a closed DB to error")
	}
	if _, err := recorder.Append(db, recorder.AppendParams{
		RepositoryID: repoID,
		Actor:        recorder.ActorVision,
		EventType:    recorder.EventSessionEnded,
		Status:       recorder.StatusCompleted,
	}); err == nil {
		t.Errorf("expected Append against a closed DB to error")
	}

	// The critical safe-failure property: none of the above panicked, and
	// recorder.FailOpen wrapping any of them swallows the error entirely.
	diag := recorder.NewDiagnostics(filepath.Join(t.TempDir(), "diagnostics.log"))
	recorder.FailOpen(diag, "test: insert_session_on_closed_db", func() error {
		return recorder.InsertSession(db, sessionID, &taskID, "some-command", time.Now().UTC())
	})
}
