package claudehooks

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFailOpen_SwallowsErrorAndLogsUnderHookOp(t *testing.T) {
	dir := t.TempDir()
	diagPath := filepath.Join(dir, "diagnostics.log")
	diag := NewDiagnostics(diagPath)

	FailOpen(diag, OpParsePayload, func() error {
		return errors.New("boom: invalid json")
	})

	raw, err := os.ReadFile(diagPath)
	if err != nil {
		t.Fatalf("read diagnostics file: %v", err)
	}
	if !strings.Contains(string(raw), OpParsePayload) {
		t.Errorf("diagnostics file %q does not mention op %q", raw, OpParsePayload)
	}
	if !strings.Contains(string(raw), "boom: invalid json") {
		t.Errorf("diagnostics file %q does not mention the error", raw)
	}
}

func TestFailOpen_NoDiagnosticOnSuccess(t *testing.T) {
	dir := t.TempDir()
	diagPath := filepath.Join(dir, "diagnostics.log")
	diag := NewDiagnostics(diagPath)

	FailOpen(diag, OpAppendEvent, func() error { return nil })

	if _, err := os.Stat(diagPath); !os.IsNotExist(err) {
		t.Errorf("expected no diagnostics file to be created on success, stat err = %v", err)
	}
}

func TestFailOpen_AllHookOps_NeverPanicWithNilDiagnostics(t *testing.T) {
	ops := []string{OpReadStdin, OpParsePayload, OpResolveContext, OpPersistBlob, OpAppendEvent}
	for _, op := range ops {
		FailOpen(nil, op, func() error { return errors.New("failure with nil diagnostics") })
	}
}
