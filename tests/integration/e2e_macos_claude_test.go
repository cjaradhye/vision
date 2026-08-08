package integration

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"vision/internal/query"
)

// TestE2E_RealClaudeWorkflow is the "real Claude" sub-scenario required by
// T079: it never runs in a normal `go test ./...` invocation. It requires
// both a `claude` binary on PATH and an explicit opt-in environment
// variable, so CI and local development never depend on network access or
// a real Claude Code installation. When both conditions are met, it proves
// the one thing this harness can check about a real `claude` process
// without scripting an actual interactive session (out of scope here,
// since real Claude Code sessions are not scriptable deterministically):
// that `vision run` can wrap the real binary and return its exact exit
// code, exactly like it does for the interactive-cli fixture everywhere
// else in this package.
func TestE2E_RealClaudeWorkflow(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS-only end-to-end scenario")
	}
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		t.Skip("claude binary not found on PATH; skipping real-Claude e2e sub-scenario")
	}
	if os.Getenv("VISION_E2E_REAL_CLAUDE") != "1" {
		t.Skip("VISION_E2E_REAL_CLAUDE not set; skipping real-Claude e2e sub-scenario (opt-in only, may require an authenticated Claude Code session)")
	}

	dir := mustGitInitRepo(t)
	mustVisionInit(t, dir)

	_, code := runVisionWithTimeout(t, 60*time.Second, dir, "", "run", "--", claudePath, "--version")
	if code != 0 {
		t.Fatalf("vision run -- claude --version: exit %d, want 0", code)
	}
}

// TestE2E_FixtureSubstitutedFullWorkflow is the always-on core of T079: the
// complete macOS Vision workflow — init (which installs the post-commit Git
// hook), start, a simulated Claude session (tests/fixtures/interactive-cli
// standing in for `claude`), two `go test ./...` runs against the T078
// fixture module bracketing a human source edit, a real `git commit`, and
// stop — driven entirely through the built `vision` binary, then verified
// through internal/query (the same read-only layer the CLI, exports, and
// TUI all share) rather than by re-implementing evidence assertions against
// raw SQL.
//
// Vision has no dedicated parser that turns `go test` output into a
// structured test-result event — per contracts/event-contract.md, test
// pass/fail evidence is carried by the wrapping `command_finished` event's
// `exit_code` rather than a dedicated `test_result` type, since Vision does
// not derive structured knowledge it hasn't actually parsed (Evidence Over
// Inference). So that is what this test checks: two
// `command_finished` events for the two `go test ./...` invocations, with
// exit codes 1 (failing) then 0 (passing), in chronological order.
func TestE2E_FixtureSubstitutedFullWorkflow(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS-only end-to-end scenario")
	}

	dir, taskID, commitSHA := runE2EFixtureWorkflow(t)

	// --- Verification: the full evidence chain, read back through
	// internal/query exactly as the CLI, exports, and TUI would. ---
	store := openStoreForRepo(t, dir)
	set, err := query.InspectTask(store.DB, store.RepositoryID, taskID)
	if err != nil {
		t.Fatalf("query.InspectTask: %v", err)
	}

	if set.Task == nil || set.Task.Title != "Fix authentication timeout" {
		t.Fatalf("expected task %q, got %+v", "Fix authentication timeout", set.Task)
	}

	// Sessions: the simulated Claude session plus the two `go test` runs.
	if len(set.Sessions) < 3 {
		t.Errorf("expected at least 3 sessions (Claude session + 2 test runs), got %d: %+v", len(set.Sessions), set.Sessions)
	}

	// Two test-run "test results", observed as command_finished exit codes,
	// in chronological order.
	var testExitCodes []int
	for _, entry := range set.Events {
		if entry.Event.EventType != "command_finished" {
			continue
		}
		payload, ok := entry.Event.Payload.(map[string]any)
		if !ok {
			continue
		}
		cmd, _ := payload["command"].(string)
		if cmd != "go" {
			continue
		}
		argsAny, _ := payload["args"].([]any)
		isTest := false
		for _, a := range argsAny {
			if s, ok := a.(string); ok && s == "test" {
				isTest = true
			}
		}
		if !isTest {
			continue
		}
		exitCodeFloat, _ := payload["exit_code"].(float64)
		testExitCodes = append(testExitCodes, int(exitCodeFloat))
	}
	if len(testExitCodes) != 2 {
		t.Fatalf("expected exactly 2 `go test` command_finished events, got %d: %v", len(testExitCodes), testExitCodes)
	}
	if testExitCodes[0] != 1 || testExitCodes[1] != 0 {
		t.Errorf("expected test result exit codes [1, 0] in chronological order, got %v", testExitCodes)
	}

	// File change evidence: the simulated Claude session's file is
	// session-associated (workspace.Label(sessionID != nil)).
	attribution := map[string]string{}
	for _, c := range set.WorkspaceChanges {
		if c.ChangeType == "created" {
			attribution[c.Path] = c.Attribution
		}
	}
	if got, want := attribution["claude_notes.md"], "session-associated"; got != want {
		t.Errorf("claude_notes.md attribution = %q, want %q (all created attributions: %+v)", got, want, attribution)
	}
	if _, ok := attribution["e2e-demo/auth.go"]; !ok {
		t.Errorf("expected a file_change for e2e-demo/auth.go, got created attributions: %+v", attribution)
	}

	// Linked commit evidence.
	var linked bool
	for _, c := range set.Commits {
		if c.CommitSHA == commitSHA {
			linked = true
			if c.TaskID == nil || *c.TaskID != taskID {
				t.Errorf("expected commit %s to be linked to task %s, got task_id %+v", commitSHA, taskID, c.TaskID)
			}
		}
	}
	if !linked {
		t.Fatalf("expected commit %s to be linked to task %s, got commits: %+v", commitSHA, taskID, set.Commits)
	}

	// CLI parity spot-check: `vision inspect <task-id>` surfaces the same
	// commit and task. Full CLI/JSON/Markdown/TUI parity is covered by
	// TestE2E_OutputParity in e2e_output_parity_test.go.
	inspectOut, code := runVision(t, dir, "", "inspect", taskID)
	if code != 0 {
		t.Fatalf("vision inspect: exit %d, output: %s", code, inspectOut)
	}
	if !strings.Contains(inspectOut, commitSHA) {
		t.Errorf("expected `vision inspect %s` to reference commit %s, got:\n%s", taskID, commitSHA, inspectOut)
	}
}

