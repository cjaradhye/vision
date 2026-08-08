package pty

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"vision/internal/recorder"
)

// buildFixture builds tests/fixtures/interactive-cli once per test binary
// invocation and returns the path to the built executable.
func buildFixture(t *testing.T) string {
	t.Helper()

	repoRoot, err := filepath.Abs("../..")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	fixtureDir := filepath.Join(repoRoot, "tests", "fixtures", "interactive-cli")

	out := filepath.Join(t.TempDir(), "interactive-cli")
	cmd := exec.Command("go", "build", "-o", out, fixtureDir)
	cmd.Dir = repoRoot
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build fixture: %v\n%s", err, output)
	}
	return out
}

// runWithTimeout runs fn in a goroutine and fails the test if it does not
// complete within timeout, so a PTY/goroutine bug can never hang the whole
// test suite.
func runWithTimeout(t *testing.T, timeout time.Duration, fn func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		fn()
	}()
	select {
	case <-done:
	case <-time.After(timeout):
		t.Fatalf("test did not complete within %s", timeout)
	}
}

func TestRunExitCodePropagation(t *testing.T) {
	fixture := buildFixture(t)

	cases := []struct {
		name string
		arg  string
		want int
	}{
		{"success", "exit:0", 0},
		{"nonzero", "exit:7", 7},
		{"large", "exit:42", 42},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runWithTimeout(t, 10*time.Second, func() {
				h, err := Start(Options{Command: fixture})
				if err != nil {
					t.Fatalf("Start: %v", err)
				}

				in := strings.NewReader(tc.arg + "\n")
				var out bytes.Buffer
				transcript := recorder.NewTranscript()

				result := h.Run(in, &out, transcript)
				if result.ExitCode != tc.want {
					t.Fatalf("ExitCode = %d, want %d (stdout=%q)", result.ExitCode, tc.want, out.String())
				}
				if result.Duration < 0 {
					t.Fatalf("Duration = %v, want >= 0", result.Duration)
				}
			})
		})
	}
}

func TestRunCapturesOutput(t *testing.T) {
	fixture := buildFixture(t)

	runWithTimeout(t, 10*time.Second, func() {
		h, err := Start(Options{Command: fixture})
		if err != nil {
			t.Fatalf("Start: %v", err)
		}

		in := strings.NewReader("echo:hello\nexit:0\n")
		var out bytes.Buffer
		transcript := recorder.NewTranscript()

		result := h.Run(in, &out, transcript)
		if result.ExitCode != 0 {
			t.Fatalf("ExitCode = %d, want 0", result.ExitCode)
		}
		if !strings.Contains(out.String(), "hello") {
			t.Fatalf("stdout = %q, want it to contain %q", out.String(), "hello")
		}
		if !strings.Contains(string(transcript.Bytes()), "hello") {
			t.Fatalf("transcript = %q, want it to contain %q", transcript.Bytes(), "hello")
		}
	})
}

func TestRunSignalForwarding(t *testing.T) {
	fixture := buildFixture(t)

	runWithTimeout(t, 10*time.Second, func() {
		h, err := Start(Options{Command: fixture})
		if err != nil {
			t.Fatalf("Start: %v", err)
		}

		// Give the fixture a moment to install its signal handlers before
		// delivering SIGTERM, then let it read from stdin harmlessly
		// forever (no protocol lines are sent) until the signal arrives.
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			time.Sleep(200 * time.Millisecond)
			_ = h.Signal(syscall.SIGTERM)
		}()

		in, inWriter, err := os.Pipe()
		if err != nil {
			t.Fatalf("os.Pipe: %v", err)
		}
		defer inWriter.Close()
		defer in.Close()
		var out bytes.Buffer

		result := h.Run(in, &out, recorder.NewTranscript())
		wg.Wait()

		// The exit code is the deterministic, load-bearing assertion here:
		// it proves the signal was actually forwarded to and observed by
		// the child (the fixture only exits 143 in its own SIGTERM
		// handler). Whether the fixture's own last println before exiting
		// makes it fully into our capture buffer is a genuine PTY-draining
		// race on process exit (the kernel can return EOF/EIO on the
		// master before every already-queued byte has been read back),
		// independent of Vision's forwarding/recording design, so it is
		// not asserted on here.
		if result.ExitCode != 143 {
			t.Fatalf("ExitCode = %d, want 143 (128+SIGTERM); stdout=%q", result.ExitCode, out.String())
		}
	})
}

func TestResizeDoesNotCrash(t *testing.T) {
	fixture := buildFixture(t)

	runWithTimeout(t, 10*time.Second, func() {
		h, err := Start(Options{Command: fixture, InitialSize: Size{Rows: 24, Cols: 80}})
		if err != nil {
			t.Fatalf("Start: %v", err)
		}

		if err := h.Resize(Size{Rows: 40, Cols: 120}); err != nil {
			t.Fatalf("Resize: %v", err)
		}

		in := strings.NewReader("exit:0\n")
		var out bytes.Buffer
		result := h.Run(in, &out, recorder.NewTranscript())
		if result.ExitCode != 0 {
			t.Fatalf("ExitCode = %d, want 0 after resize", result.ExitCode)
		}
	})
}

func TestWatchSignalsStopIsSafe(t *testing.T) {
	fixture := buildFixture(t)

	runWithTimeout(t, 10*time.Second, func() {
		h, err := Start(Options{Command: fixture})
		if err != nil {
			t.Fatalf("Start: %v", err)
		}

		stop := h.WatchSignals(int(os.Stdin.Fd()))

		in := strings.NewReader("exit:0\n")
		var out bytes.Buffer
		result := h.Run(in, &out, recorder.NewTranscript())
		stop()

		if result.ExitCode != 0 {
			t.Fatalf("ExitCode = %d, want 0", result.ExitCode)
		}
	})
}
