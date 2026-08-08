package claudehooks

import "vision/internal/recorder"

// Diagnostics and FailOpen are reused directly from internal/recorder: hook
// ingestion diagnostics are the same bounded, best-effort, repository-local
// log described in recorder/errors.go, just written under hook-specific op
// labels (below) so a diagnostics file makes it obvious which ingestion
// step failed without ever surfacing that failure to Claude Code.
type Diagnostics = recorder.Diagnostics

// NewDiagnostics returns a Diagnostics for hook ingestion, backed by the
// same repository-local diagnostics file recorder.NewDiagnostics uses.
func NewDiagnostics(path string) *Diagnostics {
	return recorder.NewDiagnostics(path)
}

// FailOpen runs fn and, on error, logs it under diag and swallows it. It is
// the single mechanism `vision hook ingest` uses to guarantee that invalid
// JSON, missing context, SQLite errors, and blob errors never become a
// reason to fail the command: every ingestion step is wrapped in FailOpen,
// and command.go's own exit path never inspects whether any of them
// reported a diagnostic.
func FailOpen(diag *Diagnostics, op string, fn func() error) {
	recorder.FailOpen(diag, op, fn)
}

// Diagnostic operation labels for the hook ingestion pipeline (ingest.go,
// normalize.go, correlation.go, command.go), kept together here so the set
// of failure points is easy to audit in one place.
const (
	OpReadStdin      = "hook_ingest: read_stdin"
	OpParsePayload   = "hook_ingest: parse_payload"
	OpResolveContext = "hook_ingest: resolve_context"
	OpPersistBlob    = "hook_ingest: persist_blob"
	OpAppendEvent    = "hook_ingest: append_event"
)
