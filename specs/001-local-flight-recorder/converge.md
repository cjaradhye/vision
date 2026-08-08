# Convergence Notes

This file records gaps discovered during Phase 9 (End-to-End Verification, T078-T084) that
did not block those tasks' completion but are worth tracking before the next
`$speckit-converge` pass (T086, out of scope for the T078-T084 work this file was created
during).

## Resolved: `$speckit-analyze` findings F1 and F2 (T085)

`$speckit-analyze` (T085) surfaced two MEDIUM findings against the artifacts below; both were
resolved by editing the spec/contract, not the code (F1) or by removing unused code to match
the spec (F2). See the full analysis report in this session's transcript for the complete
finding table; both are also cross-referenced from the Known Gap section below.

- **F1** — `spec.md` (Scope bullet, Capability 5 Technical Design, two acceptance scenarios),
  `capabilities/05-workspace-evidence.md` (Technical Design, one acceptance scenario), and
  `spec.md`'s FR-011 claimed Vision uses real OS filesystem-notification events ("Filesystem
  notifications trigger debounced rescans") to trigger workspace snapshots. That mechanism was
  never built — Phase 6 (T051) implemented boundary-triggered debounced snapshots instead (at
  `vision start`/`vision stop` and before/after each `vision run`), deliberately avoiding a new
  fsnotify-equivalent dependency per the constitution's Minimal, Testable Design principle. All
  five locations were reworded to describe the boundary-triggered mechanism actually
  implemented; no acceptance-scenario behavior changed, only the technical-design language and
  two Given clauses that referenced "notifications" as the triggering input.
- **F2** — resolved via option 2 from the Known Gap entry below: `EventTestResult`
  (`"test_result"`) was removed from `internal/recorder/events.go`,
  `internal/render/classify.go`, and `contracts/event-contract.md`'s Initial Event Types list,
  since nothing produced it. `contracts/event-contract.md` now explicitly documents that
  test/command pass-fail evidence is carried by `command_started`/`command_finished`'s
  `exit_code` field, per Evidence Over Inference (Vision does not claim a structured test
  result it never actually parsed). `quickstart.md` and
  `tests/integration/e2e_macos_claude_test.go`'s comments were updated to stop referencing the
  removed identifier. Full `go test ./...`/`go vet ./...`/`gofmt -l .`/build suite re-verified
  clean after the change.

## Known Gap: `test_result` event type has no producer

**Status**: Resolved above (F2) by removing the unused event type — see the T085 section for
the resolution. The rest of this entry is preserved for historical context on how the gap was
discovered and the options that were considered.

`internal/recorder.EventTestResult` (`"test_result"`) is defined in the event type constants,
listed in `contracts/event-contract.md`'s "Initial Event Types", and classified as a derived
observation in `internal/render/classify.go`. However, no code path in `cmd/vision` (or
anywhere else) ever appends an event of this type — Vision has no parser that inspects a
wrapped command's output (e.g. `go test ./...`) and derives a structured pass/fail result from
it.

This was discovered while writing `tests/integration/e2e_macos_claude_test.go` (T079), which
needs to observe "a failed test... and a passing test" per `spec.md`'s Primary End-to-End
Scenario and `quickstart.md`'s Manual End-to-End Validation section. Per quickstart.md's own
documented acceptance criteria, the intended observable evidence for a test result is the
wrapping `command_finished` event's `exit_code` (a `command_started`/`command_finished` pair
already fully implemented since Phase 4), not a dedicated `test_result` event — so T079 uses
that existing evidence and is not blocked by this gap. `quickstart.md`'s new "Full End-to-End
Walkthrough" section (T083) documents this explicitly in its evidence-class table.

If a future feature wants Vision to actually parse test output (e.g. recognizing `go test`,
`pytest`, or similar tool output formats and emitting a real `test_result` event with
pass/fail/count fields), that is new capability work belonging to a Phase 6/7-equivalent
task, not a Phase 9 verification task. Options for that future work:

