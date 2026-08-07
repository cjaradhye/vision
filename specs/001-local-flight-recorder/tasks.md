# Tasks: Local Flight Recorder

**Input**: Design documents from `/specs/001-local-flight-recorder/`

**Prerequisites**: `spec.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/`, and
`quickstart.md`

**Scope**: macOS-first local MVP only. Hosted storage, deterministic replay, IDE integration,
analytics, compliance, OpenCode, and AI/human percentage scoring are intentionally excluded.

**Task ordering**: Tasks are dependency-ordered. A task may begin only after the tasks listed
in its dependency text are complete. `[P]` means it can run in parallel with other `[P]` tasks
in the same dependency window.

## Phase 1: Setup

**Purpose**: Establish the Go module, native binary entrypoint, package layout, formatting, and
repeatable checks before feature work.

**Independent test**: `go test ./...`, `go vet ./...`, and `gofmt -l .` complete successfully
on the empty scaffold, and `go build -o ./bin/vision ./cmd/vision` creates the native binary.

- [ ] T001 Create the Go module and pinned dependency declarations in `go.mod` and `go.sum` for the standard library, pure-Go SQLite, PTY, and terminal support (depends on none).
- [ ] T002 [P] Create the required package directories and package documentation in `cmd/vision/main.go`, `internal/config/doc.go`, `internal/repository/doc.go`, `internal/storage/doc.go`, `internal/recorder/doc.go`, `internal/pty/doc.go`, `internal/claudehooks/doc.go`, `internal/workspace/doc.go`, `internal/git/doc.go`, `internal/query/doc.go`, `internal/render/doc.go`, `internal/tui/doc.go`, `tests/fixtures/README.md`, and `tests/integration/README.md` (depends on T001).
- [ ] T003 [P] Add the initial CLI dispatch and version/help behavior in `cmd/vision/main.go` and `internal/config/config.go` without adding non-MVP commands (depends on T001).
- [ ] T004 [P] Add repository formatting, vetting, build, and test commands in `Makefile` and `scripts/check.sh` (depends on T001).
- [ ] T005 [P] Add a minimal binary smoke test in `tests/integration/cli_smoke_test.go` covering help, version, unknown command diagnostics, and non-zero error reporting (depends on T003).
- [ ] T006 Run `gofmt`, `go vet ./...`, `go test ./...`, and `go build -o ./bin/vision ./cmd/vision`; record the clean baseline in `specs/001-local-flight-recorder/quickstart.md` if command names differ (depends on T004-T005).

## Phase 2: Foundation

**Purpose**: Implement repository detection, `.vision/` initialization, SQLite migrations,
append-only events, content-addressed blobs, and storage tests.

**Independent test**: A temporary Git repository can initialize storage twice, persist/read an
event and blob, preserve event sequence ordering, and operate without network access.

