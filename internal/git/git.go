// Package git observes local Git repository state (current branch, HEAD
// commit) and installs a repository-local post-commit hook that links
// completed commits to Vision's evidence log, without ever touching Git's
// own configuration or rewriting commit history.
package git

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// ErrGitNotFound is returned by LookPath when no `git` binary can be
// located on PATH.
var ErrGitNotFound = errors.New("git: git binary not found on PATH")

// LookPath locates the `git` binary on PATH. Vision shells out to the real
// Git binary for every repository observation rather than reimplementing
// any part of Git, so its own semantics (refs, ignore rules, commit
// metadata) are always authoritative.
func LookPath() (string, error) {
	path, err := exec.LookPath("git")
	if err != nil {
		return "", ErrGitNotFound
	}
	return path, nil
}

// run executes `git <args...>` with its working directory set to repoRoot
// and returns trimmed stdout. It never mutates repository state itself;
// callers only ever pass read-only git subcommands (rev-parse, show,
// ls-files).
func run(repoRoot string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = repoRoot
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(stdout.String()), nil
}

// CurrentBranch returns the name of the currently checked-out branch in
// repoRoot (equivalent to `git rev-parse --abbrev-ref HEAD`). In a detached
// HEAD state this returns the literal string "HEAD", matching git's own
// behavior; Vision records exactly what git reports, never a guess.
func CurrentBranch(repoRoot string) (string, error) {
	return run(repoRoot, "rev-parse", "--abbrev-ref", "HEAD")
}

// HeadSHA returns the full SHA of the current HEAD commit in repoRoot
// (equivalent to `git rev-parse HEAD`).
func HeadSHA(repoRoot string) (string, error) {
	return run(repoRoot, "rev-parse", "HEAD")
}

// CommitTime returns the committer timestamp of sha in repoRoot, as
// recorded by Git itself (equivalent to `git show -s --format=%cI <sha>`).
// This is read-only observation of Git's own metadata; Vision never
// invents or estimates a commit time.
func CommitTime(repoRoot, sha string) (time.Time, error) {
	out, err := run(repoRoot, "show", "-s", "--format=%cI", sha)
	if err != nil {
		return time.Time{}, err
	}
	t, err := time.Parse(time.RFC3339, out)
	if err != nil {
		return time.Time{}, fmt.Errorf("git: parse commit time %q: %w", out, err)
	}
	return t, nil
}
