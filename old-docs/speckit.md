# Vision Spec Kit Command Inputs

This document contains the complete, copy-paste-ready inputs for running the GitHub Spec
Kit workflow for Vision.

Run these commands from the Vision project root:

```text
/Users/aradhye.swarup/Documents/personal/vision
```

Do not modify `POA.md` during this workflow. Use it as implementation context only.

The repository currently contains:

- `PRD.md` — product requirements and positioning.
- `features.md` — v1 feature catalog and deferred roadmap.
- `POA.md` — agreed architecture, implementation sequence, and acceptance criteria.
- Existing draft artifacts under `specs/001-vision-mvp/`.

The final project is a macOS-first, hackathon-only local flight recorder for Claude Code.
It is implemented in Go as a native CLI with SQLite metadata, local blob storage, PTY
capture, Claude Code hook ingestion, filesystem snapshots, Git commit linking, CLI
inspection/export, and a read-only TUI.

## Global instructions for every command

Use the existing project context before making decisions:

1. Read `PRD.md`, `features.md`, and `POA.md`.
2. Read `.specify/memory/constitution.md` if it exists.
3. Inspect existing files under `specs/001-vision-mvp/` before replacing anything.
4. Preserve the existing product boundary: local, single-developer, macOS-first, Claude
   Code-focused, debugging-oriented.
5. Do not expand the MVP into a hosted platform, analytics product, compliance system, IDE
   integration, or deterministic replay engine.
6. Prefer evidence-based language. Never claim hidden model context or exact AI/human
   authorship when it was not directly recorded.
7. Do not change `POA.md`.

The implementation language and architecture belong in the plan stage, but are already
decided by `POA.md`: Go, pure-Go single binary, SQLite, local blobs, PTY capture, documented
Claude hooks, hybrid filesystem snapshots, Git post-commit linking, shared query layer, and
read-only TUI.

---

## 1. `/speckit.constitution`

### Input

```text
Establish the Vision project constitution using these non-negotiable principles:

1. Local-First Evidence: Vision must operate without a required hosted service, account,
   or network connection. Recorded evidence remains local unless explicitly exported.

2. Evidence Over Inference: Vision must distinguish observable evidence from interpretation.
   It must not claim hidden model context, exact authorship, intent, causality, or
   AI-versus-human percentages when those facts were not directly recorded.

3. Capture Fidelity: Raw observable session data is the source record. Structured events
   may enrich or index raw records but must not silently rewrite, replace, or overstate them.

4. Safe Failure: Recording failures must never block, corrupt, or materially change the
   developer's command, Claude Code session, filesystem changes, or Git operation.

5. Minimal, Testable Design: Every capability must have deterministic acceptance scenarios
   and fixture-based tests where external tools are involved. Prefer the smallest design
   that proves the forensic workflow.

Add these project constraints:

- The MVP targets macOS and Claude Code.
- The implementation language is Go and the deliverable is a single native binary.
- Structured metadata uses SQLite; large raw payloads use local blobs.
- The MVP uses documented Claude Code hooks plus PTY capture.
- The MVP must not depend on undocumented Claude Code internals or local logs.
- Raw transcript capture is intentionally prototype-only and has no automatic secret
  redaction requirement.
- OpenCode is deferred as a future compatibility target.

Add this development workflow:

- Specifications are reviewed before planning.
- Plans are reviewed before task generation.
- Checklists and cross-artifact analysis pass before implementation.
- Implementation follows dependency-ordered tasks.
- Convergence runs after implementation.
- Technical decisions are recorded in Spec Kit artifacts.

Governance requirements:

- The constitution supersedes conflicting project practices.
- Amendments require a semantic version, sync impact report, and review against active specs.
- Major changes remove or redefine principles.
- Minor changes add principles or materially expand governance.
- Patch changes clarify wording without changing governance meaning.
- Every implementation review checks constitution conformance.

Use ISO dates and version the initial constitution as 1.0.0, ratified on 2026-08-07.
Do not leave unexplained placeholder tokens in the constitution.
```

### Expected artifact

`.specify/memory/constitution.md` with five declarative principles, project constraints,
workflow rules, governance, and a sync impact report.

### Validation

- No unexplained `[PLACEHOLDER]` tokens remain.
- Every principle is testable and uses normative language.
- The constitution does not require hosted services or broad product scope.

---

## 2. `/speckit.specify`

### Input