- [ ] T007 [P] [CAP1] Implement canonical Git repository discovery and repository identity in `internal/repository/repository.go` with unit tests in `internal/repository/repository_test.go` (depends on T002-T003).
- [ ] T008 [P] [CAP1] Implement configuration resolution for repository root, `.vision/` paths, blob root, and diagnostic destinations in `internal/config/config.go` with tests in `internal/config/config_test.go` (depends on T002-T003).
- [ ] T009 [P] [CAP1] Implement SQLite connection, schema versioning, migration execution, and transactional setup in `internal/storage/database.go` and `internal/storage/migrations.go` with tests in `internal/storage/database_test.go` (depends on T001, T007-T008).
- [ ] T010 [P] [CAP1] Implement repository-local `.vision/` initialization and repeat-safe metadata setup in `internal/storage/initialize.go` with tests in `internal/storage/initialize_test.go` (depends on T008-T009).
- [ ] T011 [P] [CAP1] Implement immutable SHA-256 content-addressed blob writes, atomic placement, metadata, and reads in `internal/storage/blobs.go` with tests in `internal/storage/blobs_test.go` (depends on T008).
- [ ] T012 [CAP1] Implement the repository/task/session/event/blob schema and indexes from `data-model.md` in `internal/storage/migrations.go` with migration fixture tests in `internal/storage/migrations_test.go` (depends on T009-T011).
- [ ] T013 [CAP1] Implement stable ID generation, UTC timestamp serialization, and repository-local monotonic sequence allocation in `internal/storage/identity.go` and `internal/storage/sequence.go` with deterministic tests in `internal/storage/identity_test.go` and `internal/storage/sequence_test.go` (depends on T009, T012).
- [ ] T014 [CAP1] Implement the append-only event store with stable IDs, task/session IDs, timestamp, sequence, actor, event type, status, JSON payload, and optional blob digest in `internal/recorder/events.go` and `internal/recorder/append.go` with tests in `internal/recorder/events_test.go` (depends on T011-T013).
- [ ] T015 [P] [CAP1] Implement fail-open recorder diagnostics and bounded error reporting in `internal/recorder/errors.go` with tests in `internal/recorder/errors_test.go` (depends on T014).
- [ ] T016 [P] [CAP1] Add storage contract tests for append-only behavior, immutable blobs, unknown event types, nullable relationships, and deterministic `(timestamp, sequence, event_id)` ordering in `tests/integration/storage_contract_test.go` (depends on T010-T015).
- [ ] T017 [CAP1] Wire `vision init` to repository discovery and storage initialization in `cmd/vision/main.go` and `internal/repository/init.go`, including non-Git diagnostics, with tests in `tests/integration/init_test.go` (depends on T007-T016).
- [ ] T018 Run the Phase 2 foundation checkpoint using `tests/integration/init_test.go`, `tests/integration/storage_contract_test.go`, and `go test ./...`; document the accepted local-only behavior in `specs/001-local-flight-recorder/quickstart.md` (depends on T017).

## Phase 3: Task Lifecycle

**Purpose**: Deliver explicit `vision start`, `vision stop`, and `vision status` boundaries,
interruption recovery, and lifecycle tests.

**Independent test**: A temporary initialized repository can create exactly one active task,
report it, stop it, recover a stale interrupted task without inventing evidence, and preserve
all lifecycle events.

- [ ] T019 [P] [US2][CAP2] Define task state transitions, active-task uniqueness, and lifecycle service interfaces in `internal/repository/tasks.go` with unit tests in `internal/repository/tasks_test.go` (depends on T014).
- [ ] T020 [US2][CAP2] Implement `vision start` with exact title persistence and `task_started` event append in `cmd/vision/main.go` and `internal/repository/tasks.go` (depends on T017, T019).
- [ ] T021 [US2][CAP2] Implement `vision status` and active-task lookup in `cmd/vision/main.go` and `internal/repository/tasks.go` with tests in `tests/integration/task_status_test.go` (depends on T020).
- [ ] T022 [US2][CAP2] Implement `vision stop` with idempotent/conflict-safe `task_stopped` event append in `cmd/vision/main.go` and `internal/repository/tasks.go` with tests in `tests/integration/task_stop_test.go` (depends on T020-T021).
- [ ] T023 [US2][CAP2] Implement interruption recovery for stale active-task/session state in `internal/repository/recovery.go` with tests in `internal/repository/recovery_test.go` covering process interruption and no false stop boundary (depends on T019-T022).
- [ ] T024 [US2][CAP2] Add lifecycle integration coverage for repeated init/start/stop/status operations in `tests/integration/task_lifecycle_test.go` (depends on T020-T023).
- [ ] T025 Run the Phase 3 checkpoint and verify explicit task boundaries through `tests/integration/task_lifecycle_test.go` and `go test ./...` (depends on T024).

## Phase 4: PTY Runner

**Purpose**: Preserve interactive command behavior while capturing authoritative raw PTY input/
output, signals, terminal resizing, duration, exit status, and failure isolation.

**Independent test**: A fake interactive CLI behaves equivalently when run directly and through
Vision, while raw bytes and process results are retained even when recorder writes fail.

