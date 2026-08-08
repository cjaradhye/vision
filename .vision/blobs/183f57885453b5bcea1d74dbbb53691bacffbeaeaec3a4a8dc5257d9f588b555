package workspace

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Scan enumerates the current workspace at repoRoot and returns a
// deterministic Snapshot together with any per-path limitations
// encountered (paths that could not be read, e.g. a broken symlink or a
// permission-denied file). A limitation for one path never aborts the
// scan of the rest of the workspace: Scan only returns a non-nil error for
// a failure that makes enumeration itself impossible (e.g. git is not
// available), per the constitution's Safe Failure principle.
//
// Path discovery shells out to the real `git` binary — `git ls-files` for
// tracked files and `git ls-files --others --exclude-standard` for
// untracked-but-not-ignored files — rather than reimplementing .gitignore
// matching. Git's own ignore semantics are the source of truth for what
// counts as "in the workspace" of a Git repository, and delegating to it
// is simpler and strictly more correct than a partial from-scratch
// gitignore parser. `.git/` is never listed by these commands, and
// `.vision/` is expected to be gitignored; as defense in depth both
// prefixes are also filtered explicitly below.
func Scan(repoRoot string) (Snapshot, []string, error) {
	entries, limitations, err := scanEntries(repoRoot, nil)
	if err != nil {
		return Snapshot{}, nil, err
	}
	return NewSnapshot(entries), limitations, nil
}

// scanEntries is Scan's shared implementation. If visit is non-nil, it is
// called once per successfully read file with its repo-relative path and
// full contents, so callers (Recorder.Capture) can persist the same bytes
// as a content-addressed blob without a second read of the file.
func scanEntries(repoRoot string, visit func(path string, content []byte)) ([]PathEntry, []string, error) {
	paths, err := listPaths(repoRoot)
	if err != nil {
		return nil, nil, err
	}

	var entries []PathEntry
	var limitations []string
	for _, p := range paths {
		if isSkippedPath(p) {
			continue
		}
		content, err := readRegularFile(filepath.Join(repoRoot, p))
		if err != nil {
			limitations = append(limitations, fmt.Sprintf("%s: %v", p, err))
			continue
		}
		sum := sha256.Sum256(content)
		entries = append(entries, PathEntry{Path: p, Digest: hex.EncodeToString(sum[:])})
		if visit != nil {
			visit(p, content)
		}
	}

	return entries, limitations, nil
}

// isSkippedPath reports whether p (a repo-relative, forward-slash path)
// falls under Vision's own control directories and must never be scanned.
func isSkippedPath(p string) bool {
	return p == ".git" || strings.HasPrefix(p, ".git/") ||
		p == ".vision" || strings.HasPrefix(p, ".vision/")
}

// listPaths returns the union of tracked and untracked-but-not-ignored
// paths in repoRoot, deduplicated, in the order git reports them (Scan
// sorts the final entries, so this order is not itself significant).
func listPaths(repoRoot string) ([]string, error) {
	tracked, err := runGitLines(repoRoot, "ls-files")
	if err != nil {
		return nil, fmt.Errorf("workspace: list tracked files: %w", err)
	}
	untracked, err := runGitLines(repoRoot, "ls-files", "--others", "--exclude-standard")
	if err != nil {
		return nil, fmt.Errorf("workspace: list untracked files: %w", err)
	}

	seen := make(map[string]bool, len(tracked)+len(untracked))
	var out []string
	for _, p := range append(tracked, untracked...) {
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	return out, nil
}

func runGitLines(repoRoot string, args ...string) ([]string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = repoRoot
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	text := strings.TrimRight(stdout.String(), "\n")
	if text == "" {
		return nil, nil
	}
	return strings.Split(text, "\n"), nil
}

// readRegularFile returns the full contents of the regular file at path.
// It returns an error (never panics) for anything that prevents reading
// the file's contents: missing file, permission denied, broken symlink, or
// a non-regular-file entry (socket, device, etc.) — all of which callers
// surface as a per-path limitation rather than a fatal scan failure.
func readRegularFile(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("not a regular file")
	}

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, f); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
