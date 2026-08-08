package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestE2E_WholeStackFailureIsolation is T081: a single active task lives
// through failure injections at every layer of the stack in sequence — a
// workspace-scan failure, a recorder/storage failure during `vision run`, a
// malformed-JSON hook ingestion, and a Git post-commit recording failure —
// and proves the constitution's Safe Failure principle holds cumulatively,
// not just in isolation. Each individual failure mode already has a
// dedicated unit/integration test elsewhere:
//
//   - tests/integration/pty_failure_isolation_test.go: blob store and
//     diagnostics failures during `vision run`.
//   - tests/integration/claude_hooks_test.go:
//     TestClaudeHooksIngest_MalformedJSONProducesNoEventButStillExitsZero.
//   - tests/integration/git_post_commit_test.go:
//     TestGitPostCommit_SurvivesUnwritableStore.
//
// What those don't cover, and what this test adds, is the cross-cutting
// property that a single task's lifecycle survives ALL of these failures
// back to back without ever corrupting state or leaving the task stuck: the
// task can still be stopped cleanly at the end, and every command along the
// way returned its own correct result regardless of what Vision's recording
// layer was doing underneath it.
func TestE2E_WholeStackFailureIsolation(t *testing.T) {
	dir := mustGitInitRepo(t)
	mustVisionInit(t, dir) // installs the local post-commit Git hook (CAP6).

	startOut, code := runVision(t, dir, "", "start", "resilience check")
	if code != 0 {
		t.Fatalf("vision start: exit %d, output: %s", code, startOut)
	}
	taskID := parseStartedTaskID(t, startOut)

	// --- Failure 1: workspace-scan failure (an unreadable file). ---
	// chmod 0 only actually blocks reads for a non-root process; root
	// bypasses Unix permission bits entirely, which would make this
	// injection a no-op rather than a real failure.
	if os.Geteuid() != 0 {
		unreadable := filepath.Join(dir, "unreadable.txt")
		if err := os.WriteFile(unreadable, []byte("secret"), 0o644); err != nil {
			t.Fatalf("write unreadable.txt: %v", err)
		}
		if err := os.Chmod(unreadable, 0o000); err != nil {
			t.Fatalf("chmod unreadable.txt: %v", err)
		}
		t.Cleanup(func() { _ = os.Chmod(unreadable, 0o644) })

		out, runCode := runVisionWithTimeout(t, 15*time.Second, dir, "exit:3\n", "run", "--", fixtureBinPath)
		if runCode != 3 {
			t.Fatalf("vision run during workspace-scan failure: exit %d, want 3 (the wrapped command's own exit code must be unaffected); output: %s", runCode, out)
		}

		// Restore readability before any later workspace scan (below) has
		// to walk the tree again.
		if err := os.Chmod(unreadable, 0o644); err != nil {
			t.Fatalf("restore unreadable.txt permissions: %v", err)
		}
	}

	// --- Failure 2: a recorder/storage failure during `vision run`. The
	// database file is made read-only, so every write the run performs
	// (InsertSession, workspace Capture, FinalizeSession, Append) fails,
	// but SQLite can still be opened read-only and the child must still run
	// to completion with its own exact exit code. ---
	dbPath := filepath.Join(dir, ".vision", "vision.db")
	// SQLite's WAL mode uses two sidecar files (-wal, -shm) alongside the
	// main database file; a read-only vision.db can still cause new
	// sidecar files to be created (inheriting read-only permissions), so
	// every one of the three must be chmod'd back afterward or later
	// writes stay blocked even once vision.db itself is writable again.
	dbPaths := []string{dbPath, dbPath + "-wal", dbPath + "-shm"}
	chmodAll := func(mode os.FileMode) {
		for _, p := range dbPaths {
			_ = os.Chmod(p, mode) // sidecar files may not exist yet; ignore that.
		}
	}
	chmodAll(0o444)
	out, runCode := runVisionWithTimeout(t, 15*time.Second, dir, "echo:still-here\nexit:4\n", "run", "--", fixtureBinPath)
	chmodAll(0o644)
	if runCode != 4 {
		t.Fatalf("vision run during storage failure: exit %d, want 4 (the wrapped command's own exit code must be unaffected); output: %s", runCode, out)
	}
	if !strings.Contains(out, "still-here") {
		t.Errorf("expected the child's own output to still appear despite the storage failure, got: %s", out)
	}

	// --- Failure 3: malformed-JSON hook ingestion. `vision hook ingest`
	// must always exit 0 to its caller regardless of what it was fed. ---
	hookOut, hookCode := runVision(t, dir, "{not valid json", "hook", "ingest")
	if hookCode != 0 {
		t.Fatalf("vision hook ingest (malformed JSON): exit %d, want 0; output: %s", hookCode, hookOut)
	}

	// --- Failure 4: a Git post-commit recording failure. Vision's own
	// store is renamed away for the duration of the commit, but `git
	// commit`'s own success is entirely independent of the post-commit
	// hook's outcome. ---
	renamedDBPath := dbPath + ".away"
	if err := os.Rename(dbPath, renamedDBPath); err != nil {
		t.Fatalf("rename vision.db: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "resilience.txt"), []byte("survived"), 0o644); err != nil {
		t.Fatalf("write resilience.txt: %v", err)
	}
	runGitCmd(t, dir, "add", "-A")
	runGitCmd(t, dir,
		"-c", "user.email=test@vision.local", "-c", "user.name=Vision Test",
		"commit", "-m", "resilience check",
	)
	commitSHA := runGitCmdTrim(t, dir, "rev-parse", "HEAD")
	if err := os.Rename(renamedDBPath, dbPath); err != nil {
		t.Fatalf("restore vision.db: %v", err)
	}

	logOut := runGitCmd(t, dir, "log", "--oneline")
	if !containsAll(logOut, "resilience check") {
		t.Fatalf("expected the commit to be present in git log despite the recording failure, got: %q", logOut)
	}
	if commitSHA == "" {
		t.Fatal("expected a non-empty commit SHA")
	}

	// --- Recovery: after all four injected failures, the task must still
	// be in a normal, stoppable state — nothing above may have corrupted
	// Vision's own state or left the task stuck. ---
	stopOut, stopCode := runVision(t, dir, "", "stop")
	if stopCode != 0 {
		t.Fatalf("vision stop after cascading failures: exit %d, output: %s", stopCode, stopOut)
	}

	historyOut, historyCode := runVision(t, dir, "", "history")
	if historyCode != 0 {
		t.Fatalf("vision history: exit %d, output: %s", historyCode, historyOut)
	}
	if !strings.Contains(historyOut, taskID) {
		t.Errorf("expected `vision history` to still list task %s after cascading failures, got:\n%s", taskID, historyOut)
	}
	if !strings.Contains(historyOut, "stopped") {
		t.Errorf("expected task %s to have reached the stopped state, got:\n%s", taskID, historyOut)
	}
}
