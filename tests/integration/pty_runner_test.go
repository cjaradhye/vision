package integration

import (
	"database/sql"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	_ "modernc.org/sqlite" // registers the "sqlite" driver used to inspect vision.db directly
)

// runVision runs the built vision binary in dir with stdinText piped to
// its stdin, and returns combined stdout+stderr and the exit code.
func runVision(t *testing.T, dir, stdinText string, args ...string) (output string, exitCode int) {
	t.Helper()
	cmd := exec.Command(binPath, args...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(stdinText)
	out, err := cmd.CombinedOutput()
	if err == nil {
		return string(out), 0
	}
	if exitErr, ok := err.(*exec.ExitError); ok {
		return string(out), exitErr.ExitCode()
	}
	t.Fatalf("run vision %v: %v (output: %s)", args, err, out)
	return "", -1
}

// runVisionWithTimeout drives runVision on a goroutine and fails the test
// rather than hanging forever if a PTY/goroutine bug deadlocks it.
func runVisionWithTimeout(t *testing.T, timeout time.Duration, dir, stdinText string, args ...string) (output string, exitCode int) {
	t.Helper()
	type result struct {
		output   string
		exitCode int
	}
	done := make(chan result, 1)
	go func() {
		out, code := runVision(t, dir, stdinText, args...)
		done <- result{out, code}
	}()
	select {
	case r := <-done:
		return r.output, r.exitCode
	case <-time.After(timeout):
		t.Fatalf("vision %v did not complete within %s", args, timeout)
		return "", -1
	}
}

func TestRunPropagatesExitCode(t *testing.T) {
	dir := mustGitInitRepo(t)
	mustVisionInit(t, dir)

	for _, tc := range []struct {
		name string
		want int
	}{
		{"success", 0},
		{"failure", 7},
	} {
		t.Run(tc.name, func(t *testing.T) {
			arg := "exit:" + itoa(tc.want)
			_, code := runVisionWithTimeout(t, 15*time.Second, dir, arg+"\n", "run", "--", fixtureBinPath)
			if code != tc.want {
				t.Fatalf("vision run exit code = %d, want %d", code, tc.want)
			}

			// Direct comparison: running the fixture straight, without
			// Vision wrapping it, must produce the identical exit code.
			directCmd := exec.Command(fixtureBinPath)
			directCmd.Stdin = strings.NewReader(arg + "\n")
			directErr := directCmd.Run()
			directCode := 0
			if directErr != nil {
				exitErr, ok := directErr.(*exec.ExitError)
				if !ok {
					t.Fatalf("direct run: %v", directErr)
				}
				directCode = exitErr.ExitCode()
			}
			if directCode != tc.want {
				t.Fatalf("direct fixture exit code = %d, want %d", directCode, tc.want)
			}
		})
	}
}

func TestRunCapturesByteFidelity(t *testing.T) {
	dir := mustGitInitRepo(t)
	mustVisionInit(t, dir)

	stdin := "binary:64\nlongline:5000\nnonewline:tail-no-newline\nexit:0\n"
	_, code := runVisionWithTimeout(t, 15*time.Second, dir, stdin, "run", "--", fixtureBinPath)
	if code != 0 {
		t.Fatalf("vision run exit code = %d, want 0", code)
	}

	digest, exitCode := latestSessionBlobAndExit(t, dir)
	if exitCode != 0 {
		t.Fatalf("recorded exit_code = %d, want 0", exitCode)
	}
	if digest == "" {
		t.Fatalf("expected a non-empty pty_blob_digest")
	}

	transcript := readBlob(t, dir, digest)

	wantLongLine := strings.Repeat("x", 5000)
	if !strings.Contains(transcript, wantLongLine) {
		t.Errorf("transcript missing the 5000-byte long line")
	}
	if !strings.Contains(transcript, "tail-no-newline") {
		t.Errorf("transcript missing the no-trailing-newline output")
	}
	// binary:64 writes bytes 0x00..0x3F verbatim from the child's
	// perspective. A real PTY's line discipline (ONLCR) translates every
	// outgoing 0x0A into 0x0D 0x0A before Vision ever sees it on the
	// master fd, exactly as a real terminal would; Vision's own capture
	// must not do any *additional* line-based rewriting on top of that,
	// so the expected bytes below apply the same terminal-driver
	// translation before comparing.
	var wantBinary []byte
	for i := 0; i < 64; i++ {
		b := byte(i)
		if b == '\n' {
			wantBinary = append(wantBinary, '\r', '\n')
			continue
		}
		wantBinary = append(wantBinary, b)
	}
	if !strings.Contains(transcript, string(wantBinary)) {
		t.Errorf("transcript does not contain the exact 64 binary bytes (with expected terminal-driver newline translation)")
	}
}

func TestRunRecordsDurationAndLifecycleEvents(t *testing.T) {
	dir := mustGitInitRepo(t)
	mustVisionInit(t, dir)

	_, code := runVisionWithTimeout(t, 15*time.Second, dir, "exit:0\n", "run", "--", fixtureBinPath)
	if code != 0 {
		t.Fatalf("vision run exit code = %d, want 0", code)
	}

	db := openVisionDB(t, dir)
	defer db.Close()

	var startedAt, endedAt string
	if err := db.QueryRow(`SELECT started_at, ended_at FROM sessions ORDER BY started_at DESC LIMIT 1`).Scan(&startedAt, &endedAt); err != nil {
		t.Fatalf("query session times: %v", err)
	}
	start, err := time.Parse(time.RFC3339Nano, startedAt)
	if err != nil {
		t.Fatalf("parse started_at: %v", err)
	}
	end, err := time.Parse(time.RFC3339Nano, endedAt)
	if err != nil {
		t.Fatalf("parse ended_at: %v", err)
	}
	if !end.After(start) && end != start {
		t.Errorf("ended_at (%s) should not precede started_at (%s)", endedAt, startedAt)
	}

	rows, err := db.Query(`SELECT event_type FROM events ORDER BY sequence`)
	if err != nil {
		t.Fatalf("query events: %v", err)
	}
	defer rows.Close()
	var types []string
	for rows.Next() {
		var et string
		if err := rows.Scan(&et); err != nil {
			t.Fatalf("scan event_type: %v", err)
		}
		types = append(types, et)
	}
	want := []string{"session_started", "command_started", "command_finished", "session_ended"}
	for _, w := range want {
		found := false
		for _, got := range types {
			if got == w {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected event type %q among recorded events, got %v", w, types)
		}
	}
}

// itoa avoids pulling in strconv just for this small conversion.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func openVisionDB(t *testing.T, dir string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(dir, ".vision", "vision.db"))
	if err != nil {
		t.Fatalf("open vision.db: %v", err)
	}
	return db
}

func latestSessionBlobAndExit(t *testing.T, dir string) (digest string, exitCode int) {
	t.Helper()
	db := openVisionDB(t, dir)
	defer db.Close()

	var nullableDigest sql.NullString
	if err := db.QueryRow(
		`SELECT pty_blob_digest, exit_code FROM sessions ORDER BY started_at DESC LIMIT 1`,
	).Scan(&nullableDigest, &exitCode); err != nil {
		t.Fatalf("query latest session: %v", err)
	}
	return nullableDigest.String, exitCode
}

func readBlob(t *testing.T, dir, digest string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(dir, ".vision", "blobs", digest))
	if err != nil {
		t.Fatalf("read blob %s: %v", digest, err)
	}
	return string(content)
}

