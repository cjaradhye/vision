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

## Phase 2 Foundation Checkpoint

`vision init` is implemented and validated locally, with no network access required:

- In a Git repository (or any subdirectory of one), `vision init` discovers the repository
  root the same way `git rev-parse --show-toplevel` would, creates `.vision/` (SQLite database
  plus a flat content-addressed `blobs/` directory), and prints
  `Initialized Vision storage for <root> (repository <repository_id>).` with exit code 0.
- Running `vision init` again against the same repository is safe: existing metadata and blobs
  remain readable, no duplicate repository record is created, and the CLI prints
  `Vision is already initialized for <root> (repository <repository_id>).` with exit code 0.
- Running `vision init` outside a Git working tree fails clearly: it prints an actionable
  diagnostic to stderr, exits non-zero, and creates no `.vision/` directory.
- Events are append-only (no update path exists for an existing `event_id`), blobs are
  immutable and content-addressed by lowercase SHA-256 digest (re-writing identical content
  reuses the same digest and file), and query ordering is deterministic by
  `(timestamp, sequence, event_id)` even when timestamps collide. See
  `tests/integration/storage_contract_test.go` and `tests/integration/init_test.go`.

## Phase 4 PTY Runner Checkpoint

`vision run -- <command> [args...]` is implemented and validated locally with the fixture at
`tests/fixtures/interactive-cli`:

- Direct-vs-wrapped comparison: running the fixture directly (`interactive-cli` with
  `exit:7` on stdin) exits 7; running the identical input through
  `vision run -- interactive-cli` also exits 7 — Vision returns the wrapped command's exact
  exit status, not its own. The same equivalence holds for exit 0 and other non-zero codes
  (see `TestRunPropagatesExitCode` in `tests/integration/pty_runner_test.go`).
- Byte fidelity: binary bytes, a 5,000-character long line, and output with no trailing
  newline all survive capture into the session's single `pty_blob_digest` transcript blob
  unmodified beyond the terminal driver's own newline translation, with no additional
  line-based rewriting by Vision (`TestRunCapturesByteFidelity`).
- Command lifecycle: `session_started`, `command_started`, `command_finished`, and
  `session_ended` events are all recorded, and the session's `started_at`/`ended_at` bound a
  measured, positive duration (`TestRunRecordsDurationAndLifecycleEvents`).
- Signals: `SIGTERM` delivered to the `vision run` process is forwarded to the child rather
  than terminating Vision itself; the fixture's own SIGTERM handler exits 143 (128+SIGTERM),
  and Vision propagates that exact status. `SIGWINCH` (best-effort) does not crash the session
  (`TestRunForwardsSIGTERMAndSurvivesResize`, `internal/pty/runner_test.go`).
- Task correlation without blocking: with an active task, the session's `task_id` is set; with
  no active task, the session is still recorded (uncorrelated, `task_id` null) rather than
  refusing to run the command.
- Failure isolation (Safe Failure): with the repository's blob storage root replaced by a
  read-only file (simulating a full or permission-denied disk) or the diagnostics log path
  blocked, `vision run` still executes the child to completion, the child's own output still
  reaches the caller, and Vision still returns the child's exact exit code — only the
  transcript blob digest is left null and a diagnostic is logged
  (`tests/integration/pty_failure_isolation_test.go`). The same isolation is proven directly
  at the recorder layer against an already-closed `*sql.DB`
  (`TestSessionFinalizationSurvivesClosedDatabase`).

## Phase 5 Claude Hooks Checkpoint

`vision hook ingest` and the non-destructive hook installer are implemented and validated
entirely against recorded/synthetic fixtures under `tests/fixtures/claude-hooks/` — no real
Claude Code installation is required or used anywhere in this phase's tests. This is a
deliberate validation boundary: every fixture is a hand-authored JSON payload shaped like a
documented Claude Code hook invocation (see `tests/fixtures/claude-hooks/manifest.json` for
the full set and each one's expected category/event_type), and every test pipes those exact
bytes into the built `vision` binary's stdin (`cmd.Stdin = bytes.NewReader(fixture)`, which
EOFs naturally) rather than driving a real `claude` process. `TestClaudeHooksIngest_CorrelatesWhenEnvVarsPresent`
is the closest thing to an end-to-end check: it runs a real `vision start` + `vision run --
sh -c ...` to prove Vision's own environment variables actually reach a real child process
(the same propagation path a real `claude` child would inherit), then feeds those captured
values into a separate `vision hook ingest` invocation.