- [ ] T026 [P] [US3][CAP3] Add a deterministic fake interactive CLI fixture supporting prompt/response, binary bytes, long lines, no-newline output, resize observation, signal handling, and configurable exit status in `tests/fixtures/interactive-cli/main.go` (depends on T001-T006).
- [ ] T027 [P] [US3][CAP3] Define PTY session and terminal-size interfaces in `internal/pty/types.go` with unit-test seams in `internal/pty/types_test.go` (depends on T002).
- [ ] T028 [US3][CAP3] Implement PTY child launch, environment propagation, terminal setup, and process lifecycle in `internal/pty/runner.go` (depends on T027).
- [ ] T029 [US3][CAP3] Implement bidirectional terminal forwarding and timestamped raw `pty_input`/`pty_output` capture in `internal/pty/stream.go` and `internal/recorder/pty.go` (depends on T014, T028).
- [ ] T030 [US3][CAP3] Implement signal forwarding, terminal resize propagation, cleanup, duration measurement, and exact child exit status in `internal/pty/terminal.go` and `internal/pty/runner.go` with unit tests in `internal/pty/runner_test.go` (depends on T028-T029).
- [ ] T031 [US3][CAP3] Implement isolated transcript blob finalization and fail-open recorder behavior in `internal/recorder/transcript.go` with tests in `internal/recorder/transcript_test.go` (depends on T011, T029-T030).
- [ ] T032 [US3][CAP3] Wire `vision run -- <command> [args...]` to active-task/session creation, command lifecycle events, PTY execution, and original exit-code propagation in `cmd/vision/main.go` and `internal/recorder/command.go` (depends on T020, T028-T031).
- [ ] T033 [US3][CAP3] Add fake CLI PTY integration tests for interactive passthrough, byte fidelity, signals, resize, duration, success/failure exit status, and terminal recovery in `tests/integration/pty_runner_test.go` (depends on T026, T032).
- [ ] T034 [US3][CAP3] Add failure-injection tests proving transcript, SQLite, and blob failures cannot block or materially change the wrapped command in `tests/integration/pty_failure_isolation_test.go` (depends on T031-T033).
- [ ] T035 [US3][CAP3] Add macOS terminal behavior diagnostics and startup raw-capture warning in `internal/render/warnings.go` and `cmd/vision/main.go` with tests in `internal/render/warnings_test.go` (depends on T032).
- [ ] T036 Run the Phase 4 PTY checkpoint with `tests/integration/pty_runner_test.go` and `tests/integration/pty_failure_isolation_test.go`; record the direct-vs-wrapped fixture comparison in `specs/001-local-flight-recorder/quickstart.md` (depends on T033-T035).

## Phase 5: Claude Hooks

**Purpose**: Install documented Claude Code hooks non-destructively, preserve original JSON,
normalize known categories, correlate hooks to PTY sessions, retain unknown/malformed payloads,
and fail open.

**Independent test**: Recorded Claude hook JSON fixtures produce retained original payloads and
structured enrichments without requiring Claude Code installation or blocking a PTY fixture.

- [ ] T037 [P] [US4][CAP4] Define documented hook categories and normalized event mappings for prompt, tool pre-use, tool post-use, tool failure, file, permission, session start, and session end in `internal/claudehooks/types.go` with table-driven tests in `internal/claudehooks/types_test.go` (depends on T014).
- [ ] T038 [P] [US4][CAP4] Add recorded known, unknown, malformed, delayed, and unknown-field hook JSON fixtures under `tests/fixtures/claude-hooks/` with fixture manifest `tests/fixtures/claude-hooks/manifest.json` (depends on T037).
- [ ] T039 [P] [US4][CAP4] Implement non-destructive hook installer, existing-config preservation, and uninstall/repair diagnostics in `internal/claudehooks/installer.go` with tests in `internal/claudehooks/installer_test.go` (depends on T008, T037).
- [ ] T040 [US4][CAP4] Implement documented stdin JSON ingestion and exact original payload blob preservation in `internal/claudehooks/ingest.go` (depends on T011, T037-T038).
- [ ] T041 [US4][CAP4] Implement known-event normalization and unknown-event retention in `internal/claudehooks/normalize.go` with tests in `internal/claudehooks/normalize_test.go` (depends on T037-T040).
- [ ] T042 [US4][CAP4] Implement Vision-owned repository/task/session environment correlation and uncorrelated fallback in `internal/claudehooks/correlation.go` and `internal/claudehooks/context.go` with tests in `internal/claudehooks/correlation_test.go` (depends on T020, T032, T040).
- [ ] T043 [US4][CAP4] Implement fail-open hook diagnostics for invalid JSON, missing context, storage errors, and blob errors in `internal/claudehooks/errors.go` with tests in `internal/claudehooks/errors_test.go` (depends on T040-T042).
- [ ] T044 [US4][CAP4] Wire the documented hook command entrypoint `vision hook ingest` in `cmd/vision/main.go` and `internal/claudehooks/command.go` so all enrichment failures return success to Claude Code while preserving diagnostics (depends on T040-T043).
- [ ] T045 [US4][CAP4] Add hook fixture contract tests for every supported category, original JSON retention, unknown/malformed handling, task/session correlation, and PTY-authority labeling in `tests/integration/claude_hooks_test.go` (depends on T038-T044).
- [ ] T046 [US4][CAP4] Add a non-destructive installer integration test against a temporary Claude hook configuration fixture in `tests/integration/claude_hook_installer_test.go` (depends on T039, T044).
- [ ] T047 Run the Phase 5 hook checkpoint with `tests/integration/claude_hooks_test.go` and `tests/integration/claude_hook_installer_test.go`; document the fixture-only validation boundary in `specs/001-local-flight-recorder/quickstart.md` (depends on T045-T046).

