package integration

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

// repoSnapshot captures everything TestVisionTUI_PerformsNoMutation checks
// before and after driving the TUI: every file's content digest and mtime
// under the repository (which covers Git state under .git, the SQLite
// database and blob directory under .vision, and the tracked working
// tree), plus the CLI-visible facts (`vision status`, `vision history`,
// `vision timeline`, and the raw Git HEAD SHA) that would change if any
// task, evidence, filesystem, or Git mutation occurred.
type repoSnapshot struct {
	files       map[string]fileFingerprint
	gitHEAD     string
	statusOut   string
	historyOut  string
	timelineOut string
}

type fileFingerprint struct {
	digest string
	mtime  time.Time
	size   int64
}

func snapshotRepo(t *testing.T, dir string) repoSnapshot {
	t.Helper()

	files := map[string]fileFingerprint{}
	err := filepath.Walk(dir, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if info.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()

		h := sha256.New()
		if _, err := io.Copy(h, f); err != nil {
			return err
		}
		files[rel] = fileFingerprint{
			digest: hex.EncodeToString(h.Sum(nil)),
			mtime:  info.ModTime(),
			size:   info.Size(),
		}
		return nil
	})
	if err != nil {
		t.Fatalf("snapshot repo %s: %v", dir, err)
	}

	head := exec.Command("git", "-C", dir, "rev-parse", "HEAD")
	headOut, err := head.CombinedOutput()
	if err != nil {
		t.Fatalf("git rev-parse HEAD: %v (%s)", err, headOut)
	}

	return repoSnapshot{
		files:       files,
		gitHEAD:     strings.TrimSpace(string(headOut)),
		statusOut:   runVisionCmd(t, dir, "status"),
		historyOut:  runVisionCmd(t, dir, "history"),
		timelineOut: runVisionCmd(t, dir, "timeline"),
	}
}

// runVisionCmd runs the built vision binary in dir with no stdin input and
// returns its combined stdout+stderr, failing the test on a non-zero exit.
// Distinct from pty_runner_test.go's runVision (which pipes stdin text and
// returns the exit code separately): the read-only commands used for
// before/after snapshots here always expect to succeed.
func runVisionCmd(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command(binPath, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("vision %v: %v (%s)", args, err, out)
	}
	return string(out)
}

func assertSnapshotsIdentical(t *testing.T, before, after repoSnapshot) {
	t.Helper()

	if before.gitHEAD != after.gitHEAD {
		t.Errorf("Git HEAD changed: before=%s after=%s", before.gitHEAD, after.gitHEAD)
	}
	if before.statusOut != after.statusOut {
		t.Errorf("`vision status` output changed:\nbefore:\n%s\nafter:\n%s", before.statusOut, after.statusOut)
	}
	if before.historyOut != after.historyOut {
		t.Errorf("`vision history` output changed:\nbefore:\n%s\nafter:\n%s", before.historyOut, after.historyOut)
	}
	if before.timelineOut != after.timelineOut {
		t.Errorf("`vision timeline` output (event count/content) changed:\nbefore:\n%s\nafter:\n%s", before.timelineOut, after.timelineOut)
	}

	var beforePaths, afterPaths []string
	for p := range before.files {
		beforePaths = append(beforePaths, p)
	}
	for p := range after.files {
		afterPaths = append(afterPaths, p)
	}
	sort.Strings(beforePaths)
	sort.Strings(afterPaths)

	if len(beforePaths) != len(afterPaths) {
		t.Fatalf("file count changed: before=%d after=%d\nbefore=%v\nafter=%v", len(beforePaths), len(afterPaths), beforePaths, afterPaths)
	}
	for i, p := range beforePaths {
		if p != afterPaths[i] {
			t.Fatalf("file set changed: before[%d]=%s after[%d]=%s", i, p, i, afterPaths[i])
		}
	}

	for path, beforeFP := range before.files {
		afterFP, ok := after.files[path]
		if !ok {
			t.Fatalf("file disappeared after TUI navigation: %s", path)
		}
		if beforeFP.digest != afterFP.digest {
			t.Errorf("file content changed (byte-for-byte mismatch): %s", path)
		}
		if beforeFP.size != afterFP.size {
			t.Errorf("file size changed: %s (before=%d after=%d)", path, beforeFP.size, afterFP.size)
		}
		if !beforeFP.mtime.Equal(afterFP.mtime) {
			t.Errorf("file mtime changed (implies a write): %s (before=%s after=%s)", path, beforeFP.mtime, afterFP.mtime)
		}
	}
}

// TestVisionTUI_PerformsNoMutation snapshots the entire fixture repository
// (Git state, the SQLite database, the blob store, and every tracked file's
// mtime/checksum) plus every CLI-visible fact that would change on any
// mutation, drives `vision tui` through a scripted navigation sequence
// (down, down, enter — which loads a task's evidence via query.InspectTask
// — then quit), and asserts the before/after snapshots are byte-for-byte
// and row-for-row identical: capabilities/08-read-only-tui.md's Acceptance
// Scenario 4 and query-export-contract.md's "no key binding... appends
// evidence" rule.
func TestVisionTUI_PerformsNoMutation(t *testing.T) {
	dir, _ := setupInspectionFixture(t)

	before := snapshotRepo(t, dir)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, binPath, "tui")
	cmd.Dir = dir
	// down, down, enter (load+view the first task's timeline), quit.
	cmd.Stdin = strings.NewReader("jj\rq")

	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		t.Fatalf("vision tui did not exit within the timeout; output so far:\n%s", out)
	}
	if err != nil {
		t.Fatalf("vision tui: %v (%s)", err, out)
	}
	// The TUI timeline screen now shows "Events" instead of "== Timeline ==".
	if !strings.Contains(string(out), "Events") {
		t.Fatalf("expected the scripted navigation to reach the timeline screen with 'Events' header, got:\n%s", out)
	}

	after := snapshotRepo(t, dir)
	assertSnapshotsIdentical(t, before, after)
}
