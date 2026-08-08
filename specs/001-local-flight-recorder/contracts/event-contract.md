# Append-Only Event Contract

## Canonical Record

Every persisted event has this logical shape:

```json
{
  "event_id": "evt_01J...",
  "repository_id": "repo_01J...",
  "task_id": "task_01J...",
  "session_id": "sess_01J...",
  "timestamp": "2026-08-07T10:15:30.123456Z",
  "sequence": 42,
  "actor": "claude",
  "event_type": "tool_post_use",
  "status": "completed",
  "payload": {"tool": "...", "observable": true},
  "blob_digest": "sha256:..."
}
```

`task_id`, `session_id`, and `blob_digest` are nullable when the relationship or payload was
not observed or persisted. The field remains absent/null; it is never replaced with an
inferred value.

## Field Contract

- `event_id`: stable opaque text ID, unique within the repository and never reused.
- `repository_id`: initialized repository identity.
- `task_id`: explicit task identity when the event occurs within task boundaries.
- `session_id`: PTY session identity only when correlation is observable.
- `timestamp`: UTC RFC3339Nano observation time.
- `sequence`: repository-local monotonic integer assigned transactionally at append; it is
  the final tie-breaker input before `event_id` when timestamps are equal.
- `actor`: one of `vision`, `claude`, `human`, `system`, or `unknown`; actor is evidence-based
  and does not assert authorship of file contents.
- `event_type`: stable known type or retained unknown type string.
- `status`: one of `started`, `completed`, `failed`, `observed`, or `unknown`.
- `payload`: valid JSON object containing normalized structured data; raw source JSON is
  preserved separately when it is not itself the authoritative raw record.
- `blob_digest`: optional immutable SHA-256 digest for raw PTY bytes, original hook JSON,
  workspace diff, or another large source payload.

## Append Rules

1. Allocate `sequence` and insert the event in one SQLite transaction.
2. Never update an existing event to correct or enrich it; append a new event instead.
3. Persist the source blob before or transactionally with the reference when possible.
4. If blob or metadata persistence fails, report diagnostics and keep the observed operation
   running; nullable references make partial recorder failure explicit.
5. Query ordering is `timestamp ASC, sequence ASC, event_id ASC`.

## Initial Event Types

`task_started`, `task_stopped`, `session_started`, `session_ended`, `pty_input`, `pty_output`,
`prompt_submitted`, `tool_pre_use`, `tool_post_use`, `tool_failure`, `hook_file_changed`,
`permission_decision`, `command_started`, `command_finished`, `workspace_snapshot`,
`file_change`, `commit_created`, and `hook_unknown`.

Test/command pass-fail evidence is carried by `command_started`/`command_finished`'s
`exit_code` payload field rather than a dedicated `test_result` type: Vision has no test-output
parser, so a distinct type would imply structured knowledge Vision does not actually derive
(see the constitution's Evidence Over Inference principle). A future capability that parses
test-runner output (e.g. `go test`, `pytest`) into a real structured result may reintroduce a
`test_result` type at that point.