Documented hook-config-schema assumption (see `internal/claudehooks/normalize.go` and
`internal/claudehooks/installer.go` for the full rationale in code comments): Claude Code
hook payloads are read generically as a JSON object with a top-level `hook_event_name`
string field (observed documented values: `UserPromptSubmit`, `PreToolUse`, `PostToolUse`,
`Notification`, `SessionStart`, `SessionEnd`, plus others such as `PreCompact` that Vision
does not map and instead retains as `hook_unknown`). Since Claude Code does not document
distinct hook events for "tool failed" or "file changed", Vision derives
`tool_failure`/`hook_file_changed` from a `PostToolUse` payload's `tool_response`/`tool_name`
fields, and derives `permission_decision` from the documented `Notification` hook. The
installer assumes a project-level `.claude/settings.json` with a top-level `"hooks"` object
keyed by these same event names, each holding an array of `{"matcher": ..., "hooks": [...]}`
entries (matcher only on `PreToolUse`/`PostToolUse`); it merges by parsing into
`map[string]any` (never a strict struct), so unrelated keys and other tools' entries are
never dropped, and it identifies its own entries by an exact `command` string match, making
install/uninstall idempotent and non-destructive regardless of whether this exact schema
guess matches every current Claude Code version.

Validated: exit code 0 for every fixture (valid, unknown, malformed, extra-fields, and a
"delayed" out-of-order fixture) with and without correlation environment variables; original
bytes retrievable byte-exact from the `hook-json` blob; normalized `event_type`/`actor`/
`status` per fixture; unknown `hook_event_name` values retained as `hook_unknown` with the
original type string preserved in payload; malformed JSON produces a `parse_payload`
diagnostic and no synthesized event while still exiting 0; correlation via
`VISION_REPOSITORY_ID`/`VISION_TASK_ID`/`VISION_SESSION_ID` when present and consistent with
the open repository, and explicit `task_id`/`session_id` nulls (never guessed) when absent.

## Phase 6 Workspace CLI Wiring Checkpoint

`internal/workspace`'s `Recorder.Capture` (snapshot + diff + attribution, fully unit/integration
tested in isolation against the package's own API) is wired into the real CLI at three command
boundaries in `cmd/vision`, so `vision start`/`vision run`/`vision stop` usage — not just direct
Go calls from a test — produces `workspace_snapshot`/`file_change` evidence:

- `vision start "<title>"` (`cmd/vision/main.go`, `runStart`): after the task is created, takes
  a baseline snapshot correlated to the new `task_id` with `session_id` null.
- `vision run -- <command> [args...]` (`cmd/vision/run.go`, `runRun`): takes one snapshot
  correlated to the active task (if any) and the new `session_id` immediately before the PTY
  child launches, and a second snapshot with the same correlation immediately after the child
  exits. The diff between the two is exactly the file evidence attributable to that command,
  labeled `session-associated`.
- `vision stop` (`cmd/vision/main.go`, `runStop`): after the task is stopped, takes a final
  snapshot correlated to the task with `session_id` null, so edits made outside any `vision run`
  session during the task are captured as `unattributed` relative to the previous snapshot.

