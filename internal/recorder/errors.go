package recorder

import (
	"fmt"
	"os"
	"time"
)

// maxDiagnosticMessageLen bounds each diagnostic line so a pathological
// error message can never grow the diagnostics log unboundedly.
const maxDiagnosticMessageLen = 2000

// Diagnostics writes bounded, best-effort diagnostic lines to a
// repository-local log file. It exists so recorder failures can be
// observed without ever being escalated to a caller that must not be
// blocked (see the constitution's Safe Failure principle).
type Diagnostics struct {
	path string
}

// NewDiagnostics returns a Diagnostics that appends to the file at path
// (typically config.Config.DiagnosticsPath). The file and its parent
// directory are created on first write, not here, so constructing a
// Diagnostics never fails or touches the filesystem.
func NewDiagnostics(path string) *Diagnostics {
	return &Diagnostics{path: path}
}

// Log appends one bounded diagnostic line describing a failed operation.
// Log itself never returns an error and never panics: if the diagnostics
// file cannot be written, the failure is silently dropped rather than
// escalated, because diagnostics are a best-effort side channel, not a
// guaranteed record.
func (d *Diagnostics) Log(op string, err error) {
	if d == nil || err == nil {
		return
	}

	msg := err.Error()
	if len(msg) > maxDiagnosticMessageLen {
		msg = msg[:maxDiagnosticMessageLen] + "...(truncated)"
	}
	line := fmt.Sprintf("%s\t%s\t%s\n", time.Now().UTC().Format(time.RFC3339Nano), op, msg)

	f, openErr := os.OpenFile(d.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if openErr != nil {
		return
	}
	defer f.Close()
	_, _ = f.WriteString(line)
}

// FailOpen runs fn and, if it returns an error, records the failure via
// diag and swallows it, so a caller that must not be blocked by recorder
// problems (e.g. a PTY session or hook ingestion) always continues. diag
// may be nil, in which case the error is simply dropped.
//
// Callers that DO want to observe the error directly (like `vision init`,
// which should visibly fail on real setup problems) should call fn
// directly instead of going through FailOpen.
func FailOpen(diag *Diagnostics, op string, fn func() error) {
	if err := fn(); err != nil {
		diag.Log(op, err)
	}
}
