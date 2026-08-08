package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func initTestRepo(t *testing.T) (repoRoot, gitDir string) {
	t.Helper()
	dir := t.TempDir()
	cmd := exec.Command("git", "init", "-q")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	return dir, filepath.Join(dir, ".git")
}

func TestInstallPostCommitHookFreshRepo(t *testing.T) {
	_, gitDir := initTestRepo(t)

	if err := InstallPostCommitHook(gitDir, "/usr/local/bin/vision"); err != nil {
		t.Fatalf("InstallPostCommitHook: %v", err)
	}

	installed, err := HasVisionHook(gitDir)
	if err != nil {
		t.Fatalf("HasVisionHook: %v", err)
	}
	if !installed {
		t.Fatal("expected Vision's hook block to be installed")
	}

	info, err := os.Stat(filepath.Join(gitDir, "hooks", "post-commit"))
	if err != nil {
		t.Fatalf("stat hook: %v", err)
	}
	if info.Mode()&0o111 == 0 {
		t.Fatal("expected post-commit hook to be executable")
	}
}

func TestInstallPostCommitHookChainsExistingHook(t *testing.T) {
	_, gitDir := initTestRepo(t)
	hooksDir := filepath.Join(gitDir, "hooks")
	if err := os.MkdirAll(hooksDir, 0o755); err != nil {
		t.Fatal(err)
	}

	existing := "#!/bin/sh\necho 'existing hook ran' >> " + filepath.Join(hooksDir, "marker.log") + "\n"
	hookPath := filepath.Join(hooksDir, "post-commit")
	if err := os.WriteFile(hookPath, []byte(existing), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := InstallPostCommitHook(gitDir, "/usr/local/bin/vision"); err != nil {
		t.Fatalf("InstallPostCommitHook: %v", err)
	}

	content, err := os.ReadFile(hookPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(content)

	if !strings.Contains(text, "existing hook ran") {
		t.Fatal("expected pre-existing hook content to be preserved")
	}
	if !strings.Contains(text, visionMarkerBegin) {
		t.Fatal("expected Vision's hook block to be appended")
	}
	if !strings.Contains(text, "internal git-post-commit") {
		t.Fatal("expected Vision's hook invocation to be present")
	}
}

func TestInstallPostCommitHookIdempotent(t *testing.T) {
	_, gitDir := initTestRepo(t)

	if err := InstallPostCommitHook(gitDir, "/usr/local/bin/vision"); err != nil {
		t.Fatalf("first install: %v", err)
	}
	first, err := os.ReadFile(filepath.Join(gitDir, "hooks", "post-commit"))
	if err != nil {
		t.Fatal(err)
	}

	if err := InstallPostCommitHook(gitDir, "/usr/local/bin/vision"); err != nil {
		t.Fatalf("second install: %v", err)
	}
	second, err := os.ReadFile(filepath.Join(gitDir, "hooks", "post-commit"))
	if err != nil {
		t.Fatal(err)
	}

	if string(first) != string(second) {
		t.Fatal("expected re-installing to be a no-op")
	}
}
