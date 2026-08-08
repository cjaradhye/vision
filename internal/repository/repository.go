// Package repository handles Git repository discovery and task lifecycle state.
package repository

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ErrNotAGitRepository is returned by Discover when no .git directory or
// file is found while walking upward from the starting directory.
var ErrNotAGitRepository = errors.New("not a git repository (or any parent up to root)")

// Repository describes the canonical location of a discovered Git working
// tree. RootPath is the absolute, symlink-resolved directory containing the
// .git entry (equivalent to `git rev-parse --show-toplevel`). GitDir is the
// resolved Git directory for that working tree (equivalent to
// `git rev-parse --git-dir`, but made absolute).
type Repository struct {
	RootPath string
	GitDir   string
}

// Discover walks upward from startDir looking for a .git entry, the same way
// `git rev-parse --show-toplevel` locates the working tree root. It supports
// both an ordinary .git directory and a .git file (used by worktrees and
// submodules, which contain a "gitdir: <path>" pointer).
//
// It returns ErrNotAGitRepository if no .git entry is found before reaching
// the filesystem root.
func Discover(startDir string) (*Repository, error) {
	abs, err := filepath.Abs(startDir)
	if err != nil {
		return nil, fmt.Errorf("repository: resolve start directory: %w", err)
	}

	// Resolve symlinks so the canonical root is stable regardless of how the
	// caller reached this directory.
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return nil, fmt.Errorf("repository: resolve start directory: %w", err)
	}

	dir := resolved
	for {
		gitPath := filepath.Join(dir, ".git")
		info, statErr := os.Stat(gitPath)
		if statErr == nil {
			gitDir, gitDirErr := resolveGitDir(gitPath, info)
			if gitDirErr != nil {
				return nil, gitDirErr
			}
			return &Repository{RootPath: dir, GitDir: gitDir}, nil
		}
		if !os.IsNotExist(statErr) {
			return nil, fmt.Errorf("repository: stat %s: %w", gitPath, statErr)
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return nil, ErrNotAGitRepository
		}
		dir = parent
	}
}

// resolveGitDir turns a .git entry (directory or worktree/submodule pointer
// file) into an absolute Git directory path.
func resolveGitDir(gitPath string, info os.FileInfo) (string, error) {
	if info.IsDir() {
		return gitPath, nil
	}

	// .git is a file: worktree or submodule pointer of the form
	// "gitdir: <relative-or-absolute-path>".
	contents, err := os.ReadFile(gitPath)
	if err != nil {
		return "", fmt.Errorf("repository: read %s: %w", gitPath, err)
	}

	const prefix = "gitdir:"
	text := strings.TrimSpace(string(contents))
	if !strings.HasPrefix(text, prefix) {
		return "", fmt.Errorf("repository: %s does not contain a %q pointer", gitPath, prefix)
	}

	target := strings.TrimSpace(text[len(prefix):])
	if !filepath.IsAbs(target) {
		target = filepath.Join(filepath.Dir(gitPath), target)
	}
	return filepath.Clean(target), nil
}