// runE2EFixtureWorkflow drives the complete fixture-substituted workflow
// shared by TestE2E_FixtureSubstitutedFullWorkflow and
// TestE2E_OutputParity (tests/integration/e2e_output_parity_test.go): vision
// init/start, a simulated Claude session, two `go test ./...` runs around a
// human fix, a real git commit, and vision stop. It returns the repository
// directory, the started task's ID, and the linked commit's SHA so callers
// can verify the resulting evidence through whichever surface (CLI,
// internal/query, JSON/Markdown export, TUI) they are testing.
func runE2EFixtureWorkflow(t *testing.T) (dir, taskID, commitSHA string) {
	t.Helper()

	dir = mustGitInitRepo(t)
	mustVisionInit(t, dir) // installs the local post-commit Git hook (CAP6).

	startOut, code := runVision(t, dir, "", "start", "Fix authentication timeout")
	if code != 0 {
		t.Fatalf("vision start: exit %d, output: %s", code, startOut)
	}
	taskID = parseStartedTaskID(t, startOut)

	// --- Step 1 (CAP3/CAP4): a simulated Claude session, standing in for
	// `vision run -- claude`, that writes a file while it is alive so the
	// change is session-associated. ---
	runFixtureSessionWritingFile(t, dir, filepath.Join(dir, "claude_notes.md"), "notes from the simulated Claude session\n")

	// --- Step 2 (CAP1/CAP5): materialize the T078 fixture module with its
	// deliberately-broken source, exactly as a Claude session might have
	// left a small app mid-fix. This is scaffolding, not itself a run under
	// test, so it is written directly rather than through `vision run`. ---
	demoDir := filepath.Join(dir, "e2e-demo")
	installE2EDemoFixture(t, demoDir)
	copyFileT(t, filepath.Join(demoDir, "authfix_broken.go.txt"), filepath.Join(demoDir, "auth.go"))

	// --- Step 3 (CAP3): `vision run -- go test ./...` against the broken
	// fixture module, observing failure. ---
	testOut1, testCode1 := runVisionWithTimeout(t, 30*time.Second, demoDir, "", "run", "--", "go", "test", "./...")
	if testCode1 != 1 {
		t.Fatalf("first `vision run -- go test ./...` exit code = %d, want 1 (failing test); output:\n%s", testCode1, testOut1)
	}
	if !strings.Contains(testOut1, "FAIL") {
		t.Errorf("expected the first test run's own output to show FAIL, got:\n%s", testOut1)
	}

	// --- Step 4: the human fix. A direct file edit, not wrapped by
	// `vision run`, standing in for a developer editing code between two
	// tool invocations. ---
	copyFileT(t, filepath.Join(demoDir, "authfix_fixed.go.txt"), filepath.Join(demoDir, "auth.go"))

	// --- Step 5 (CAP3): `vision run -- go test ./...` again, observing
	// success. ---
	testOut2, testCode2 := runVisionWithTimeout(t, 30*time.Second, demoDir, "", "run", "--", "go", "test", "./...")
	if testCode2 != 0 {
		t.Fatalf("second `vision run -- go test ./...` exit code = %d, want 0 (passing test); output:\n%s", testCode2, testOut2)
	}
	if !strings.Contains(testOut2, "ok") {
		t.Errorf("expected the second test run's own output to show ok, got:\n%s", testOut2)
	}

	// --- Step 6 (CAP6): a real Git commit, linked by the post-commit hook
	// `vision init` already installed. ---
	runGitCmd(t, dir, "add", "-A")
	runGitCmd(t, dir,
		"-c", "user.email=test@vision.local", "-c", "user.name=Vision Test",
		"commit", "-m", "Fix authentication timeout",
	)
	commitSHA = runGitCmdTrim(t, dir, "rev-parse", "HEAD")

	if out, code := runVision(t, dir, "", "stop"); code != 0 {
		t.Fatalf("vision stop: exit %d, output: %s", code, out)
	}

	return dir, taskID, commitSHA
}

