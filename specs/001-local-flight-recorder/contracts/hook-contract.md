# Claude Code Hook and Session Correlation Contract

## Supported Hook Boundary

Vision consumes documented Claude Code hook invocations for prompt submission, tool pre-use,
tool post-use, tool failures, file changes, permission decisions, session start, and session
end. The configured hook command receives the documented JSON payload on standard input.
Vision does not read undocumented Claude Code files or local logs.

## Vision-Owned Correlation Context

When `vision run -- claude` starts, Vision creates a `session_id`, associates it with the
active `task_id`, and passes the following Vision-owned environment values to the child
process and its documented hook commands:

- `VISION_REPOSITORY_ID`
- `VISION_TASK_ID`
- `VISION_SESSION_ID`
- `VISION_HOOK_INGEST=1`

The hook ingestion command reads JSON from stdin and records the inherited IDs when present.
The context is not a claim about Claude Code internals; it is process context owned by Vision.

If the IDs are absent, malformed, stale, or ambiguous, Vision stores the original payload as
an uncorrelated hook event with `session_id: null` and does not guess a relationship.

## Preservation and Normalization

- The exact input JSON bytes are preserved in a `hook-json` content-addressed blob whenever
  persistence succeeds.
- Known event types receive a normalized `event_type`, `actor`, `status`, and typed payload.
- Unknown event types become `hook_unknown` while retaining the original type string in the
  payload.
- Unknown fields are retained in the original JSON and are not discarded by normalization.
- Hook timestamps are recorded as received/observed metadata; event ordering uses Vision's
  append sequence and does not assume hook delivery order.

## Fail-Open Rules

- Invalid JSON, unknown event types, missing context, SQLite errors, and blob errors MUST NOT
  block Claude Code or PTY capture.
- The hook command returns success to Claude Code after bounded local handling or diagnostic
  reporting; it never turns an enrichment failure into a Claude command failure.
- Diagnostics are local and explicit; they do not contain inferred event content.
