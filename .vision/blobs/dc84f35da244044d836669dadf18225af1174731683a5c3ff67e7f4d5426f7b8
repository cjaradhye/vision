package workspace

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func initTestRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "-c", "user.email=test@vision.local", "-c", "user.name=Vision Test", "commit", "--allow-empty", "-q", "-m", "init")
	return dir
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

func TestScanTrackedAndUntrackedNotIgnored(t *testing.T) {
	dir := initTestRepo(t)

	writeFile(t, dir, "tracked.txt", "tracked")
	runGit(t, dir, "add", "tracked.txt")
	runGit(t, dir, "-c", "user.email=test@vision.local", "-c", "user.name=Vision Test", "commit", "-q", "-m", "add tracked")

	writeFile(t, dir, "untracked.txt", "untracked")

	snap, limitations, err := Scan(dir)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(limitations) != 0 {
		t.Fatalf("expected no limitations, got %v", limitations)
	}

	if !containsPath(snap, "tracked.txt") {
		t.Error("expected tracked.txt in snapshot")
	}
	if !containsPath(snap, "untracked.txt") {
		t.Error("expected untracked.txt in snapshot")
	}
}

func TestScanExcludesIgnoredFiles(t *testing.T) {
	dir := initTestRepo(t)

	writeFile(t, dir, ".gitignore", "ignored.txt\n")
	runGit(t, dir, "add", ".gitignore")
	runGit(t, dir, "-c", "user.email=test@vision.local", "-c", "user.name=Vision Test", "commit", "-q", "-m", "add gitignore")

	writeFile(t, dir, "ignored.txt", "should not appear")

	snap, _, err := Scan(dir)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if containsPath(snap, "ignored.txt") {
		t.Error("expected ignored.txt to be excluded from snapshot")
	}
}

func TestScanExcludesDotGitAndDotVision(t *testing.T) {
	dir := initTestRepo(t)

	if err := os.MkdirAll(filepath.Join(dir, ".vision"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, filepath.Join(".vision", "vision.db"), "fake db")

	snap, _, err := Scan(dir)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	for _, e := range snap.Paths {
		if e.Path == ".git" || e.Path == ".vision" ||
			len(e.Path) >= 5 && e.Path[:5] == ".git/" ||
			len(e.Path) >= 9 && e.Path[:9] == ".vision/" {
			t.Errorf("expected .git/.vision to be excluded, found %q", e.Path)
		}
	}
}

func TestScanDeterministicTreeDigestForIdenticalContent(t *testing.T) {
	dir1 := initTestRepo(t)
	writeFile(t, dir1, "a.txt", "hello")

	dir2 := initTestRepo(t)
	writeFile(t, dir2, "a.txt", "hello")

	snap1, _, err := Scan(dir1)
	if err != nil {
		t.Fatalf("Scan dir1: %v", err)
	}
	snap2, _, err := Scan(dir2)
	if err != nil {
		t.Fatalf("Scan dir2: %v", err)
	}

	if snap1.TreeDigest != snap2.TreeDigest {
		t.Fatalf("expected identical tree digests for identical content, got %q vs %q", snap1.TreeDigest, snap2.TreeDigest)
	}
}

func writeFile(t *testing.T, dir, rel, content string) {
	t.Helper()
	path := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func containsPath(snap Snapshot, path string) bool {
	for _, e := range snap.Paths {
		if e.Path == path {
			return true
		}
	}
	return false
}