## Phase 6: Workspace and Git

**Purpose**: Record debounced filesystem snapshots, digest/diff evidence, evidence-based
attribution, and fail-open local post-commit associations.

**Independent test**: Temporary repositories and workspace fixtures show created/modified/
deleted/unmodified paths and associated/unassociated commits without changing Git results.

- [ ] T048 [P] [US5][CAP5] Define deterministic workspace path, file digest, snapshot, diff, and attribution types in `internal/workspace/types.go` with tests in `internal/workspace/types_test.go` (depends on T014).
- [ ] T049 [P] [US5][CAP5] Implement tracked/untracked workspace enumeration and stable path/digest calculation in `internal/workspace/snapshot.go` with tests in `internal/workspace/snapshot_test.go` (depends on T007, T048).
- [ ] T050 [P] [US5][CAP5] Implement created, modified, deleted, and unchanged diff calculation with content-addressed diff blobs in `internal/workspace/diff.go` with tests in `internal/workspace/diff_test.go` (depends on T011, T049).
- [ ] T051 [US5][CAP5] Implement notification-triggered debounce and settled snapshot scheduling in `internal/workspace/watcher.go` with tests in `internal/workspace/watcher_test.go` (depends on T049-T050).
- [ ] T052 [US5][CAP5] Implement `session-associated` and `unattributed` evidence-based labels in `internal/workspace/attribution.go` with tests in `internal/workspace/attribution_test.go` (depends on T042, T050).
- [ ] T053 [US5][CAP5] Wire task, session, and command boundary snapshots into append-only `workspace_snapshot` and `file_change` events in `internal/workspace/recorder.go` with tests in `internal/workspace/recorder_test.go` (depends on T014, T049-T052).
- [ ] T054 [US5][CAP5] Add filesystem fixture integration tests for tracked/untracked paths, create/modify/delete/unchanged cases, notification bursts, unreadable paths, and attribution limits in `tests/integration/workspace_tracking_test.go` (depends on T053).
- [ ] T055 [P] [US6][CAP6] Implement Git command discovery, branch/SHA observation, and local post-commit hook installation without rewriting Git configuration or commit contents in `internal/git/git.go` and `internal/git/installer.go` with tests in `internal/git/installer_test.go` (depends on T007, T020).
- [ ] T056 [US6][CAP6] Implement post-commit association recording for active and inactive tasks in `internal/git/linker.go` with tests in `internal/git/linker_test.go` (depends on T014, T055).
- [ ] T057 [US6][CAP6] Implement fail-open Git hook diagnostics and bounded hook execution in `internal/git/errors.go` and `internal/git/post_commit.go` with tests in `internal/git/errors_test.go` (depends on T056).
- [ ] T058 [US6][CAP6] Add temporary Git repository integration tests for associated commits, unassociated commits, unchanged SHA/message/tree/content, and recorder outage behavior in `tests/integration/git_post_commit_test.go` (depends on T055-T057).
- [ ] T059 [US5][US6][CAP5][CAP6] Add combined workspace-to-commit timeline fixtures proving file observations and commit links share task context without inferred authorship in `tests/integration/workspace_git_timeline_test.go` (depends on T053, T058).
- [ ] T060 Run the Phase 6 checkpoint with `tests/integration/workspace_tracking_test.go`, `tests/integration/git_post_commit_test.go`, and `tests/integration/workspace_git_timeline_test.go` (depends on T054, T059).