```text
Create the baseline feature specification for the Vision MVP: a macOS-first, local,
single-developer flight recorder for Claude Code-assisted development.

Product promise:

Vision reconstructs the observable evidence behind an AI-assisted code change. Git records
what changed; Vision records how the change came to exist.

Primary user:

A software developer debugging work performed with Claude Code in a Git repository.

Primary workflow:

vision init
vision start "Fix authentication timeout"
vision run -- claude
vision run -- go test ./...
vision timeline
vision inspect HEAD
vision stop

The workflow must show a task, Claude session, raw terminal transcript, structured Claude
hook events, file changes, a failed test, a human edit, a passing test, and a linked Git
commit.

Define these independently testable user stories:

1. Initialize a repository and local storage.
2. Start, inspect, and stop an explicit debugging task.
3. Run an interactive command through a PTY without breaking terminal behavior.
4. Capture raw Claude Code input/output and documented hook events.
5. Detect workspace changes through debounced snapshots.
6. Link commits to the active task without changing commit contents.
7. Inspect timelines, commits, history, and search results.
8. Export task evidence as JSON and Markdown.
9. Browse recorded evidence in a read-only TUI.

Required non-functional behavior:

- Core operation is local and does not require a network or hosted account.
- Raw PTY evidence is authoritative; hook events are structured enrichments.
- Recording failures never block the observed command, Claude session, or Git commit.
- Unknown hook event types are retained rather than causing failure.
- CLI, export, and TUI use deterministic event ordering.

In scope:

- Go/macOS CLI.
- SQLite metadata and local content-addressed blobs.
- Explicit task lifecycle.
- Generic command wrapper with Claude Code as the first-class integration.
- PTY capture.
- Documented Claude Code hooks for prompt, tool, permission, file, and session events.
- Hybrid filesystem notification and snapshot tracking.
- Automatic local post-commit linking.
- Timeline, inspect, history, search, JSON/Markdown export, and read-only TUI.

Out of scope:

- Hosted storage, accounts, or team dashboards.
- GUI/IDE capture not launched through Vision.
- Deterministic replay.
- Hidden context inspection or semantic prompt reconstruction.
- Precise AI-versus-human contribution percentages.
- Productivity scoring, compliance reporting, and model comparison.
- OpenCode integration in the MVP.

Use measurable success criteria and Given/When/Then acceptance scenarios. Avoid unresolved
clarification markers where a reasonable decision is already established by this input or
POA.md.
```

### Expected artifact

`specs/001-vision-mvp/spec.md` containing the overall MVP scope, prioritized stories,
requirements, edge cases, assumptions, and success criteria.

### Validation

- Scope is bounded to the nine user journeys above.
- Every story is independently testable.
- No future roadmap item appears as an MVP requirement.
- Requirements distinguish raw evidence from interpretation.

---

## 3. `/speckit.clarify`

### Input

```text
Clarify the Vision MVP specification, but do not ask the user questions. Resolve ambiguity
using the following decisions and write the resolved answers back into the spec or a
clarifications artifact:

- Use one project feature with eight capability specifications.
- The eight capabilities are:
  1. Repository and local storage foundation.
  2. Task lifecycle.
  3. Generic PTY command runner.
  4. Claude Code hook ingestion.
  5. Filesystem snapshots and change evidence.
  6. Git commit linking.
  7. Timeline, inspection, search, and export.
  8. Read-only terminal explorer.
- Include technical design in the capability specifications as well as behavior and
  acceptance scenarios.
- Specify only the MVP. Keep future work as a deferred roadmap.
- Use Claude Code hooks for structured enrichment and PTY capture as the raw observable
  record.
- Use evidence-based file attribution labels: `session-associated` and `unattributed`.
- Raw transcript capture is enabled for the hackathon prototype without automatic redaction.
- Hook handlers fail open and unknown hook events are retained.
- Commit linking uses a local post-commit hook and never rewrites commits.
- Explicit `vision start`/`vision stop` boundaries are required.

Record these as resolved clarifications. The final spec must contain no
`[NEEDS CLARIFICATION]` markers.
```

### Expected artifact

`specs/001-vision-mvp/clarifications.md` plus any targeted updates required in `spec.md`.

### Validation

- No unresolved clarification markers remain.
- Every decision is reflected in requirements, assumptions, or capability boundaries.
- Clarifications do not expand the MVP.

---

## 4. `/speckit.plan`

### Input

