package recorder

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiagnostics_LogWritesBoundedLine(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "diagnostics.log")
	diag := NewDiagnostics(path)

	diag.Log("test_op", errors.New("something went wrong"))

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if !strings.Contains(string(content), "test_op") {
		t.Errorf("expected log to contain op name, got: %s", content)
	}
	if !strings.Contains(string(content), "something went wrong") {
		t.Errorf("expected log to contain error message, got: %s", content)
	}
}

func TestDiagnostics_LogIgnoresNilError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "diagnostics.log")
	diag := NewDiagnostics(path)

	diag.Log("test_op", nil)

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("expected no diagnostics file to be created for a nil error, stat err = %v", err)
	}
}

func TestDiagnostics_LogTruncatesLongMessages(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "diagnostics.log")
	diag := NewDiagnostics(path)

	longMsg := strings.Repeat("x", maxDiagnosticMessageLen*2)
	diag.Log("test_op", errors.New(longMsg))

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if len(content) >= len(longMsg) {
		t.Errorf("expected log line to be bounded, got length %d", len(content))
	}
	if !strings.Contains(string(content), "truncated") {
		t.Errorf("expected truncation marker, got: %s", content)
	}
}

func TestFailOpen_SwallowsError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "diagnostics.log")
	diag := NewDiagnostics(path)

	called := false
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("FailOpen must not panic or propagate the error, got panic: %v", r)
			}
		}()
		FailOpen(diag, "risky_op", func() error {
			called = true
			return errors.New("boom")
		})
	}()

	if !called {
		t.Error("expected fn to be called")
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if !strings.Contains(string(content), "risky_op") {
		t.Errorf("expected diagnostics to record the operation, got: %s", content)
	}
}

func TestFailOpen_NoDiagnosticOnSuccess(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "diagnostics.log")
	diag := NewDiagnostics(path)

	FailOpen(diag, "ok_op", func() error { return nil })

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("expected no diagnostics file when fn succeeds, stat err = %v", err)
	}
}

func TestFailOpen_NilDiagnosticsDoesNotPanic(t *testing.T) {
	FailOpen(nil, "ok_op", func() error { return errors.New("boom") })
}