## Phase 7: Inspection and Export

**Purpose**: Provide one deterministic read-only query layer for timeline, inspect, history,
search, JSON export, Markdown export, and renderer tests.

**Independent test**: A fixed evidence fixture yields identical IDs/order across CLI queries and
both export formats, with source/enrichment distinctions and capture limitations preserved.

- [ ] T061 [P] [US7][US8][CAP7] Define read-only query result types, filters, stable ordering, source references, and limitations in `internal/query/types.go` with tests in `internal/query/types_test.go` (depends on T014, T053, T056).
- [ ] T062 [US7][CAP7] Implement deterministic timeline, task/commit inspect, and history queries in `internal/query/timeline.go` and `internal/query/inspect.go` with tests in `internal/query/timeline_test.go` and `internal/query/inspect_test.go` (depends on T061).
- [ ] T063 [US7][CAP7] Implement stable text/identifier search over event metadata and retained payload fields in `internal/query/search.go` with tests in `internal/query/search_test.go` (depends on T061).
- [ ] T064 [P] [US7][CAP7] Implement human-readable CLI rendering for timeline, inspect, history, search, raw references, enrichments, and limitations in `internal/render/cli.go` with golden tests in `internal/render/cli_test.go` (depends on T062-T063).
- [ ] T065 [P] [US8][CAP7] Implement JSON export serialization according to `contracts/query-export-contract.md` in `internal/render/json_export.go` with golden fixtures in `tests/fixtures/exports/*.json` and tests in `internal/render/json_export_test.go` (depends on T061-T063).
- [ ] T066 [P] [US8][CAP7] Implement Markdown export serialization with evidence/enrichment labels, raw blob references, limitations, and deterministic ordering in `internal/render/markdown_export.go` with golden fixtures in `tests/fixtures/exports/*.md` and tests in `internal/render/markdown_export_test.go` (depends on T061-T063).
- [ ] T067 [US7][US8][CAP7] Wire `vision timeline`, `vision inspect`, `vision history`, `vision search`, and `vision export` through the shared query layer in `cmd/vision/main.go` and `internal/render/commands.go` with integration tests in `tests/integration/inspection_export_test.go` (depends on T064-T066).
- [ ] T068 [US7][US8][CAP7] Add deterministic tie-order, missing-blob, corrupt-enrichment, empty-result, and JSON/Markdown parity tests in `tests/integration/query_determinism_test.go` (depends on T064-T067).
- [ ] T069 Run the Phase 7 checkpoint against `tests/integration/inspection_export_test.go` and `tests/integration/query_determinism_test.go`; compare outputs with `quickstart.md` expectations (depends on T068).

## Phase 8: Read-Only TUI

**Purpose**: Deliver task list, deterministic timeline navigation, session/event details,
transcript/evidence references, and a fixture-based no-mutation guarantee.

**Independent test**: The TUI can open an evidence fixture, navigate every required view, show
empty states, and quit while performing zero writes.

