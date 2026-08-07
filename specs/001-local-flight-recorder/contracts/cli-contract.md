# CLI Contract

## Commands

```text
vision init
vision start "<task title>"
vision status
vision stop
vision run -- <command> [args...]
vision timeline [--task <task-id>]
vision inspect <task-id|commit-sha|HEAD>
vision history
vision search <query>
vision export --format json|markdown [--task <task-id>] [--output <path>]
vision tui
vision hook ingest
```

## Boundary Rules

- `init` requires a local Git repository and is safe to repeat.
- `start` requires no active task and creates an explicit task boundary.
- `stop` requires an active task and creates an explicit task boundary.
- `run` requires an active task for task-scoped evidence; it returns the child process exit
  code and preserves interactive PTY behavior.
- Read commands never mutate repository, Git, task, or evidence state.
- `hook ingest` is an internal documented-hook command and always fails open to its caller.

## Determinism and Diagnostics

All list, inspect, search, and export results use the event ordering in
[event-contract.md](event-contract.md). Human-readable errors go to stderr; successful
machine-readable JSON goes to stdout or the explicitly selected output path. Recorder
diagnostics identify the failed recording step without replacing the observed command or Git
result.
