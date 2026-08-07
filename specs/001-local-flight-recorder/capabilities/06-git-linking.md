# Capability 6: Git Commit Linking

## Behavior

Vision associates a completed local Git commit with the active task without changing the
commit. A commit made without an active task remains unassociated.

## Technical Design

A repository-local `post-commit` hook records commit SHA, branch, timestamp, and active task
after Git completes. The hook is best-effort and fail-open; it never edits commit objects,
messages, trees, or Git's exit result.

## Acceptance Scenarios

- **Given** an active task, **when** a local commit completes, **then** SHA, branch, timestamp,
  and task association are recorded.
- **Given** no active task, **when** a commit completes, **then** it remains valid and no task
  association is invented.
- **Given** association recording fails, **when** Git completes, **then** the original result
  and commit contents remain unchanged.
- **Given** a linked commit, **when** it is inspected, **then** identity, message, author,
  tree, and contents are preserved.
