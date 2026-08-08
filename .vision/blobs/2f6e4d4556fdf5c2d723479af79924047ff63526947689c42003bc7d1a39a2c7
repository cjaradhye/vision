# Data Model: Local Flight Recorder

## Storage Rules

- Structured metadata is stored in SQLite under repository-local `.vision/` storage.
- Large raw PTY transcripts, original hook JSON, and workspace diffs are immutable blobs
  addressed by lowercase SHA-256 digest.
- Events are append-only. Corrections or derived interpretations create new events and never
  rewrite the source event or source blob.
- All persisted timestamps use UTC RFC3339Nano text; ordering uses timestamp, monotonic
  sequence, then stable event ID.

## Entities

### Repository

Represents one initialized local Git working tree.

| Field | Type | Rules |
|---|---|---|
| repository_id | text | Stable local identifier; unique. |
| root_path | text | Absolute canonical path; unique for an initialized store. |
| git_dir | text | Resolved Git directory path. |
| created_at | timestamp | Immutable initialization time. |
| schema_version | integer | Current metadata schema version. |

### Task

Represents an explicit developer debugging boundary.

| Field | Type | Rules |
|---|---|---|
| task_id | text | Stable identifier; unique. |
| repository_id | text | Required relationship to Repository. |
| title | text | Non-empty developer-provided title. |
| state | enum | `active` or `stopped`; at most one active task per repository. |
| started_at | timestamp | Required. |
| stopped_at | timestamp | Required only when state is `stopped`; not earlier than started_at. |

### Session

Represents one `vision run` process execution.

| Field | Type | Rules |
|---|---|---|
| session_id | text | Stable identifier; unique. |
| task_id | text | Required relationship to Task. |
| command | text | Executable and argument representation as observed. |
| started_at | timestamp | Required. |
| ended_at | timestamp | Required after process completion. |
| exit_code | integer | Required after completion; preserves child result. |
| terminal_size | JSON | Last observed rows/columns when available. |
| pty_blob_digest | text | Required when raw PTY bytes were persisted; nullable on recorder failure. |

### Blob

Represents immutable local content-addressed data.

| Field | Type | Rules |
|---|---|---|
| digest | text | Lowercase SHA-256 digest; unique and content-derived. |
| media_type | text | `pty-transcript`, `hook-json`, `workspace-diff`, or other explicit type. |
| byte_count | integer | Non-negative size. |
| created_at | timestamp | First local persistence time. |
| path | text | Derived repository-local blob path; never user-controlled. |

### Event

The append-only forensic record. Full contract: [event-contract.md](contracts/event-contract.md).

| Field | Type | Rules |
|---|---|---|
| event_id | text | Stable opaque ID; unique and never reused. |
| repository_id | text | Required. |
| task_id | text | Nullable for pre-task or unassociated observations. |
| session_id | text | Nullable; populated only when correlation is observable. |
| timestamp | timestamp | UTC observation time. |
| sequence | integer | Strictly increasing within repository; assigned at append. |
| actor | enum | `vision`, `claude`, `human`, `system`, or `unknown`. |
| event_type | text | Known or retained unknown type; never silently dropped. |
| status | enum | `started`, `completed`, `failed`, `observed`, or `unknown`. |
| payload_json | JSON | Typed normalized payload; valid JSON object. |
| blob_digest | text | Optional source/raw payload or diff digest. |

The storage column `payload_json` is exposed as the canonical contract field `payload` in
`contracts/event-contract.md`; the distinction is physical-column naming only.

### Workspace Snapshot

Represents a settled observation of repository paths.

| Field | Type | Rules |
|---|---|---|
| snapshot_id | text | Stable identifier; unique. |
| task_id | text | Required when captured inside a task. |
| session_id | text | Optional observable session relationship. |
| captured_at | timestamp | Observation time. |
| tree_digest | text | Digest of deterministic path/digest listing. |
| diff_blob_digest | text | Optional content-addressed change detail. |

### File Change

Represents a difference between snapshots.

| Field | Type | Rules |
|---|---|---|
| change_id | text | Stable identifier; unique. |
| snapshot_id | text | Required relationship to Workspace Snapshot. |
| path | text | Repository-relative normalized path. |
| change_type | enum | `created`, `modified`, `deleted`, or `unchanged`. |
| attribution | enum | Exactly `session-associated` or `unattributed`. |
| before_digest | text | Nullable for created paths. |
| after_digest | text | Nullable for deleted paths. |

### Commit Link

Represents an association observed after a local Git commit.

| Field | Type | Rules |
|---|---|---|
| link_id | text | Stable identifier; unique. |
| repository_id | text | Required. |
| task_id | text | Nullable when no task was active. |
| commit_sha | text | Git-provided immutable identifier. |
| branch | text | Git-provided branch at hook time. |
| committed_at | timestamp | Git/Vision-observed commit time. |
| linked_at | timestamp | Time association was recorded. |

## State Transitions

```text
no active task --vision start--> active task --vision stop--> stopped task
active task --vision run--> session_started --> session_ended
active task --post-commit--> commit link (task_id present)
no active task --post-commit--> unassociated commit observation
```

Invalid transitions fail without mutation. Recorder failures do not roll back child process,
filesystem, or Git state.

## Indexes and Invariants

- Unique active-task constraint by `repository_id`.
- Unique `event_id`, `sequence` within repository, blob digest, task ID, session ID, and
  commit link ID.
- Query indexes on `(repository_id, sequence)`, `(task_id, sequence)`, `(session_id, sequence)`,
  `(event_type, timestamp)`, and `commit_sha`.
- A session belongs to one task; an event references at most one task and session.
- A blob is immutable; re-adding identical content reuses its digest.
- Raw source blobs are never deleted or replaced by normalization.