// TestRunForwardsSIGTERMAndSurvivesResize proves signal delivery reaches
// the wrapped child through the full `vision run` CLI path (not just the
// internal/pty package directly), and that sending a resize signal along
// the way never crashes or corrupts the session. Resize delivery itself is
// best-effort here (signal timing across process boundaries can be flaky
// under CI load); the test only requires that Vision does not crash and
// still reports the child's exact signal-terminated exit status.
func TestRunForwardsSIGTERMAndSurvivesResize(t *testing.T) {
	dir := mustGitInitRepo(t)
	mustVisionInit(t, dir)

	cmd := exec.Command(binPath, "run", "--", fixtureBinPath)
	cmd.Dir = dir
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatalf("StdinPipe: %v", err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}

	// Best-effort resize: never fail the test on delivery flakiness.
	_ = cmd.Process.Signal(syscall.SIGWINCH)

	time.Sleep(200 * time.Millisecond)
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatalf("send SIGTERM: %v", err)
	}
	_ = stdin.Close()

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	select {
	case waitErr := <-done:
		exitCode := 0
		if waitErr != nil {
			exitErr, ok := waitErr.(*exec.ExitError)
			if !ok {
				t.Fatalf("vision run: %v", waitErr)
			}
			exitCode = exitErr.ExitCode()
		}
		// The fixture's SIGTERM handler exits 143 (128+SIGTERM); Vision
		// must propagate that exact status.
		if exitCode != 143 {
			t.Fatalf("vision run exit code = %d, want 143 (128+SIGTERM)", exitCode)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("vision run did not exit within 15s of SIGTERM")
	}
}
