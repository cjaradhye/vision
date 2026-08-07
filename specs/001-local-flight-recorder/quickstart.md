# Vision MVP Quickstart Validation

This guide validates the MVP locally on macOS without a hosted service or network connection.
It is a run guide, not an implementation tutorial. See [data-model.md](data-model.md) and
the [contracts](contracts/) for record details.

## Prerequisites

- macOS with Go installed and the Vision binary built locally.
- Git installed.
- A temporary Git repository with a small test project.
- A fake interactive CLI fixture under `tests/fixtures/` for deterministic PTY tests.
- Recorded Claude hook JSON fixtures under `tests/fixtures/`.

## Automated Validation

From the repository root:

```sh
go test ./...
```

The suite MUST include:

1. Storage initialization, repeat initialization, blob digest/retrieval, event sequence, and
   deterministic query unit tests.
2. Fake interactive CLI tests covering bidirectional bytes, signals, terminal size, duration,
   exit status, binary output, and recorder failure isolation.
3. Recorded hook JSON tests covering every supported event, unknown types, unknown fields,
   malformed input, inherited session context, missing context, and fail-open behavior.
4. Workspace fixture tests covering created, modified, deleted, unchanged, debounced, tracked,
   untracked, and unreadable paths.
5. Temporary Git repository tests covering active-task and no-active-task post-commit linking,
   unchanged commit contents, and hook failure isolation.
6. Golden JSON/Markdown export tests and read-only TUI fixture tests.

## Manual End-to-End Validation

In a disposable Git repository:

```sh
vision init
vision start "Fix authentication timeout"
vision run -- claude
vision run -- go test ./...
# Make a human edit after the failing test.
vision run -- go test ./...
git add .
git commit -m "Fix authentication timeout"
vision timeline
vision inspect HEAD
vision export --format json --output evidence.json
vision export --format markdown --output evidence.md
vision tui
vision stop
```

Expected evidence includes:

- One explicit task with start and stop boundaries.
- One Claude session with raw PTY input/output retained as the authoritative record.
- Structured documented hook events, including unknown-event retention if a fixture provides it.
- Workspace snapshots and file changes labeled only `session-associated` or `unattributed`.
- A failed test, an observable human edit, and a passing test in deterministic order.
- A linked Git commit whose SHA, message, tree, and contents are unchanged.
- Matching event IDs and order across timeline, inspect, JSON, Markdown, and TUI views.

## Failure-Injection Checks

Run fixture scenarios that deny or corrupt local recorder writes during a PTY session, hook
ingestion, workspace scan, and post-commit association. In every case, the wrapped command,
Claude Code session, filesystem operation, or Git commit MUST complete with its original
behavior and result. Diagnostics may identify missing evidence, but no failure may block or
rewrite the observed operation.
