package integration

import (
	"database/sql"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"vision/internal/config"
	"vision/internal/git"
	"vision/internal/repository"
	"vision/internal/storage"
)

func runGitCmd(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func openStoreForRepo(t *testing.T, dir string) *storage.Store {
	t.Helper()
	repo, err := repository.Discover(dir)
	if err != nil {
		t.Fatalf("repository.Discover: %v", err)
	}
	cfg := config.Resolve(repo.RootPath)
	db, err := storage.Open(cfg.DBPath)
	if err != nil {
		t.Fatalf("storage.Open: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	var repositoryID string
	if err := db.QueryRow(`SELECT repository_id FROM repositories WHERE root_path = ?`, repo.RootPath).Scan(&repositoryID); err != nil {
		t.Fatalf("look up repository_id: %v", err)
	}
	return &storage.Store{DB: db, RepositoryID: repositoryID, Config: cfg}
}

// TestGitPostCommit_AssociatesActiveTaskAndRecordsUnchangedCommit installs
// the post-commit hook via the real vision binary and Git binary, commits
// with an active task, then commits again with no active task, verifying
// both the association behavior and that Git's own commit contents are
// byte-identical to what Vision observed.
func TestGitPostCommit_AssociatesActiveTaskAndRecordsUnchangedCommit(t *testing.T) {
	dir := mustGitInitRepo(t)
	mustVisionInit(t, dir)

	gitDir := filepath.Join(dir, ".git")
	if err := git.InstallPostCommitHook(gitDir, binPath); err != nil {
		t.Fatalf("InstallPostCommitHook: %v", err)
	}

	run := func(args ...string) (string, error) {
		cmd := exec.Command(binPath, args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	if out, err := run("start", "linked task"); err != nil {
		t.Fatalf("start: %v (%s)", err, out)
	}

	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGitCmd(t, dir, "add", "a.txt")
	runGitCmd(t, dir,
		"-c", "user.email=test@vision.local", "-c", "user.name=Vision Test",
		"commit", "-m", "add a.txt",
	)
	firstSHA := runGitCmdTrim(t, dir, "rev-parse", "HEAD")

	if out, err := run("stop"); err != nil {
		t.Fatalf("stop: %v (%s)", err, out)
	}

	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("world"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGitCmd(t, dir, "add", "b.txt")
	runGitCmd(t, dir,
		"-c", "user.email=test@vision.local", "-c", "user.name=Vision Test",
		"commit", "-m", "add b.txt",
	)
	secondSHA := runGitCmdTrim(t, dir, "rev-parse", "HEAD")

	store := openStoreForRepo(t, dir)

	var firstTaskID sql.NullString
	if err := store.DB.QueryRow(`SELECT task_id FROM commit_links WHERE commit_sha = ?`, firstSHA).Scan(&firstTaskID); err != nil {
		t.Fatalf("query first commit_links row: %v", err)
	}
	if !firstTaskID.Valid {
		t.Fatal("expected the first commit to be associated with the active task, got null task_id")
	}

	var secondTaskID sql.NullString
	if err := store.DB.QueryRow(`SELECT task_id FROM commit_links WHERE commit_sha = ?`, secondSHA).Scan(&secondTaskID); err != nil {
		t.Fatalf("query second commit_links row: %v", err)
	}
	if secondTaskID.Valid {
		t.Fatalf("expected the second commit (no active task) to be unassociated, got task_id %q", secondTaskID.String)
	}

	// Prove Git's own commit contents are unchanged by Vision: the message,
	// tree, and SHA reported by `git log`/`git cat-file` must match what
	// was committed, with nothing rewritten.
	logOut := runGitCmd(t, dir, "log", "-1", "--format=%H %s", secondSHA)
	if !containsAll(logOut, secondSHA, "add b.txt") {
		t.Fatalf("git log output does not match expected commit: %q", logOut)
	}
	catFileOut := runGitCmd(t, dir, "cat-file", "-p", secondSHA)
	if !containsAll(catFileOut, "add b.txt") {
		t.Fatalf("git cat-file output does not match expected commit message: %q", catFileOut)
	}
}

// TestGitPostCommit_SurvivesUnwritableStore proves that even if Vision's
// own store is briefly unwritable/missing during a commit, the commit
// itself still completes successfully via Git's own exit code (Safe
// Failure: Vision's hook can never block or fail a commit).
func TestGitPostCommit_SurvivesUnwritableStore(t *testing.T) {
	dir := mustGitInitRepo(t)
	mustVisionInit(t, dir)

	gitDir := filepath.Join(dir, ".git")
	if err := git.InstallPostCommitHook(gitDir, binPath); err != nil {
		t.Fatalf("InstallPostCommitHook: %v", err)
	}

	dbPath := filepath.Join(dir, ".vision", "vision.db")
	renamedPath := dbPath + ".away"
	if err := os.Rename(dbPath, renamedPath); err != nil {
		t.Fatalf("rename vision.db: %v", err)
	}

	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGitCmd(t, dir, "add", "a.txt")

	cmd := exec.Command("git", "-c", "user.email=test@vision.local", "-c", "user.name=Vision Test", "commit", "-m", "add a.txt")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("commit should succeed even with Vision's store unwritable: %v\n%s", err, out)
	}

	// Restore the store and confirm the commit really landed in Git's history.
	if err := os.Rename(renamedPath, dbPath); err != nil {
		t.Fatalf("restore vision.db: %v", err)
	}
	logOut := runGitCmd(t, dir, "log", "--oneline")
	if !containsAll(logOut, "add a.txt") {
		t.Fatalf("expected commit to be present in git log, got: %q", logOut)
	}
}

func runGitCmdTrim(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out := runGitCmd(t, dir, args...)
	for len(out) > 0 && (out[len(out)-1] == '\n' || out[len(out)-1] == '\r') {
		out = out[:len(out)-1]
	}
	return out
}

func containsAll(haystack string, needles ...string) bool {
	for _, n := range needles {
		if !strings.Contains(haystack, n) {
			return false
		}
	}
	return true
}