- [ ] T070 [P] [US9][CAP8] Define read-only TUI model, navigation state, key bindings, and empty/error states in `internal/tui/model.go` and `internal/tui/input.go` with unit tests in `internal/tui/model_test.go` (depends on T061).
- [ ] T071 [P] [US9][CAP8] Implement task-list and timeline views using the shared query layer in `internal/tui/task_view.go` and `internal/tui/timeline_view.go` with view tests in `internal/tui/task_view_test.go` and `internal/tui/timeline_view_test.go` (depends on T062, T070).
- [ ] T072 [US9][CAP8] Implement event/session detail, raw transcript reference, workspace change, test result, and commit detail views in `internal/tui/detail_view.go` with tests in `internal/tui/detail_view_test.go` (depends on T062, T071).
- [ ] T073 [US9][CAP8] Implement terminal rendering, scrolling, resize handling, and quit behavior without command execution or mutation in `internal/tui/render.go` and `internal/tui/app.go` with tests in `internal/tui/render_test.go` (depends on T070-T072).
- [ ] T074 [US9][CAP8] Wire `vision tui` to the shared query layer and read-only TUI application in `cmd/vision/main.go` with fixture launcher tests in `tests/integration/tui_fixture_test.go` (depends on T067, T073).
- [ ] T075 [US9][CAP8] Add a fixture-based no-mutation test that snapshots repository files, Git state, SQLite metadata, blobs, task state, and event count before/after TUI navigation in `tests/integration/tui_read_only_test.go` (depends on T074).
- [ ] T076 [US9][CAP8] Add CLI/TUI parity fixtures proving identical event IDs, labels, source references, and deterministic order in `tests/integration/cli_tui_parity_test.go` (depends on T068, T075).
- [ ] T077 Run the Phase 8 checkpoint with `tests/integration/tui_read_only_test.go` and `tests/integration/cli_tui_parity_test.go` (depends on T076).

## Phase 9: End-to-End Verification

**Purpose**: Prove the complete macOS Claude Code workflow, CLI/TUI parity, constitution
conformance, checklist completion, and convergence readiness.

**Independent test**: A disposable macOS Git repository can run the full task/session/test/edit/
commit workflow and expose the same evidence through CLI, JSON, Markdown, and read-only TUI.

- [ ] T078 [P] Create a disposable macOS demo fixture and reproducible test project in `tests/fixtures/e2e-demo/README.md`, `tests/fixtures/e2e-demo/go.mod`, and `tests/fixtures/e2e-demo/auth_test.go` with intentionally failing then passing test states (depends on T036, T047, T060, T069, T077).
- [ ] T079 [CAP1][CAP2][CAP3][CAP4][CAP5][CAP6] Add the real macOS Claude/test/edit/commit workflow harness in `tests/integration/e2e_macos_claude_test.go`, gated by explicit local availability checks and never requiring network access (depends on T078).
- [ ] T080 [CAP7][CAP8] Add end-to-end CLI, JSON, Markdown, and TUI parity assertions for task/session/transcript/hook/file/test/edit/commit evidence in `tests/integration/e2e_output_parity_test.go` (depends on T079).
- [ ] T081 [P] Add failure-isolation end-to-end checks for recorder, hook, filesystem, and Git integration outages in `tests/integration/e2e_failure_isolation_test.go` (depends on T079).
- [ ] T082 [P] Add constitution conformance assertions for local-only operation, evidence/enrichment labels, raw capture authority, safe failure, and MVP exclusions in `tests/integration/constitution_conformance_test.go` (depends on T079-T081).
- [ ] T083 [P] Update `specs/001-local-flight-recorder/quickstart.md` with the final macOS command/output expectations and link each required evidence class to its contract (depends on T080-T082).
- [ ] T084 Run the complete documented validation suite from `specs/001-local-flight-recorder/quickstart.md` with `go test ./...`, `go vet ./...`, `gofmt -l .`, and native build checks; capture failures in `specs/001-local-flight-recorder/converge.md` if any (depends on T083).
- [ ] T085 Run `$speckit-analyze` against `spec.md`, `plan.md`, and `tasks.md`; resolve any cross-artifact findings in the appropriate artifact and record the resolution in `specs/001-local-flight-recorder/converge.md` (depends on T084).
- [ ] T086 Run `$speckit-converge` after implementation, append any remaining unbuilt work to `specs/001-local-flight-recorder/tasks.md`, and preserve the MVP exclusions (depends on T085).

## Dependencies and Execution Order

### Phase Dependencies

- Phase 1 (Setup) has no feature dependency and must complete before all other phases.
- Phase 2 (Foundation) depends on Phase 1 and blocks all task, capture, integration, query,
  and TUI work.
- Phase 3 (Task lifecycle) depends on Phase 2.
- Phase 4 (PTY runner) depends on Phases 2-3.
- Phase 5 (Claude hooks) depends on Phases 2-4 because correlation requires stored task/session
  context and PTY sessions.
- Phase 6 (Workspace and Git) depends on Phases 2-5 for event storage, task/session context,
  and correlation labels.
