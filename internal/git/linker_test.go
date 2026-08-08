package git

import (
	"database/sql"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"vision/internal/config"
	"vision/internal/recorder"
	"vision/internal/repository"
	"vision/internal/storage"
)

func newLinkedTestRepo(t *testing.T) (repoRoot string, store *storage.Store) {
	t.Helper()
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")

	// Resolve through repository.Discover, matching what `vision init` and
	// PostCommitHookEntrypoint actually do: on macOS, t.TempDir() paths
	// live under a symlink (/tmp -> /private/tmp), so the raw dir and its
	// symlink-resolved form differ, and storage.Initialize must be keyed
	// on the same resolved root the hook entrypoint will look up later.
	repo, err := repository.Discover(dir)
	if err != nil {
		t.Fatalf("repository.Discover: %v", err)
	}

	cfg := config.Resolve(repo.RootPath)
	s, _, err := storage.Initialize(cfg, repo.GitDir)
	if err != nil {
		t.Fatalf("storage.Initialize: %v", err)
	}
	t.Cleanup(func() { s.Close() })

	return repo.RootPath, s
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func commitFile(t *testing.T, dir, name, content, message string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", name)
	runGit(t, dir, "-c", "user.email=test@vision.local", "-c", "user.name=Vision Test", "commit", "-q", "-m", message)
}

func TestLinkCommitWithActiveTaskAssociates(t *testing.T) {
	dir, store := newLinkedTestRepo(t)
	commitFile(t, dir, "a.txt", "hello", "add a")

	task, err := repository.StartTask(store.DB, store.RepositoryID, "debug thing")
	if err != nil {
		t.Fatalf("StartTask: %v", err)
	}

	if err := LinkCommit(store.DB, store.RepositoryID, dir); err != nil {
		t.Fatalf("LinkCommit: %v", err)
	}

	var taskID sql.NullString
	var sha string
	err = store.DB.QueryRow(`SELECT task_id, commit_sha FROM commit_links`).Scan(&taskID, &sha)
	if err != nil {
		t.Fatalf("query commit_links: %v", err)
	}
	if !taskID.Valid || taskID.String != task.TaskID {
		t.Fatalf("task_id = %+v, want %q", taskID, task.TaskID)
	}

	head, err := HeadSHA(dir)
	if err != nil {
		t.Fatal(err)
	}
	if sha != head {
		t.Fatalf("commit_sha = %q, want %q", sha, head)
	}

	events, err := recorder.ListByRepository(store.DB, store.RepositoryID)
	if err != nil {
		t.Fatalf("ListByRepository: %v", err)
	}
	var sawCommitCreated bool
	for _, e := range events {
		if e.EventType == recorder.EventCommitCreated {
			sawCommitCreated = true
			if e.TaskID == nil || *e.TaskID != task.TaskID {
				t.Errorf("commit_created event task_id = %v, want %q", e.TaskID, task.TaskID)
			}
		}
	}
	if !sawCommitCreated {
		t.Error("expected a commit_created event")
	}
}

func TestLinkCommitWithNoActiveTaskRecordsUnassociated(t *testing.T) {
	dir, store := newLinkedTestRepo(t)
	commitFile(t, dir, "a.txt", "hello", "add a")

	if err := LinkCommit(store.DB, store.RepositoryID, dir); err != nil {
		t.Fatalf("LinkCommit: %v", err)
	}

	var taskID sql.NullString
	if err := store.DB.QueryRow(`SELECT task_id FROM commit_links`).Scan(&taskID); err != nil {
		t.Fatalf("query commit_links: %v", err)
	}
	if taskID.Valid {
		t.Fatalf("task_id = %q, want null (no active task)", taskID.String)
	}
}
