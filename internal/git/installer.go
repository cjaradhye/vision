package git

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const postCommitHookName = "post-commit"

// visionMarkerBegin/visionMarkerEnd delimit Vision's own block within a
// post-commit hook script. InstallPostCommitHook uses the begin marker to
// detect whether Vision's block is already present (idempotent install)
// and to know it must never overwrite content outside that block.
const (
	visionMarkerBegin = "# >>> vision post-commit hook >>>"
	visionMarkerEnd   = "# <<< vision post-commit hook <<<"
)

// InstallPostCommitHook writes (or updates) gitDir/hooks/post-commit so it
// invokes `<visionBinary> internal git-post-commit` after Git finishes a
// commit.
//
// The install is non-destructive, matching the Claude-hook installer
// pattern used for hooks/settings.json in Phase 5
// (internal/claudehooks/installer.go): if a post-commit hook already
// exists and does not already contain Vision's marker block, its existing
// content is preserved verbatim and Vision's own block is appended after
// it, so any pre-existing hook keeps running exactly as it did before —
// Vision's hook chains onto it rather than replacing it. If Vision's block
// is already present, InstallPostCommitHook is a no-op (safe to call
// repeatedly).
//
// InstallPostCommitHook never modifies Git's own configuration (it never
// touches .git/config or runs `git config`); it only ever writes the hook
// script file itself, and the installed line ends in `|| true` so even an
// unexpected non-zero exit from Vision's own hook entrypoint can never
// fail the commit (defense in depth on top of the entrypoint's own
// always-exit-0 guarantee).
func InstallPostCommitHook(gitDir, visionBinary string) error {
	hooksDir := filepath.Join(gitDir, "hooks")
	if err := os.MkdirAll(hooksDir, 0o755); err != nil {
		return fmt.Errorf("git: create hooks directory: %w", err)
	}
	hookPath := filepath.Join(hooksDir, postCommitHookName)

	existing, err := os.ReadFile(hookPath)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("git: read existing post-commit hook: %w", err)
	}
	existingText := string(existing)

	if strings.Contains(existingText, visionMarkerBegin) {
		return nil
	}

	block := visionBlock(visionBinary)

	var content string
	if strings.TrimSpace(existingText) == "" {
		content = "#!/bin/sh\n" + block
	} else {
		content = existingText
		if !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
		content += block
	}

	tmp, err := os.CreateTemp(hooksDir, ".tmp-post-commit-*")
	if err != nil {
		return fmt.Errorf("git: create temp hook file: %w", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath) // no-op once renamed

	if _, err := tmp.WriteString(content); err != nil {
		tmp.Close()
		return fmt.Errorf("git: write temp hook file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("git: close temp hook file: %w", err)
	}
	if err := os.Chmod(tmpPath, 0o755); err != nil {
		return fmt.Errorf("git: chmod hook file: %w", err)
	}
	if err := os.Rename(tmpPath, hookPath); err != nil {
		return fmt.Errorf("git: place hook file: %w", err)
	}
	return nil
}

// visionBlock renders Vision's own marker-delimited post-commit block that
// invokes visionBinary's internal hook entrypoint.
func visionBlock(visionBinary string) string {
	return visionMarkerBegin + "\n" +
		"\"" + visionBinary + "\" internal git-post-commit || true\n" +
		visionMarkerEnd + "\n"
}

// HasVisionHook reports whether gitDir's post-commit hook already contains
// Vision's own block, for tests and diagnostics.
func HasVisionHook(gitDir string) (bool, error) {
	content, err := os.ReadFile(filepath.Join(gitDir, "hooks", postCommitHookName))
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	return strings.Contains(string(content), visionMarkerBegin), nil
}