- Phase 7 (Inspection and export) depends on Phases 2-6 because it reads all evidence types.
- Phase 8 (TUI) depends on Phase 7 and shares its query layer.
- Phase 9 (End-to-end verification) depends on all prior phases.

### Capability Completion Order

```text
CAP1 Foundation
  → CAP2 Task lifecycle
  → CAP3 PTY runner
  → CAP4 Claude hooks
  → CAP5 Workspace snapshots ─┐
  → CAP6 Git linking          ├→ CAP7 Query/export → CAP8 TUI → E2E/convergence
```

CAP5 and CAP6 can proceed in parallel after CAP4 where their shared event contracts are stable.
Within Phase 7, query types and core queries precede independent renderers. Within Phase 8,
TUI model, views, and no-mutation tests follow the shared query layer.

### Parallel Execution Examples

- After T001, T002-T005 can proceed in parallel where their files do not overlap.
- After T009, T011 and T013 can proceed in parallel; T012 waits for both schema and blob
  decisions where applicable.
- After T019, task command wiring and lifecycle test preparation can proceed in parallel, but
  T022 must follow T020.
- After T027, PTY launch work and fake CLI fixture work can proceed in parallel.
- After T037, hook fixtures, installer work, and normalization tests can proceed in parallel.
- After T048, workspace enumeration and Git installer work can proceed in parallel; their
  combined timeline test waits for both.
- After T061, timeline/inspect, search, CLI rendering, and export serializers can proceed in
  parallel when they use only the stable query contract.
- After T070, task-list and timeline views can proceed in parallel with detail-view preparation.
- After T079, parity, failure-isolation, and constitution-conformance review tasks can proceed
  in parallel.

## Independent Test Criteria by Capability

- **CAP1 / US1**: Repeat `vision init` in a temporary Git repository; persist/read an event and
  blob; prove no network dependency and no duplicate initialization.
- **CAP2 / US2**: Start, status, stop, interrupt, and recover one task; verify lifecycle events
  and active-task uniqueness.
- **CAP3 / US3**: Run the fake interactive CLI; compare terminal bytes, signals, resize,
  duration, exit status, and recorder-failure behavior with direct execution.
- **CAP4 / US4**: Replay all hook fixtures; verify original JSON, normalized categories,
  correlation, unknown/malformed retention, and fail-open behavior.
- **CAP5 / US5**: Apply fixture file changes and notification bursts; verify settled snapshots,
  digests/diffs, created/modified/deleted/unchanged states, and attribution labels.
- **CAP6 / US6**: Commit in temporary repositories with and without an active task; verify
  association, unchanged commit contents, and fail-open hook behavior.
- **CAP7 / US7-US8**: Query a fixed evidence fixture; compare timeline/inspect/history/search,
  JSON, and Markdown for identical IDs and deterministic ordering.
- **CAP8 / US9**: Navigate a fixture in the TUI; verify required views, empty states, CLI parity,
  and zero mutations.
- **End-to-end**: Complete the macOS Claude/test/edit/commit workflow and verify every required
  evidence class through CLI, exports, and TUI.

## Suggested MVP Scope

The Vision MVP is the complete vertical slice through T086: local foundation, explicit task
boundaries, PTY capture, documented Claude hooks, workspace snapshots, Git links, inspection/
export, read-only TUI, and end-to-end verification. The earliest demonstrable checkpoint is
T025 (local initialization plus task lifecycle); the first forensic slice is T036 (task plus
interactive raw PTY evidence). No excluded roadmap item is part of the MVP.

## Implementation Strategy

1. Complete Phase 1 and Phase 2 before parallelizing feature work.
2. Deliver and validate the explicit task + PTY slice at T036.
3. Add hook and workspace/Git enrichments while preserving raw capture as source record.
4. Add query/export, then the read-only TUI over the shared query layer.
5. Run the complete macOS workflow, analyze cross-artifact consistency, and converge before
   treating the MVP as complete.

## Format Validation

All implementation tasks use the required `- [ ] T###` checkbox format. Tasks that can safely
run in parallel include `[P]`. Capability/user-story work includes `[CAPn]` and/or `[USn]`
labels. Every task contains at least one exact source or test path and states ordering
dependencies in its description or phase dependency section.