// parseStartedTaskID extracts the task_id vision start prints:
// `Started task "..." (task_id).`
func parseStartedTaskID(t *testing.T, startOut string) string {
	t.Helper()
	openParen := strings.LastIndex(startOut, "(")
	closeParen := strings.LastIndex(startOut, ")")
	if openParen < 0 || closeParen <= openParen {
		t.Fatalf("could not parse task_id out of start output: %q", startOut)
	}
	return startOut[openParen+1 : closeParen]
}

// runFixtureSessionWritingFile drives `vision run -- <interactive-cli
// fixture>` interactively, writing path with content while the session is
// still alive (so the change falls strictly between the run's before/after
// workspace snapshots and is session-associated), then exits the fixture
// cleanly.
func runFixtureSessionWritingFile(t *testing.T, dir, path, content string) {
	t.Helper()

	cmd := exec.Command(binPath, "run", "--", fixtureBinPath)
	cmd.Dir = dir
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatalf("StdinPipe: %v", err)
	}
	outPipe, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("StdoutPipe: %v", err)
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("start vision run: %v", err)
	}

	// Give the synchronous "before" snapshot time to complete before the
	// file is written, matching the pattern in
	// TestWorkspaceCLIWiring_StartRunStopProducesAttributedFileChanges.
	time.Sleep(200 * time.Millisecond)

	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}

	if _, err := stdin.Write([]byte("exit:0\n")); err != nil {
		t.Fatalf("write exit command: %v", err)
	}
	_ = stdin.Close()

	done := make(chan error, 1)
	go func() {
		buf := make([]byte, 4096)
		for {
			_, rerr := outPipe.Read(buf)
			if rerr != nil {
				break
			}
		}
		done <- cmd.Wait()
	}()

	select {
	case waitErr := <-done:
		if waitErr != nil {
			t.Fatalf("vision run (simulated Claude session): %v", waitErr)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("vision run (simulated Claude session) did not complete within 15s")
	}
}

// installE2EDemoFixture copies the T078 fixture module
// (tests/fixtures/e2e-demo) into destDir, minus the README (irrelevant to
// the test run).
func installE2EDemoFixture(t *testing.T, destDir string) {
	t.Helper()
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", destDir, err)
	}
	srcDir := filepath.Join(mustModuleRoot(), "..", "..", "tests", "fixtures", "e2e-demo")
	for _, name := range []string{"go.mod", "auth_test.go", "authfix_broken.go.txt", "authfix_fixed.go.txt"} {
		copyFileT(t, filepath.Join(srcDir, name), filepath.Join(destDir, name))
	}
}

// copyFileT copies src to dst, failing the test on any error.
func copyFileT(t *testing.T, src, dst string) {
	t.Helper()
	content, err := os.ReadFile(src)
	if err != nil {
		t.Fatalf("read %s: %v", src, err)
	}
	if err := os.WriteFile(dst, content, 0o644); err != nil {
		t.Fatalf("write %s: %v", dst, err)
	}
}