1. Add an opt-in output parser keyed off the wrapped command name (`go test`, `pytest`, etc.),
   run over the same transcript bytes already captured, emitting `test_result` events derived
   from that parse — consistent with Capture Fidelity (the raw transcript remains the source
   record; the parse is a derived observation, same as `workspace_snapshot`/`file_change`).
2. Alternatively, retire `EventTestResult` from the event contract and rely permanently on
   `command_finished`'s `exit_code`, if a dedicated parser is judged out of MVP scope per the
   constitution's Minimal, Testable Design principle and `old-docs/POA.md`'s exclusions.

Either direction is a deliberate product decision, not something T078-T084 should resolve
unilaterally.

## `$speckit-converge` Result (T086)

**Outcome: ✅ Converged — the implementation satisfies the spec, plan, and tasks.**

`tasks.md` is unchanged by this pass (no `## Phase 10: Convergence` section was appended) —
zero actionable findings were produced. All 86 tasks (T001-T086, including this one) are now
`[x]`.

### POA.md's 12-point Definition of Done — verified with evidence

1. **`vision init` works in a Git repository.** Verified directly: creates `.vision/`
   (SQLite + blob store), is idempotent on repeat, fails with an actionable diagnostic and
   creates nothing outside a Git repository (`tests/integration/init_test.go`, plus a manual
   run in this session). Also installs the local post-commit hook (see #8).
2. **`vision start` creates an active task.** Verified: exact title persisted, one
   `task_started` event, a second concurrent `start` is rejected without disturbing the first
   task (`internal/repository/tasks_test.go`, `tests/integration/task_lifecycle_test.go`, and a
   manual run in this session).
3. **`vision run -- claude` preserves interaction and captures raw PTY input/output.** Proven
   against the deterministic PTY fixture standing in for `claude` (byte fidelity, long
   lines/binary/no-newline output, resize, SIGINT/SIGTERM forwarding, exact exit-code
   propagation — `internal/pty/runner_test.go`, `tests/integration/pty_runner_test.go`). A real
   `claude`-binary variant (`TestE2E_RealClaudeWorkflow`) exists and runs when `claude` is on
   `PATH` and `VISION_E2E_REAL_CLAUDE=1`; it legitimately skips in this environment (no `claude`
   binary present), which is the documented, expected gate — not a gap.
4. **Documented Claude hooks produce structured events.** Verified against recorded fixture
   JSON for every documented category (prompt/tool pre+post/tool failure/file/permission/
   session start+end) plus unknown/malformed/extra-field payloads
   (`tests/integration/claude_hooks_test.go`, `tests/fixtures/claude-hooks/manifest.json`).
5. **Hook and PTY events correlate to one session.** `vision run` sets
   `VISION_REPOSITORY_ID`/`VISION_TASK_ID`/`VISION_SESSION_ID`/`VISION_HOOK_INGEST=1` on the
   child's environment; `vision hook ingest` reads them and correlates, falling back to an
   uncorrelated (`session_id: null`) record rather than guessing when absent
   (`internal/claudehooks/correlation_test.go`).
6. **File changes show `session-associated` or `unattributed` labels.** Verified end-to-end in
   this session: a file edited inside a `vision run` session is `session-associated`; the same
   file's baseline/`vision start`/`vision stop` boundary observations are `unattributed`; no
   third label exists anywhere in the type system (`internal/workspace/attribution.go`,
   `tests/integration/workspace_cli_wiring_test.go`).
7. **Failed and passing tests appear in chronological order.** Verified via
   `tests/integration/e2e_macos_claude_test.go` (T079): a `go test ./...` run against the
   fixture module fails, a human-equivalent source edit is applied, a second run passes — both
   observable in order via their `command_started`/`command_finished` events (see the `[Known
   Gap]`/F2 resolution above for why this is `exit_code`-based rather than a dedicated
   `test_result` type).
8. **A commit links automatically without changing the commit.** Verified end-to-end in this
   session: `vision init` installs a non-destructive, chaining `post-commit` hook; a real
   `git commit` produces a `commit_created` event and a task-associated commit link;
   `git log`/`git cat-file` show byte-identical SHA/message/tree before and after
   (`tests/integration/git_post_commit_test.go`, and a manual run showing `history` reporting
   `commits=1`).
9. **`vision inspect HEAD` exposes the forensic record.** Verified manually in this session:
   resolves `HEAD` via a read-only `git rev-parse HEAD`, and prints the task, full timeline
   (labeled `[vision observation]`/`[structured enrichment]`/`[derived observation]`), sessions
   with raw-transcript blob references, workspace changes with attribution, and the linked
   commit.
10. **JSON and Markdown exports preserve event relationships.** Verified via golden fixtures
    and a parity test asserting identical event IDs/ordering/attribution between CLI, JSON, and
    Markdown for the same evidence set (`internal/render/json_export_test.go`,
    `internal/render/markdown_export_test.go`, `tests/integration/query_determinism_test.go`).
11. **The read-only TUI shows the same record without mutation.** Verified via a
    before/after checksum snapshot (Git objects, `.vision/vision.db`, blob store, working tree)
    across a scripted navigation sequence showing zero byte-level change
    (`tests/integration/tui_read_only_test.go`), CLI/TUI data parity
    (`tests/integration/cli_tui_parity_test.go`), and a manual `vision tui` run in this session
    navigating and quitting cleanly.
12. **Recorder and hook failures never block Claude Code or Git.** Verified structurally
    (PTY forwarding is decoupled from the recording tee via panic-safe `safeRecord`; `vision
    hook ingest` has no return path that can produce a non-zero exit; the installed
    post-commit hook line ends in `|| true` on top of its own always-exit-0 entrypoint) and
    behaviorally via chained failure injection across storage/blob/hook/Git in one test
    (`tests/integration/e2e_failure_isolation_test.go`, T081; plus the earlier
    `pty_failure_isolation_test.go`, `git_post_commit_test.go`'s unwritable-store case).

### Constitution conformance

All five principles (Local-First Evidence, Evidence Over Inference, Capture Fidelity, Safe
Failure, Minimal/Testable Design) have direct assertions in
`tests/integration/constitution_conformance_test.go` (T082) and were re-reviewed against the
current code: no network calls, no undocumented Claude Code internals, exactly two attribution
labels anywhere in the schema, raw PTY/hook blobs always byte-exact-retrievable, and no
production-safety claims beyond the documented prototype warning (FR-020).

### CLI/TUI parity, deterministic ordering, MVP exclusions

- CLI/TUI parity: `tests/integration/cli_tui_parity_test.go` (T076).
- Deterministic ordering (`timestamp ASC, sequence ASC, event_id ASC` everywhere, including
  forced-timestamp-collision cases): `tests/integration/query_determinism_test.go` (T068).
- MVP exclusions: `vision help`'s command surface was diffed against
  `contracts/cli-contract.md`'s documented set in `constitution_conformance_test.go`; no hosted
  storage, accounts, GUI/IDE capture, deterministic replay, OpenCode, analytics, or compliance
  command or code path exists anywhere in the tree.

### Final validation suite (re-run at T086 time)

```
gofmt -l .                              → clean
go vet ./...                            → clean
go test ./... -count=1                  → ok (all packages; one legitimate skip:
                                            TestE2E_RealClaudeWorkflow, no `claude` on PATH)
go build -o ./bin/vision ./cmd/vision   → succeeds
```

`old-docs/POA.md` is unmodified (confirmed via `git diff old-docs/POA.md` — empty).

### Next steps

None required for this feature's specified MVP scope. Recommended: review/open a PR. Any
future work (e.g. a real test-output parser reintroducing a `test_result` event, or real
filesystem-notification integration) is new capability work for a future feature, not a gap in
this one.
