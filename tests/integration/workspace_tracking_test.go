package integration

import (
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"vision/internal/config"
	"vision/internal/recorder"
	"vision/internal/repository"
	"vision/internal/storage"
	"vision/internal/workspace"
)

// openWorkspaceRecorder initializes a real Git repository with Vision
// storage and returns a workspace.Recorder wired against it.
func openWorkspaceRecorder(t *testing.T) (*workspace.Recorder, *storage.Store) {
	t.Helper()
	dir := mustGitInitRepo(t)
	repo, err := repository.Discover(dir)
	if err != nil {
		t.Fatalf("repository.Discover: %v", err)
	}
	cfg := config.Resolve(repo.RootPath)
	store, _, err := storage.Initialize(cfg, repo.GitDir)
	if err != nil {
		t.Fatalf("storage.Initialize: %v", err)
	}
	t.Cleanup(func() { store.Close() })

	rec := &workspace.Recorder{
		DB:           store.DB,
		Blobs:        store.Blobs,
		Diag:         recorder.NewDiagnostics(cfg.DiagnosticsPath),
		RepoRoot:     repo.RootPath,
		RepositoryID: store.RepositoryID,
	}
	return rec, store
}

func latestSnapshotChanges(t *testing.T, store *storage.Store) map[string]string {
	t.Helper()
	rows, err := store.DB.Query(`
		SELECT path, change_type FROM file_changes WHERE snapshot_id = (
			SELECT snapshot_id FROM workspace_snapshots ORDER BY captured_at DESC LIMIT 1
		)`)
	if err != nil {
		t.Fatalf("query file_changes: %v", err)
	}
	defer rows.Close()

	changes := map[string]string{}
	for rows.Next() {
		var path, changeType string
		if err := rows.Scan(&path, &changeType); err != nil {
			t.Fatal(err)
		}
		changes[path] = changeType
	}
	return changes
}

// TestWorkspaceTracking_CreateModifyDeleteAcrossBoundaries proves that
// snapshots taken at successive boundaries correctly report created,
// modified, deleted, and unchanged files.
func TestWorkspaceTracking_CreateModifyDeleteAcrossBoundaries(t *testing.T) {
	rec, store := openWorkspaceRecorder(t)

	// Boundary 1: two new files appear.
	if err := os.WriteFile(filepath.Join(rec.RepoRoot, "a.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(rec.RepoRoot, "b.txt"), []byte("world"), 0o644); err != nil {
		t.Fatal(err)
	}
	rec.Capture(nil, nil)

	changes := latestSnapshotChanges(t, store)
	if changes["a.txt"] != "created" || changes["b.txt"] != "created" {
		t.Fatalf("expected both files created, got %+v", changes)
	}

	// Boundary 2: modify one file, leave the other unchanged, add a third.
	if err := os.WriteFile(filepath.Join(rec.RepoRoot, "a.txt"), []byte("hello-modified"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(rec.RepoRoot, "c.txt"), []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	rec.Capture(nil, nil)

	changes = latestSnapshotChanges(t, store)
	if changes["a.txt"] != "modified" {
		t.Errorf("a.txt = %q, want modified", changes["a.txt"])
	}
	if changes["b.txt"] != "unchanged" {
		t.Errorf("b.txt = %q, want unchanged", changes["b.txt"])
	}
	if changes["c.txt"] != "created" {
		t.Errorf("c.txt = %q, want created", changes["c.txt"])
	}

	// Boundary 3: delete one file.
	if err := os.Remove(filepath.Join(rec.RepoRoot, "b.txt")); err != nil {
		t.Fatal(err)
	}
	rec.Capture(nil, nil)

	changes = latestSnapshotChanges(t, store)
	if changes["b.txt"] != "deleted" {
		t.Errorf("b.txt = %q, want deleted", changes["b.txt"])
	}
	if changes["a.txt"] != "unchanged" {
		t.Errorf("a.txt = %q, want unchanged", changes["a.txt"])
	}
}

// TestWorkspaceTracking_DebounceBurstProducesOneSettledSnapshot proves that
// many rapid Trigger() calls within the debounce window settle into
// exactly one recorded capture cycle, per capability 05's acceptance
// scenario ("many notifications for one edit ... one stable observation").
func TestWorkspaceTracking_DebounceBurstProducesOneSettledSnapshot(t *testing.T) {
	rec, store := openWorkspaceRecorder(t)

	if err := os.WriteFile(filepath.Join(rec.RepoRoot, "a.txt"), []byte("v1"), 0o644); err != nil {
		t.Fatal(err)
	}

	var captures int32
	debouncer := workspace.NewDebouncer(30*time.Millisecond, func() {
		atomic.AddInt32(&captures, 1)
		rec.Capture(nil, nil)
	})

	for i := 0; i < 15; i++ {
		debouncer.Trigger()
		time.Sleep(2 * time.Millisecond)
	}
	time.Sleep(100 * time.Millisecond)

	if got := atomic.LoadInt32(&captures); got != 1 {
		t.Fatalf("expected exactly 1 settled capture after a burst, got %d", got)
	}

	var snapshotCount int
	if err := store.DB.QueryRow(`SELECT COUNT(*) FROM workspace_snapshots`).Scan(&snapshotCount); err != nil {
		t.Fatalf("count workspace_snapshots: %v", err)
	}
	if snapshotCount != 1 {
		t.Fatalf("expected exactly 1 workspace_snapshots row, got %d", snapshotCount)
	}
}

// TestWorkspaceTracking_UnreadablePathDoesNotCrashScan proves that an
// unreadable path (here: a symlink pointing at a nonexistent target) is
// reported as a limitation rather than aborting the scan or crashing.
func TestWorkspaceTracking_UnreadablePathDoesNotCrashScan(t *testing.T) {
	rec, store := openWorkspaceRecorder(t)

	if err := os.WriteFile(filepath.Join(rec.RepoRoot, "good.txt"), []byte("fine"), 0o644); err != nil {
		t.Fatal(err)
	}
	brokenLink := filepath.Join(rec.RepoRoot, "broken-link")
	if err := os.Symlink(filepath.Join(rec.RepoRoot, "does-not-exist"), brokenLink); err != nil {
		t.Skipf("symlinks not supported in this environment: %v", err)
	}

	// Vision only tracks files git itself would track/list; make the
	// broken symlink discoverable the same way any untracked file is.
	_, limitations, err := workspace.Scan(rec.RepoRoot)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(limitations) == 0 {
		t.Fatal("expected the broken symlink to be reported as a limitation")
	}

	// Capture must still succeed for the rest of the workspace and must
	// never panic or block on the broken path.
	rec.Capture(nil, nil)

	changes := latestSnapshotChanges(t, store)
	if changes["good.txt"] != "created" {
		t.Fatalf("expected good.txt to still be recorded, got %+v", changes)
	}
	if _, recorded := changes["broken-link"]; recorded {
		t.Errorf("did not expect the unreadable broken-link path to be recorded as a file_change")
	}
}
