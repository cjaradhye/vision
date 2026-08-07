# Capability 2: Task Lifecycle

## Behavior

A developer explicitly starts one named debugging task, inspects its active state, and
explicitly stops it. A task contains multiple sessions, commands, file observations, tests,
and commits.

## Technical Design

SQLite stores task identity, title, state, start/stop timestamps, and active-task selection.
Lifecycle transitions append `task_started` and `task_stopped` events. Conflicting transitions
fail safely without changing accepted state.

## Acceptance Scenarios

- **Given** initialized storage with no active task, **when** `vision start "Fix authentication
  timeout"` runs, **then** exactly one active task and start event are recorded.
- **Given** an active task, **when** `vision status` runs, **then** title, ID, timestamps, and
  state are reported.
- **Given** an active task, **when** `vision stop` runs, **then** a stop event is appended and
  the task becomes stopped.
- **Given** no active task, **when** `vision stop` runs, **then** no false boundary is created.