Every call site wraps `Capture` per its own fail-open contract (a scan/diff/storage failure is
logged to the repository's diagnostics log and never changes the command's result or exit
code). `tests/integration/workspace_cli_wiring_test.go` drives this end-to-end through the
built binary: `vision start` -> `vision run -- <interactive-cli fixture>` (with a file written
while the fixture is still alive, between the run's before/after snapshots) -> a file written
outside any run -> `vision stop`, then inspects `internal/recorder.ListByRepository` directly to
confirm the session-written file is `session-associated` and the outside-run file is
`unattributed`.

## Phase 7 Inspection and Export Checkpoint

`vision timeline [--task <task-id>]`, `vision inspect <task-id|commit-sha|HEAD>`,
`vision history`, `vision search <query>`, and
`vision export --format json|markdown [--task <task-id>] [--output <path>]` are implemented on
top of one shared, read-only query layer (`internal/query`) and rendering layer
(`internal/render`), per `contracts/query-export-contract.md`: CLI, JSON export, and Markdown
export all consume the same `EvidenceSet` and the same
`timestamp ASC, sequence ASC, event_id ASC` ordering, never map or database incidental order.

A real end-to-end run (`vision init` -> `vision start` -> edit a file -> `vision run -- true` ->
`git commit` with the post-commit hook installed -> `vision stop`) produces output matching this
guide's documented commands and evidence exactly:

- `vision timeline` prints one line per event in deterministic chronological order, each tagged
  with its evidence category — `[vision observation]` for Vision's own lifecycle boundaries
  (`task_started`, `session_started`, `command_started`/`command_finished`, `session_ended`,
  `task_stopped`, `commit_created`), `[structured enrichment]` for normalized Claude Code hook
  events, `[derived observation]` for computed workspace diffs (`workspace_snapshot`,
  `file_change`) — plus an indented `raw evidence: blob sha256:...` line for any
  event carrying a `blob_digest`, and an explicit `== Limitations ==` section (printed even when
  empty, as `None.`).
- `vision inspect <task-id>` and `vision inspect HEAD` (which resolves `HEAD` via a read-only
  `git rev-parse HEAD` in the target repository) agree: `inspect HEAD` shows the exact same task
  metadata, timeline, sessions, workspace changes, and commit as `inspect <task-id>` when that
  commit is linked to the task, and instead reports an explicit `unassociated_commit` limitation
  (never a fabricated task) when it is not.
- `vision history` lists every task in `(started_at ASC, task_id ASC)` order with its lifecycle
  state and linked-commit count.
- `vision search <query>` matches event metadata/payload text (case-insensitive substring) and
  exact `task_id`/`session_id`/`event_id`/`commit_sha` identifiers, printing a
  `Search results for "<query>": N match(es)` header so zero matches is unambiguous.
- `vision export --format json` and `--format markdown` produce the same event IDs, count, and
  order (verified directly in `tests/integration/query_determinism_test.go`'s
  `TestQueryDeterminism_JSONMarkdownParity`); JSON's root object has exactly
  `schema_version`, `repository`, `task`, `events`, `sessions`, `workspace_changes`, `commits`,
  and `limitations`, with raw payloads referenced by `blob_digest` rather than inlined; Markdown
  mirrors the same evidence with a task header, ordered timeline, session/command summaries,
  workspace change labels, commit links, raw blob references, and a `## Limitations` section.
  `--output <path>` writes the export to that file instead of stdout, with no other output on
  stdout.
- Reading commands never mutate anything: `tests/integration/inspection_export_test.go`'s
  `TestReadCommandsNeverMutateState` runs every read command against a fixture repository and
  confirms the SQLite database file and Git `HEAD` are byte-identical before and after.
- A missing blob digest or an individually corrupt event payload never crashes a query: each
  produces an explicit `Limitation` (`missing_blob` or `corrupt_payload`) referencing the
  specific `event_id`, while every other event in the same repository remains fully readable
  (`tests/integration/query_determinism_test.go`).

See `internal/query/*_test.go`, `internal/render/*_test.go`, and
`tests/fixtures/exports/task_evidence.{json,md}` for the query layer and export golden fixtures
in isolation.

## Failure-Injection Checks

Run fixture scenarios that deny or corrupt local recorder writes during a PTY session, hook
ingestion, workspace scan, and post-commit association. In every case, the wrapped command,
Claude Code session, filesystem operation, or Git commit MUST complete with its original
behavior and result. Diagnostics may identify missing evidence, but no failure may block or
rewrite the observed operation. The cross-cutting, whole-stack version of this check — one
active task surviving all four failure modes back to back, then still stopping cleanly — is
`tests/integration/e2e_failure_isolation_test.go`'s `TestE2E_WholeStackFailureIsolation` (T081).

## Full End-to-End Walkthrough (Phase 9 / T083)

This section is the final, consolidated macOS command sequence for the complete workflow this
guide's earlier phase checkpoints validated piece by piece. It is exercised automatically —
with `tests/fixtures/interactive-cli` standing in for `claude` and the
`tests/fixtures/e2e-demo` fixture module standing in for a real "app under test" — by
`tests/integration/e2e_macos_claude_test.go`'s `TestE2E_FixtureSubstitutedFullWorkflow` (T079)
and cross-checked for CLI/JSON/Markdown/TUI parity by
`tests/integration/e2e_output_parity_test.go`'s `TestE2E_OutputParity` (T080). Both skip
cleanly on non-macOS. A "real Claude" variant, `TestE2E_RealClaudeWorkflow`, exists in the same
file but only runs when a `claude` binary is on `PATH` **and** `VISION_E2E_REAL_CLAUDE=1` is
set explicitly — never in a normal `go test ./...` run, and never requiring network access.

```sh
cd /path/to/a/disposable/git/repo
vision init
vision start "Fix authentication timeout"
vision run -- claude                 # a real interactive Claude Code session
vision run -- go test ./...          # observe a failing test
# ... make a human edit to fix the failure ...
vision run -- go test ./...          # observe the same test now passing
git add -A
git commit -m "Fix authentication timeout"
vision timeline
vision inspect HEAD
vision export --format json --output evidence.json
vision export --format markdown --output evidence.md
vision tui
vision stop
```

### Evidence classes, where they come from, and their contracts

Every evidence class required by this walkthrough is produced by exactly one recording path
and defined by exactly one contract/data-model entity, so any of the CLI/JSON/Markdown/TUI
surfaces can be traced back to a single authoritative definition:

| Evidence class    | Produced by                                             | Contract / data model                                                          |
| ------------------ | -------------------------------------------------------- | -------------------------------------------------------------------------------- |
| Task               | `vision start` / `vision stop` (explicit task boundary)  | `data-model.md`'s Task entity; `contracts/event-contract.md`'s `task_started`/`task_stopped` |
| Session            | `vision run -- <command>` (one PTY session per run)      | `data-model.md`'s Session entity; `contracts/event-contract.md`'s `session_started`/`session_ended` |
| Raw transcript     | The PTY session's captured input/output bytes            | `data-model.md`'s Blob entity (`pty_blob_digest`); constitution's Capture Fidelity principle |
| Hook event         | `vision hook ingest` (documented Claude Code hooks)       | `contracts/hook-contract.md`; `contracts/event-contract.md`'s hook event types (`tool_pre_use`, `tool_post_use`, `prompt_submitted`, `permission_decision`, `hook_file_changed`, `hook_unknown`) |
| File change        | Workspace snapshot diffing (`vision start`/`run`/`stop`)  | `data-model.md`'s Workspace Snapshot and File Change entities; `contracts/event-contract.md`'s `workspace_snapshot`/`file_change` |
| Test result        | The wrapped test command's own `command_finished` event (Vision has no dedicated test-output parser, so pass/fail is carried by `exit_code` rather than a distinct `test_result` type — see `contracts/event-contract.md` and the note in `tests/integration/e2e_macos_claude_test.go`) | `contracts/event-contract.md`'s `command_started`/`command_finished` (`exit_code` in payload) |
| Human edit         | A file change captured with no active `vision run` session correlating it | `data-model.md`'s File Change `attribution` field (`unattributed`); `internal/workspace/attribution.go` |
| Commit             | The installed Git post-commit hook (`vision init`)        | `data-model.md`'s Commit Link entity; `contracts/event-contract.md`'s `commit_created` |

`contracts/query-export-contract.md` and `contracts/cli-contract.md` govern how all of the
above are read back identically through `vision timeline`/`inspect`/`history`/`search`,
`vision export`, and `vision tui` — the property `tests/integration/e2e_output_parity_test.go`
and `tests/integration/cli_tui_parity_test.go` both verify directly.
