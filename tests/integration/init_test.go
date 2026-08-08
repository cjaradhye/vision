package integration

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func mustGitInitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	cmd := exec.Command("git", "init", "-q", dir)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v (%s)", err, out)
	}
	return dir
}

func TestInit_CreatesStorageInGitRepo(t *testing.T) {
	dir := mustGitInitRepo(t)

	cmd := exec.Command(binPath, "init")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("vision init: %v (%s)", err, out)
	}
	if !strings.Contains(string(out), "Initialized") {
		t.Errorf("expected success message, got: %s", out)
	}

	if info, err := os.Stat(filepath.Join(dir, ".vision")); err != nil || !info.IsDir() {
		t.Errorf("expected .vision directory, err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".vision", "vision.db")); err != nil {
		t.Errorf("expected vision.db, err=%v", err)
	}
	if info, err := os.Stat(filepath.Join(dir, ".vision", "blobs")); err != nil || !info.IsDir() {
		t.Errorf("expected blobs directory, err=%v", err)
	}
}

func TestInit_InstallsGitPostCommitHook(t *testing.T) {
	dir := mustGitInitRepo(t)

	cmd := exec.Command(binPath, "init")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("vision init: %v (%s)", err, out)
	}

	hookPath := filepath.Join(dir, ".git", "hooks", "post-commit")
	content, err := os.ReadFile(hookPath)
	if err != nil {
		t.Fatalf("expected a post-commit hook to be installed by 'vision init': %v", err)
	}
	if !strings.Contains(string(content), "vision post-commit hook") {
		t.Errorf("expected post-commit hook to contain Vision's marker block, got: %s", content)
	}
	if !strings.Contains(string(content), "internal git-post-commit") {
		t.Errorf("expected post-commit hook to invoke vision's internal git-post-commit entrypoint, got: %s", content)
	}

	// Re-running init must not duplicate Vision's block.
	cmd = exec.Command(binPath, "init")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("vision init (second run): %v (%s)", err, out)
	}
	second, err := os.ReadFile(hookPath)
	if err != nil {
		t.Fatalf("read hook after second init: %v", err)
	}
	if strings.Count(string(second), "vision post-commit hook") != strings.Count(string(content), "vision post-commit hook") {
		t.Errorf("expected repeated 'vision init' to be idempotent for the post-commit hook, got: %s", second)
	}
}

func TestInit_IsIdempotent(t *testing.T) {
	dir := mustGitInitRepo(t)

	for i := 0; i < 2; i++ {
		cmd := exec.Command(binPath, "init")
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("vision init (run %d): %v (%s)", i, err, out)
		}
		if i == 1 && !strings.Contains(string(out), "already initialized") {
			t.Errorf("expected 'already initialized' message on second run, got: %s", out)
		}
	}
}

func TestInit_FromSubdirectory(t *testing.T) {
	dir := mustGitInitRepo(t)
	sub := filepath.Join(dir, "pkg", "nested")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	cmd := exec.Command(binPath, "init")
	cmd.Dir = sub
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("vision init: %v (%s)", err, out)
	}

	if _, err := os.Stat(filepath.Join(dir, ".vision")); err != nil {
		t.Errorf("expected .vision at repository root %s, err=%v", dir, err)
	}
	if _, err := os.Stat(filepath.Join(sub, ".vision")); !os.IsNotExist(err) {
		t.Errorf("did not expect .vision in subdirectory %s", sub)
	}
}

func TestInit_FailsOutsideGitRepository(t *testing.T) {
	dir := t.TempDir()

	cmd := exec.Command(binPath, "init")
	cmd.Dir = dir
	var stderr strings.Builder
	cmd.Stderr = &stderr
	err := cmd.Run()

	exitErr, ok := err.(*exec.ExitError)
	if !ok {
		t.Fatalf("expected non-zero exit error, got: %v", err)
	}
	if exitErr.ExitCode() == 0 {
		t.Errorf("expected non-zero exit code, got 0")
	}
	if stderr.Len() == 0 {
		t.Error("expected an actionable stderr diagnostic")
	}

	if _, err := os.Stat(filepath.Join(dir, ".vision")); !os.IsNotExist(err) {
		t.Errorf("expected no .vision directory to be created in a non-git directory, stat err = %v", err)
	}
}
