# Capability 5: Filesystem Snapshots and Change Evidence

## Behavior

Vision records observable created, modified, deleted, and unchanged workspace differences
through debounced snapshots at task, session, and command boundaries. It never asserts
unsupported authorship.

## Technical Design

Filesystem notifications trigger debounced rescans. Snapshots calculate path-level
differences and append workspace/file-change events. Attribution is limited to
`session-associated` and `unattributed`; snapshot errors become explicit limitations and
never block or materially change the observed command, Claude session, filesystem operation,
or Git operation.

## Acceptance Scenarios

- **Given** a baseline snapshot, **when** a file is created, modified, or deleted, **then** the
  next settled snapshot records the corresponding change.
- **Given** many notifications for one edit, **when** debounce settles, **then** one stable
  observation is recorded rather than unbounded duplicates.
- **Given** an unobservable actor, **when** a change is displayed, **then** attribution is
  `unattributed`.
- **Given** a change correlated to a session, **when** displayed, **then** the only stronger
  label permitted is `session-associated`.
