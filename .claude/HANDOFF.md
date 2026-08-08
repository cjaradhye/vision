# Vision Spec Kit Handoff

This repository is being handed to Claude Code for the remaining Spec Kit workflow and
implementation.

Read these first:

```text
../speckit.md
.specify/memory/constitution.md
specs/001-local-flight-recorder/spec.md
specs/001-local-flight-recorder/plan.md
specs/001-local-flight-recorder/tasks.md
specs/001-local-flight-recorder/analyze.md
```

The parent guide, `../speckit.md`, contains the complete Vision context and the intended
inputs for every Spec Kit skill. Preserve the product boundary and do not modify `POA.md`.

## Project context

Vision is a macOS-first, local, single-developer flight recorder for Claude Code-assisted
development. The MVP is a Go native CLI with:

- SQLite structured metadata.
- Local content-addressed blobs.
- Raw PTY capture as the authoritative session record.
- Documented Claude Code hooks as structured enrichment.
- Hybrid filesystem notifications and snapshots.
- Local post-commit linking.
- Timeline, inspection, search, JSON/Markdown export, and a read-only TUI.

The MVP does not include hosted storage, accounts, GUI/IDE capture, deterministic replay,
hidden context inspection, exact AI/human attribution, analytics, compliance, or OpenCode.

## What has already been completed

The repository metadata shows that Spec Kit was initialized for the Codex integration:

- `.specify/feature.json` points to `specs/001-local-flight-recorder`.
- `.specify/init-options.json` records Spec Kit `0.16.0`, sequential feature numbering,
  shell scripts, and Codex integration.
- `.specify/integration.json` records Codex as the active integration.

Completed artifacts:

- `.specify/memory/constitution.md`
  - Five principles: local-first evidence, evidence over inference, capture fidelity, safe
    failure, and minimal/testable design.
  - MVP constraints and development workflow.
  - Version `1.0.0`, ratified `2026-08-07`.
- `specs/001-local-flight-recorder/spec.md`
  - Product promise, scope, deferred roadmap, clarifications, and eight capability seams.
  - The main spec contains the capability requirements inline.
- `specs/001-local-flight-recorder/plan.md`
  - Go/macOS architecture, SQLite/blob storage, PTY runner, Claude hooks, filesystem, Git,
    query layer, renderers, TUI, and test strategy.
- `specs/001-local-flight-recorder/research.md`
- `specs/001-local-flight-recorder/data-model.md`
- `specs/001-local-flight-recorder/quickstart.md`
- `specs/001-local-flight-recorder/tasks.md`
  - Dependency-ordered implementation tasks through end-to-end verification.
- `specs/001-local-flight-recorder/analyze.md`
  - Reports zero blocking findings and says requirement coverage is complete.
- `tasks/lessons.md`

## Important artifact discrepancy

Before implementation, resolve this contradiction:

`spec.md` links to these standalone files:

```text
capabilities/01-repository-storage.md
capabilities/02-task-lifecycle.md
capabilities/03-pty-runner.md
capabilities/04-claude-hooks.md
capabilities/05-workspace-evidence.md
capabilities/06-git-linking.md
capabilities/07-query-export.md
capabilities/08-read-only-tui.md
```

Those files are not currently present in the repository listing, although `analyze.md`
claims they were added. Either create them from the inline capability sections in
`spec.md`, or correct the links and analysis report. Do not proceed to implementation with
this contradiction unresolved.

## Remaining Spec Kit workflow

Run these skills in this order. Use the prompts below as the complete task input.

### 1. `/speckit-clarify`

```text
Read ../speckit.md, .specify/memory/constitution.md, spec.md, plan.md, tasks.md, and
analyze.md before changing anything.

Resolve all remaining ambiguity without expanding the MVP. Use the decisions already
recorded in spec.md and POA.md:

- One project feature with eight capability specifications.
- The eight capabilities are repository/storage, task lifecycle, PTY runner, Claude hooks,
  filesystem evidence, Git linking, query/export, and read-only TUI.
- Raw PTY bytes are authoritative; documented Claude hook events are enrichments.
- Attribution is only `session-associated` or `unattributed`.
- Hook, recorder, filesystem, and Git integrations fail open.
- Commit linking never rewrites commits.
- Tasks have explicit `vision start` and `vision stop` boundaries.
- Only the MVP is in scope; future features stay deferred.

Do not ask the user questions. Record resolved decisions in
specs/001-local-flight-recorder/clarifications.md and update spec.md only if necessary.
The final specification must contain no `[NEEDS CLARIFICATION]` markers.
```

Expected result: `clarifications.md` exists and `spec.md` has no unresolved markers.

