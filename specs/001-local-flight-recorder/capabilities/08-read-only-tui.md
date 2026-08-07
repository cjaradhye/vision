# Capability 8: Read-Only Terminal Explorer

## Behavior

The TUI navigates tasks, timelines, sessions, raw transcript references, file changes,
commands/tests, and commits, then quits without executing commands or changing repository or
Vision state.

## Technical Design

The TUI uses the same read-only query layer as CLI and exports, renders task/detail views, and
limits input to navigation, selection, scrolling, and quit actions. It performs no writes.

## Acceptance Scenarios

- **Given** recorded tasks, **when** the TUI opens, **then** a task list and deterministic
  navigation to timelines are available.
- **Given** a selected task, **when** details are navigated, **then** session, transcript,
  file-change, command/test, and commit information are shown.
- **Given** an empty repository or task, **when** the TUI opens, **then** an explicit empty state
  appears without writes.
- **Given** navigation and quit, **when** the TUI exits, **then** no task, evidence, filesystem,
  or Git mutation occurs.
