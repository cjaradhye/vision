package workspace

import (
	"os"
	"path/filepath"
	"testing"

	"vision/internal/config"
	"vision/internal/recorder"
	"vision/internal/storage"
)

// newTestRecorder initializes a real Vision-initialized Git repository and
// returns a Recorder wired against it, along with the underlying store for
// direct assertions.
func newTestRecorder(t *testing.T) (*Recorder, *storage.Store) {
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

	rec := &Recorder{
		DB:           store.DB,
		Blobs:        store.Blobs,
		Diag:         recorder.NewDiagnostics(cfg.DiagnosticsPath),
		RepoRoot:     dir,
		RepositoryID: store.RepositoryID,
	}
	return rec, store
}

func countRows(t *testing.T, store *storage.Store, table string) int {
	t.Helper()
	var n int
	if err := store.DB.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&n); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	return n
}

func TestRecorderCaptureRecordsInitialSnapshot(t *testing.T) {
	rec, store := newTestRecorder(t)
	writeFile(t, rec.RepoRoot, "a.txt", "hello")

	rec.Capture(nil, nil)

	if got := countRows(t, store, "workspace_snapshots"); got != 1 {
		t.Fatalf("expected 1 workspace_snapshots row, got %d", got)
	}
	if got := countRows(t, store, "file_changes"); got != 1 {
		t.Fatalf("expected 1 file_changes row (a.txt created), got %d", got)
	}

	var changeType, attribution string
	if err := store.DB.QueryRow(`SELECT change_type, attribution FROM file_changes`).Scan(&changeType, &attribution); err != nil {
		t.Fatalf("query file_changes: %v", err)
	}
	if changeType != "created" {
		t.Errorf("change_type = %q, want created", changeType)
	}
	if attribution != string(AttributionUnattributed) {
		t.Errorf("attribution = %q, want %q (no session)", attribution, AttributionUnattributed)
	}
}

func TestRecorderCaptureSecondCycleDetectsModifiedAndUnchanged(t *testing.T) {
	rec, store := newTestRecorder(t)
	writeFile(t, rec.RepoRoot, "a.txt", "hello")
	writeFile(t, rec.RepoRoot, "b.txt", "world")

	rec.Capture(nil, nil)

	writeFile(t, rec.RepoRoot, "a.txt", "hello-modified")

	rec.Capture(nil, nil)

	rows, err := store.DB.Query(`SELECT path, change_type FROM file_changes WHERE snapshot_id = (
		SELECT snapshot_id FROM workspace_snapshots ORDER BY captured_at DESC LIMIT 1
	)`)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	defer rows.Close()

	got := map[string]string{}
	for rows.Next() {
		var path, changeType string
		if err := rows.Scan(&path, &changeType); err != nil {
			t.Fatal(err)
		}
		got[path] = changeType
	}

	if got["a.txt"] != "modified" {
		t.Errorf("a.txt change_type = %q, want modified", got["a.txt"])
	}
	if got["b.txt"] != "unchanged" {
		t.Errorf("b.txt change_type = %q, want unchanged", got["b.txt"])
	}
}

func TestRecorderCaptureDetectsDeleted(t *testing.T) {
	rec, store := newTestRecorder(t)
	writeFile(t, rec.RepoRoot, "a.txt", "hello")
	rec.Capture(nil, nil)

	if err := os.Remove(filepath.Join(rec.RepoRoot, "a.txt")); err != nil {
		t.Fatal(err)
	}
	rec.Capture(nil, nil)

	var changeType string
	err := store.DB.QueryRow(`SELECT change_type FROM file_changes WHERE snapshot_id = (
		SELECT snapshot_id FROM workspace_snapshots ORDER BY captured_at DESC LIMIT 1
	) AND path = 'a.txt'`).Scan(&changeType)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if changeType != "deleted" {
		t.Fatalf("change_type = %q, want deleted", changeType)
	}
}

func TestRecorderCaptureSessionAssociatedAttribution(t *testing.T) {
	rec, store := newTestRecorder(t)
	writeFile(t, rec.RepoRoot, "a.txt", "hello")

	sessionID := "sess_test"
	if _, err := store.DB.Exec(
		`INSERT INTO sessions (session_id, task_id, command, started_at) VALUES (?, NULL, ?, ?)`,
		sessionID, "echo hi", "2026-01-01T00:00:00Z",
	); err != nil {
		t.Fatalf("insert session fixture: %v", err)
	}
	rec.Capture(nil, &sessionID)

	var attribution string
	if err := store.DB.QueryRow(`SELECT attribution FROM file_changes LIMIT 1`).Scan(&attribution); err != nil {
		t.Fatalf("query: %v", err)
	}
	if attribution != string(AttributionSessionAssociated) {
		t.Fatalf("attribution = %q, want %q", attribution, AttributionSessionAssociated)
	}
}

func TestRecorderCaptureAppendsWorkspaceSnapshotEvent(t *testing.T) {
	rec, store := newTestRecorder(t)
	writeFile(t, rec.RepoRoot, "a.txt", "hello")
	rec.Capture(nil, nil)

	events, err := recorder.ListByRepository(store.DB, rec.RepositoryID)
	if err != nil {
		t.Fatalf("ListByRepository: %v", err)
	}

	var sawSnapshot, sawFileChange bool
	for _, e := range events {
		switch e.EventType {
		case recorder.EventWorkspaceSnapshot:
			sawSnapshot = true
			if e.Actor != recorder.ActorVision || e.Status != recorder.StatusObserved {
				t.Errorf("workspace_snapshot event actor/status = %s/%s, want vision/observed", e.Actor, e.Status)
			}
		case recorder.EventFileChange:
			sawFileChange = true
		}
	}
	if !sawSnapshot {
		t.Error("expected a workspace_snapshot event")
	}
	if !sawFileChange {
		t.Error("expected a file_change event")
	}
}

func TestRecorderCaptureFailOpenOnBadRepoRoot(t *testing.T) {
	rec, _ := newTestRecorder(t)
	rec.RepoRoot = filepath.Join(rec.RepoRoot, "does-not-exist")

	// Must not panic and must return normally even though the scan will
	// fail (git ls-files against a nonexistent directory).
	rec.Capture(nil, nil)
}