### 2. `/speckit-checklist`

```text
Read ../speckit.md, the constitution, spec.md, all capability specs, plan.md, research.md,
data-model.md, contracts, quickstart.md, and tasks.md.

Generate and complete a requirements quality checklist at
specs/001-local-flight-recorder/checklists/requirements.md.

Verify:

- Product value and debugging outcomes are clear.
- Scope is bounded to the local Claude Code MVP.
- All eight capability areas are represented.
- No clarification markers remain.
- Requirements are testable and unambiguous.
- Every story has independent Given/When/Then scenarios.
- Recorder, hook, filesystem, and Git failure isolation is explicit.
- PTY evidence, hook evidence, snapshots, tests, and commits connect through the event model.
- Deterministic ordering is defined.
- The event schema and Claude hook contract exist.
- The plan identifies the Go/macOS/SQLite/blob/PTY boundaries.
- Fixture tests cover PTY and Claude hook behavior.
- The TUI is read-only and shares the query layer.

Resolve failures at their source and rerun the checklist until all applicable items pass.
Do not modify POA.md.
```

Expected result: a completed checklist with no unexplained failures.

### 3. `/speckit-implement`

```text
Read ../speckit.md, POA.md, the constitution, spec.md, all capability specs, plan.md,
contracts, checklist, analyze.md, and tasks.md.

First resolve the capability-file discrepancy documented in HANDOFF.md. Do not silently
mark the analysis as passing while spec.md links to missing files.

Then execute every unchecked task in tasks.md in dependency order.

Implementation requirements:

1. Build a Go single-binary CLI for macOS.
2. Implement idempotent `vision init` and repository-local `.vision/` storage.
3. Implement explicit `vision start`, `vision stop`, and `vision status`.
4. Implement `vision run -- <command> [args...]` using a PTY with terminal passthrough.
5. Persist raw bidirectional PTY data and append-only typed events.
6. Install documented Claude Code hooks without replacing user hooks.
7. Normalize hook JSON, retain original payloads, and fail open.
8. Correlate hook events with PTY sessions using observable data only.
9. Implement debounced filesystem snapshots and evidence-based attribution labels.
10. Implement fail-open post-commit linking without rewriting Git commits.
11. Implement the shared query layer, timeline, inspect, history, search, and exports.
12. Implement the read-only TUI without command execution or repository mutation.

Testing requirements:

- Unit tests for storage, events, lifecycle, snapshots, renderers, contracts, and TUI state.
- Fake interactive CLI PTY fixtures.
- Recorded Claude hook JSON fixtures.
- Temporary Git repository integration tests.
- Failure-isolation tests proving recorder failures never alter child or Git exit status.
- Formatting, vet, build, unit, integration, and end-to-end checks.

Mark tasks complete only after implementation and tests pass. Keep all deferred features out
of the implementation. Do not modify POA.md.
```

Expected result: Go source, tests, updated task checkboxes, and test/build evidence.

### 4. `/speckit-converge`

```text
Read ../speckit.md, POA.md, the constitution, spec.md, all eight capability specs, plan.md,
contracts, checklist, tasks.md, and the current codebase.

Assess the implementation against every MVP requirement and append dependency-ordered tasks
for any missing behavior. Verify this complete workflow:

1. `vision init` works in a Git repository.
2. `vision start` creates an active task.
3. `vision run -- claude` preserves interaction and captures raw PTY input/output.
4. Documented Claude hooks produce structured events.
5. Hook and PTY events correlate to one session.
6. File changes show `session-associated` or `unattributed` labels.
7. Failed and passing tests appear in chronological order.
8. A commit links automatically without changing the commit.
9. `vision inspect HEAD` exposes the forensic record.
10. JSON and Markdown exports preserve event relationships.
11. The read-only TUI shows the same record without mutation.
12. Recorder and hook failures never block Claude Code or Git.

Also verify constitution conformance, CLI/TUI parity, deterministic ordering, and MVP
exclusions. Write the final status and evidence to
specs/001-local-flight-recorder/converge.md. Do not claim convergence while unbuilt tasks
remain; append them to tasks.md instead. Do not modify POA.md.
```

Expected result: `converge.md` contains verified evidence or explicit remaining tasks.

## Handoff completion criteria

Claude Code should not consider this handoff complete until:

- The missing capability files are reconciled.
- `clarifications.md` exists and has no unresolved markers.
- `checklists/requirements.md` exists and passes.
- Implementation tasks are executed or explicitly marked blocked with evidence.
- `analyze.md` reflects the final artifact set.
- `converge.md` reflects actual code/test status.
- `POA.md` remains unchanged.
