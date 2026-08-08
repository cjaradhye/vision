package repository

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func mustGitInit(t *testing.T, dir string) {
	t.Helper()
	cmd := exec.Command("git", "init", "-q", dir)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init %s: %v (%s)", dir, err, out)
	}
}

func TestDiscover_AtRepositoryRoot(t *testing.T) {
	dir := t.TempDir()
	mustGitInit(t, dir)

	repo, err := Discover(dir)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}

	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatalf("EvalSymlinks: %v", err)
	}
	if repo.RootPath != resolved {
		t.Errorf("RootPath = %q, want %q", repo.RootPath, resolved)
	}
	if repo.GitDir != filepath.Join(resolved, ".git") {
		t.Errorf("GitDir = %q, want %q", repo.GitDir, filepath.Join(resolved, ".git"))
	}
}

func TestDiscover_FromSubdirectory(t *testing.T) {
	dir := t.TempDir()
	mustGitInit(t, dir)

	sub := filepath.Join(dir, "a", "b", "c")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	repo, err := Discover(sub)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}

	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatalf("EvalSymlinks: %v", err)
	}
	if repo.RootPath != resolved {
		t.Errorf("RootPath = %q, want %q", repo.RootPath, resolved)
	}
}

func TestDiscover_NonGitDirectory(t *testing.T) {
	dir := t.TempDir()

	_, err := Discover(dir)
	if err == nil {
		t.Fatal("expected error for non-git directory, got nil")
	}
}