```text
Create the implementation plan for the Vision MVP using the approved specification and
constitution.

Technical context is fixed:

- Language: Go.
- Platform: macOS-first native binary.
- Project type: local CLI with read-only TUI.
- Storage: SQLite for structured metadata and content-addressed local blobs for large raw
  PTY transcripts, hook payloads, and diffs.
- Process execution: pseudo-terminal wrapper preserving interactive behavior, input/output,
  signals, terminal resizing, duration, and exit code.
- Claude integration: documented Claude Code hooks for prompt submission, tool pre-use,
  tool post-use, tool failures, file changes, permissions, session start, and session end.
- Filesystem: notification-triggered debounced workspace snapshots and digest/diff
  calculation for tracked and untracked files.
- Git: local post-commit hook that records commit SHA, branch, timestamp, and active task;
  hook failures must not fail commits.
- Querying: one read-only query layer shared by CLI, JSON export, Markdown export, and TUI.
- Testing: Go unit tests, fake interactive CLI fixtures, recorded Claude hook JSON fixtures,
  and temporary Git repository integration tests.
- Network: Vision itself has no network dependency.

Define these architectural boundaries:

cmd/vision/
internal/config/
internal/repository/
internal/storage/
internal/recorder/
internal/pty/
internal/claudehooks/
internal/workspace/
internal/git/
internal/query/
internal/render/
internal/tui/
tests/fixtures/
tests/integration/

Define the append-only event contract with stable IDs, task/session IDs, timestamp,
monotonic sequence, actor, event type, status, JSON payload, and optional blob digest.

Define session correlation between PTY and hooks without depending on undocumented Claude
Code files. Preserve the original hook JSON. Make all recording errors fail open.

Include a constitution check, data model, research notes, contracts, quickstart, and clear
phase boundaries. Do not introduce dependencies on hosted services, OpenCode, or replay.
```

### Expected artifacts

- `plan.md`
- `research.md`
- `data-model.md`
- `contracts/event-schema.md`
- `contracts/claude-hook.md`
- `quickstart.md`

### Validation

- Every capability maps to a package boundary and test strategy.
- The plan does not contradict the constitution.
- PTY, hook, filesystem, and Git producers all write the shared event model.
- Read-only consumers share one query layer.

---

## 5. `/speckit.checklist`

### Input

```text
Generate a requirements quality checklist for the Vision MVP.

The checklist must verify:

## Content quality

- The specification explains user value and debugging outcomes.
- The MVP scope is explicit.
- The specification does not silently promise hidden model context or exact attribution.
- The eight capability areas are clearly represented.

## Requirement completeness

- No clarification markers remain.
- Every requirement is testable and unambiguous.
- Every user story has independent acceptance scenarios.
- Failure isolation is specified for recorder, hook, and Git integrations.
- Raw PTY evidence, hook evidence, filesystem snapshots, and commits are connected.
- Deterministic ordering is defined.
- Assumptions and deferred work are explicit.

## Technical readiness

- The plan identifies Go/macOS/SQLite/local blob/PTY boundaries.
- The event schema and Claude hook contract exist.
- Fixture-based testing exists for external Claude and PTY behavior.
- The TUI is read-only and uses the shared query layer.

Mark each item complete only after reviewing the actual artifacts. Document any failures
and update the source artifact before marking the checklist complete.
```

### Expected artifact

`specs/001-vision-mvp/checklists/requirements.md` with checked items and notes.

---

## 6. `/speckit.tasks`

### Input

```text
Generate dependency-ordered implementation tasks for the Vision MVP.

Use the eight capability specs and the shared plan. Organize tasks into these phases:

1. Setup: Go module, command entrypoint, package layout, formatting, checks.
2. Foundation: repository detection, `.vision/` initialization, SQLite migrations,
   append-only event store, blob store, storage tests.
3. Task lifecycle: start, stop, status, interruption recovery, lifecycle tests.
4. PTY runner: child launch, terminal passthrough, timestamped raw input/output, signals,
   resize, exit status, failure isolation, fake CLI fixtures.
5. Claude hooks: non-destructive installer, JSON normalization, prompt/tool/permission/
   file/session categories, PTY correlation, unknown/malformed payload handling, fixtures.
6. Workspace and Git: snapshots, digest/diff calculation, debounce, attribution labels,
   post-commit integration, associated/unassociated commits, temporary Git repositories.
7. Inspection and export: shared query layer, timeline, inspect, history, search, JSON,
   Markdown, deterministic renderer tests.
8. TUI: task list, timeline navigation, event/session detail, transcript/evidence views,
   fixture-based no-mutation test.
9. End-to-end verification: real macOS Claude/test/edit/commit workflow, CLI/TUI parity,
   constitution/checklist verification, convergence.

Every task must have:

- A unique ID.
- A phase.
- A user-story or capability label where relevant.
- Exact source/test paths.
- Dependencies stated by ordering.
- A test requirement for behavior that can regress.

Do not generate tasks for hosted storage, deterministic replay, IDE integration, analytics,
compliance, OpenCode, or AI/human percentage scoring.
```

### Expected artifact

`specs/001-vision-mvp/tasks.md` with dependency-ordered tasks and exact paths.

---

## 7. `/speckit.analyze`

### Input

