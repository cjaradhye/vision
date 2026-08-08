package git

import (
	"os"
	"path/filepath"
	"testing"

	"vision/internal/recorder"
)

func TestRunPostCommitFailOpenSwallowsError(t *testing.T) {
	dir, store := newLinkedTestRepo(t)
	diagPath := filepath.Join(dir, "diagnostics.log")
	diag := recorder.NewDiagnostics(diagPath)

	// No commit exists yet in this repo, so HeadSHA will fail; this must
	// not panic or otherwise escape RunPostCommitFailOpen.
	RunPostCommitFailOpen(diag, store.DB, store.RepositoryID, dir)

	content, err := os.ReadFile(diagPath)
	if err != nil {
		t.Fatalf("expected a diagnostics log entry to be written, got error reading it: %v", err)
	}
	if len(content) == 0 {
		t.Fatal("expected a non-empty diagnostics log entry for the failure")
	}
}

func TestRunPostCommitFailOpenSucceeds(t *testing.T) {
	dir, store := newLinkedTestRepo(t)
	commitFile(t, dir, "a.txt", "hello", "add a")

	diag := recorder.NewDiagnostics(filepath.Join(dir, "diagnostics.log"))
	RunPostCommitFailOpen(diag, store.DB, store.RepositoryID, dir)

	var count int
	if err := store.DB.QueryRow(`SELECT COUNT(*) FROM commit_links`).Scan(&count); err != nil {
		t.Fatalf("query commit_links: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected 1 commit_links row, got %d", count)
	}
}

func TestPostCommitHookEntrypointAlwaysReturnsZero(t *testing.T) {
	// Run from a directory that is not a Git repository at all: every
	// internal step should fail closed to "nothing to record", and the
	// entrypoint must still report exit code 0.
	dir := t.TempDir()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(wd)

	if code := PostCommitHookEntrypoint(); code != 0 {
		t.Fatalf("PostCommitHookEntrypoint() = %d, want 0", code)
	}
}

func TestPostCommitHookEntrypointRecordsCommitWhenInitialized(t *testing.T) {
	dir, store := newLinkedTestRepo(t)
	commitFile(t, dir, "a.txt", "hello", "add a")

	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(wd)

	if code := PostCommitHookEntrypoint(); code != 0 {
		t.Fatalf("PostCommitHookEntrypoint() = %d, want 0", code)
	}

	var count int
	if err := store.DB.QueryRow(`SELECT COUNT(*) FROM commit_links`).Scan(&count); err != nil {
		t.Fatalf("query commit_links: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected 1 commit_links row, got %d", count)
	}
}