```text
Perform a read-only cross-artifact consistency analysis across:

- `.specify/memory/constitution.md`
- `spec.md`
- All eight capability specs under `capabilities/`
- `plan.md`
- `research.md`
- `data-model.md`
- `contracts/`
- `quickstart.md`
- `checklists/requirements.md`
- `tasks.md`

Check specifically for:

1. Requirements in `spec.md` missing from capability specs.
2. Capability requirements missing from the implementation plan.
3. Data model fields that cannot support event relationships or deterministic ordering.
4. Contract fields that disagree with the data model.
5. Tasks that occur before their prerequisites.
6. Tasks without implementation paths or tests.
7. Any conflict between PTY authority and structured Claude hook enrichment.
8. Any path that can block Claude Code, a wrapped command, or a Git commit on recorder
   failure.
9. Any accidental inclusion of deferred features.
10. Any contradiction with the constitution.

For every finding, cite the artifact and requirement/task ID, classify severity, and fix
blocking issues at the source. Re-run analysis until no blocking findings remain. Save the
final report as `analyze.md`.
```

### Expected artifact

`specs/001-vision-mvp/analyze.md` with findings, resolutions, and final pass status.

---

## 8. `/speckit.implement`

### Input

```text
Implement the Vision MVP by executing every unchecked task in `tasks.md` in dependency
order.

Before coding:

- Confirm the constitution, spec, plan, checklist, and analyze report are present.
- Do not modify `POA.md`.
- Keep the implementation scoped to macOS and Claude Code for this MVP.

Implementation requirements:

1. Build a Go single-binary CLI.
2. Implement idempotent `vision init` and local `.vision/` storage.
3. Implement task lifecycle commands.
4. Implement a PTY wrapper that preserves terminal behavior and raw bidirectional capture.
5. Implement content-addressed local blobs and append-only typed events.
6. Install documented Claude Code hooks without replacing user hooks.
7. Normalize and persist Claude hook events while failing open.
8. Correlate hook events with the PTY session without reading undocumented Claude state.
9. Track workspace changes using debounced notifications and snapshots.
10. Link commits using a local post-commit integration without changing commits.
11. Implement the shared query layer, timeline, inspect, history, search, and exports.
12. Implement a read-only TUI over the query layer.

Testing requirements:

- Add unit tests for every storage, event, lifecycle, diff, renderer, and contract behavior.
- Add fake interactive CLI PTY fixtures.
- Add recorded Claude hook JSON fixtures.
- Add temporary Git repository integration tests.
- Verify recorder failures never alter child or Git exit status.
- Run formatting, static checks, unit tests, and integration tests after each phase.

Do not silently mark tasks complete. Mark a task complete only after its implementation and
tests pass. If a task cannot be completed, document the blocker next to it and continue
only with independent tasks.
```

### Expected outputs

- Go source under the paths in `plan.md`.
- Unit and integration tests.
- Updated `tasks.md` checkboxes.
- Test and build evidence in the implementation summary.

---

## 9. `/speckit.converge`

### Input

```text
Assess the implemented Vision codebase against the constitution, `spec.md`, all eight
capability specs, `plan.md`, contracts, and `tasks.md`.

Verify the complete acceptance workflow:

1. `vision init` works in a Git repository.
2. `vision start` creates an active task.
3. `vision run -- claude` launches Claude interactively and captures raw PTY input/output.
4. Documented Claude hooks produce structured events.
5. Hook events and PTY events correlate to one session.
6. File changes appear with `session-associated` or `unattributed` evidence labels.
7. A failing test and later passing test appear in chronological order.
8. A Git commit links automatically without modifying the commit.
9. `vision inspect HEAD` exposes the complete forensic record.
10. JSON and Markdown exports preserve the event relationships.
11. The read-only TUI exposes the same record without repository mutation.
12. Recorder and hook failures do not block Claude Code or Git.

Check for missing, partial, or speculative implementation. For each gap:

- Append a new dependency-ordered task to `tasks.md`.
- Include exact implementation and test paths.
- Do not invent deferred features.

Run convergence again after implementing appended tasks. Finish only when every MVP
requirement is either verified by tests/evidence or represented by a remaining task.
Write the final result to `converge.md` with status, evidence, and remaining work.
```

### Expected artifact

`specs/001-vision-mvp/converge.md` containing verified acceptance evidence or explicit
remaining tasks.

---

## Full execution order

Run the commands in exactly this order:

```text
/speckit.constitution
/speckit.specify
/speckit.clarify
/speckit.plan
/speckit.checklist
/speckit.tasks
/speckit.analyze
/speckit.implement
/speckit.converge
```

Do not run `/speckit.implement` until checklist and analysis are passing. Do not call the
project complete until `/speckit.converge` verifies the full forensic workflow.
