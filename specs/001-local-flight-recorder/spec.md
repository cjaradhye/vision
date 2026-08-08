# Feature Specification: Local Flight Recorder

**Feature Branch**: `001-local-flight-recorder`

**Created**: 2026-08-07

**Status**: Draft

**Input**: User description: "Create the baseline feature specification for the Vision MVP: a macOS-first, local, single-developer flight recorder for Claude Code-assisted development."

## Product Promise

Vision reconstructs the observable evidence behind an AI-assisted code change. Git records
what changed; Vision records how the change came to exist.

## Primary User

A software developer debugging work performed with Claude Code in a Git repository.

## Scope

### In Scope

- A Go/macOS CLI delivered as one native binary for a single local developer.
- SQLite structured metadata and local content-addressed blobs for large raw payloads.
- Explicit task lifecycle with multiple Claude sessions, test runs, human edits, and commits
  inside one task.
- A generic command wrapper with Claude Code as the first-class integration.
- Interactive PTY capture and documented Claude Code hooks for prompt, tool, permission,
  file, and session events.
- Debounced workspace snapshot tracking at task, session, and command boundaries.
- Automatic local post-commit linking that never changes commit contents.
- Timeline, inspection, history, search, JSON and Markdown export, and read-only TUI
  browsing.

### Out of Scope

- Hosted storage, accounts, team dashboards, or network-dependent core operation.
- GUI or IDE capture that was not launched through Vision.
- Deterministic replay, hidden context inspection, or semantic prompt reconstruction.
- Exact authorship, intent, causality, productivity scoring, compliance reporting, model
  comparison, or precise AI-versus-human contribution percentages.
- OpenCode integration in the MVP.

### Deferred Roadmap

Future compatibility and product work remains outside this MVP specification. Candidates
include OpenCode integration, hosted or team evidence sharing, GUI/IDE capture, deterministic
replay, semantic prompt reconstruction, privacy controls such as automatic redaction,
authorship or contribution analysis, productivity and compliance reporting, and model
comparison.

## Clarifications

### Session 2026-08-07

- Resolved decision: one project feature contains eight capability specifications; the
  capability boundaries below are the planning and implementation seams for this MVP.
- Resolved decision: the eight capabilities are repository and local storage foundation;
  task lifecycle; generic PTY command runner; Claude Code hook ingestion; filesystem
  snapshots and change evidence; Git commit linking; timeline, inspection, search, and
  export; and read-only terminal explorer.
- Resolved decision: each capability specification includes behavior, technical design,
  and acceptance scenarios; future work is recorded only in the deferred roadmap.
- Resolved decision: Claude Code hooks provide structured enrichment, while PTY capture is
  the authoritative raw observable record.
- Resolved decision: file attribution uses only the evidence-based labels
  `session-associated` and `unattributed`.
- Resolved decision: raw transcript capture is enabled for this hackathon prototype and has
  no automatic redaction requirement.
- Resolved decision: hook handlers fail open, and unknown hook events are retained.
- Resolved decision: commit linking uses a local post-commit hook and never rewrites commits.
- Resolved decision: explicit `vision start` and `vision stop` boundaries are required for
  task lifecycle evidence.

## Capability Specifications

The eight capability specifications are also maintained as standalone planning artifacts:
[CAP1](capabilities/01-repository-storage.md),
[CAP2](capabilities/02-task-lifecycle.md),
[CAP3](capabilities/03-pty-runner.md),
[CAP4](capabilities/04-claude-hooks.md),
[CAP5](capabilities/05-workspace-evidence.md),
[CAP6](capabilities/06-git-linking.md),
[CAP7](capabilities/07-query-export.md), and
[CAP8](capabilities/08-read-only-tui.md).

### Capability 1 - Repository and Local Storage Foundation

**Behavior**: `vision init` establishes one repository-local Vision store, reports its state,
and can be repeated without deleting or duplicating evidence. Core operation works offline.

**Technical Design**: The single native Go binary creates repository-local `.vision/`
storage, SQLite metadata, and content-addressed local blobs for large raw payloads. Events
are append-only with stable identifiers, timestamps, typed JSON payloads, optional blob
references, and schema initialization that is safe to repeat.

**Acceptance Scenarios**:

1. **Given** a Git repository without Vision storage, **When** the developer runs
   `vision init`, **Then** SQLite metadata and local blob storage are created and the command
   succeeds without network access.
2. **Given** existing Vision metadata and blobs, **When** `vision init` runs again, **Then**
   existing records remain byte-for-byte readable and no duplicate initialization evidence is
   created.
3. **Given** a non-Git directory, **When** `vision init` runs, **Then** it fails with an
   actionable message and does not create a misleading repository record.

### Capability 2 - Task Lifecycle

**Behavior**: A developer explicitly starts one named debugging task, inspects its active
state, and explicitly stops it. Task boundaries contain multiple sessions, commands, file
observations, test results, human edits, and commits.

**Technical Design**: SQLite stores task identity, title, state, start and stop timestamps,
and active-task selection per repository. Lifecycle transitions append `task_started` and
`task_stopped` events; repeated or conflicting transitions fail safely without changing the
accepted state.

**Acceptance Scenarios**:

1. **Given** initialized storage with no active task, **When** the developer runs
   `vision start "Fix authentication timeout"`, **Then** exactly one active task and one
   task-start event are recorded with the exact title.
2. **Given** an active task, **When** the developer runs `vision status`, **Then** its title,
   identifier, timestamps, and active state are displayed.
3. **Given** an active task, **When** the developer runs `vision stop`, **Then** a task-stop
   event is appended and the task becomes stopped while its evidence remains readable.
4. **Given** no active task, **When** the developer runs `vision stop`, **Then** the command
   reports that there is no task to stop and does not create a false boundary.

### Capability 3 - Generic PTY Command Runner

**Behavior**: `vision run -- <command> [args...]` runs an arbitrary command interactively,
preserves terminal behavior and child exit status, and records command lifecycle and raw
terminal input/output.

**Technical Design**: The Go runner launches the child process in a macOS pseudo-terminal,
forwards bidirectional bytes and terminal signals, records process arguments, start and end
times, duration, and exit status, and stores raw PTY bytes in a local content-addressed
blob. Recorder errors are isolated from the child process.

**Acceptance Scenarios**:

1. **Given** an active task, **When** the developer runs a fixture interactive command
   through Vision, **Then** input, output, terminal controls, and supported signals behave as
   they do in a direct terminal run.
2. **Given** a wrapped command that exits with status 0 or a non-zero status, **When** it
   finishes, **Then** Vision returns that exact status to the shell and records it.
3. **Given** a persistence failure during execution, **When** the child command continues,
   **Then** the command's input, output, signals, and result are not materially changed.
4. **Given** binary output, long lines, or output without a newline, **When** the command
   completes, **Then** the raw captured bytes remain available without line-based rewriting.

### Capability 4 - Claude Code Hook Ingestion

**Behavior**: Vision ingests documented Claude Code prompt, tool, permission, file, and
session hook events as structured enrichments while retaining raw PTY evidence as the source
record.

**Technical Design**: Hook handlers accept documented payloads, retain the original payload,
normalize known event types into append-only typed events, and correlate them to the active
task and PTY session only when observable. Handlers fail open: malformed or unavailable
enrichment never blocks Claude Code or PTY capture. Unknown event types and fields are
retained as unknown structured events.

**Acceptance Scenarios**:

1. **Given** a wrapped Claude Code session, **When** a documented hook event arrives, **Then**
   its original payload and normalized enrichment are stored with observable task/session
   relationships.
2. **Given** an unknown hook event type, **When** it arrives, **Then** the event and original
   payload are retained and PTY capture continues.
3. **Given** a malformed hook payload or ingestion failure, **When** Claude Code continues,
   **Then** the hook handler fails open and does not block, alter, or corrupt Claude Code.
4. **Given** hook and PTY records disagree, **When** evidence is inspected, **Then** the PTY
   record remains authoritative and the hook record is labeled as structured enrichment.

### Capability 5 - Filesystem Snapshots and Change Evidence

**Behavior**: Vision records observable created, modified, deleted, and unchanged workspace
differences through debounced snapshots at meaningful task, session, and command boundaries.
It never asserts unsupported authorship.

**Technical Design**: Debounced snapshots are captured at task, session, and command boundaries
(`vision start`/`vision stop`, and before/after each `vision run`); snapshots compute
path-level differences against the previous snapshot and append workspace/file-change events.
Changes use only `session-associated` or `unattributed` attribution labels. Snapshot errors
are recorded as limitations and do not prevent other paths or the observed command from
continuing.

**Acceptance Scenarios**:

1. **Given** a baseline snapshot, **When** a file is created, modified, or deleted, **Then**
   the next settled snapshot records the corresponding change.
2. **Given** several edits to one file between two boundary snapshots, **When** the second
   snapshot settles, **Then** Vision records one stable observation rather than unbounded
   duplicates.
3. **Given** a file change whose actor is not directly observable, **When** it is displayed,
   **Then** the attribution is `unattributed`, never a human or AI percentage.
4. **Given** a change observed during a correlated session, **When** it is displayed, **Then**
   the only stronger label permitted is `session-associated`.

### Capability 6 - Git Commit Linking

**Behavior**: Vision associates a completed local Git commit with the active task without
changing the commit. A commit made without an active task remains unassociated.

**Technical Design**: A repository-local `post-commit` hook records the commit SHA, branch,
timestamp, and active task association after Git completes. The hook is best-effort and
fail-open; it never edits commit objects, commit messages, trees, or Git's exit result.

**Acceptance Scenarios**:

1. **Given** an active task, **When** a local commit completes, **Then** the post-commit hook
   records its SHA, branch, timestamp, and task association.
2. **Given** no active task, **When** a local commit completes, **Then** the commit remains
   valid and no task association is invented.
3. **Given** commit-link recording fails, **When** Git completes, **Then** the original Git
   result and commit contents remain unchanged.
4. **Given** a linked commit, **When** it is inspected, **Then** Git's original identity,
   message, author fields, tree, and contents are preserved.

### Capability 7 - Timeline, Inspection, Search, and Export

**Behavior**: CLI views and exports expose tasks, sessions, raw evidence, structured events,
file changes, test results, commits, and limitations in deterministic order. Search returns
stable source references. JSON and Markdown exports represent the same evidence set.

**Technical Design**: A shared read/query layer orders append-only events by timestamp and
stable event identifier, resolves task/session/commit relationships, and distinguishes raw
blob references from structured enrichments and interpretations. Export serializers consume
the same query results to produce JSON or Markdown without mutating records.

**Acceptance Scenarios**:

1. **Given** a fixture timeline, **When** the developer runs `vision timeline`, **Then** all
   records appear in deterministic chronological order with stable tie-breaking.
2. **Given** a commit or task identifier, **When** the developer runs `vision inspect` or
   searches for an event, **Then** matching records and source references are returned.
3. **Given** a completed task, **When** the developer runs JSON and Markdown export, **Then**
   both formats contain the same identifiers, event count, source references, limitations,
   and event order.
4. **Given** a missing raw blob or corrupt individual enrichment, **When** evidence is
   inspected, **Then** the limitation is explicit and unrelated records remain readable.

### Capability 8 - Read-Only Terminal Explorer

**Behavior**: The TUI lets the developer navigate tasks, timelines, sessions, raw transcript
references, file changes, command/test results, and commit details, then quit without
executing commands or changing repository or Vision state.

**Technical Design**: The TUI uses the same read/query layer as CLI inspection and exports,
renders a task list and detail views, and limits input handling to navigation, selection,
scrolling, and quit actions. It opens fixture evidence read-only and performs no writes.

**Acceptance Scenarios**:

1. **Given** recorded tasks, **When** the developer opens the TUI, **Then** a task list and
   deterministic navigation to each timeline are available.
2. **Given** a selected task, **When** the developer navigates its details, **Then** session,
   raw transcript references, file-change, command/test, and commit information are shown.
3. **Given** an empty repository or task without sessions, **When** the TUI opens, **Then** it
   shows an explicit empty state without attempting writes.
4. **Given** the TUI is open, **When** the developer navigates and quits, **Then** no task,
   evidence, filesystem, or Git mutation occurs.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Initialize Local Evidence (Priority: P1)

The developer initializes Vision in a Git repository so that task records and local evidence
can be created without an account, hosted service, or network connection.

**Why this priority**: Every later workflow depends on a usable local evidence store.

**Independent Test**: In a temporary Git repository, run `vision init` twice and verify that
the first run creates local storage and the second run preserves existing evidence.

**Acceptance Scenarios**:

1. **Given** a Git repository with no Vision storage, **When** the developer runs
   `vision init`, **Then** Vision creates its local metadata and raw-payload storage and
   reports that initialization succeeded.
2. **Given** an initialized repository with recorded evidence, **When** the developer runs
   `vision init` again, **Then** the command succeeds without deleting, rewriting, or
   duplicating existing evidence.
3. **Given** a repository with no network connection, **When** the developer runs
   `vision init`, **Then** initialization completes using only local resources.

### User Story 2 - Manage an Explicit Debugging Task (Priority: P1)

The developer starts a named debugging task, checks its state while working, and stops it
when the investigation is complete.

**Why this priority**: Explicit task boundaries give every captured event a user-understood
unit of investigation.

**Independent Test**: Initialize a fixture repository, start a task, inspect its status,
stop it, and verify the lifecycle events and final state.

**Acceptance Scenarios**:

1. **Given** initialized local storage and no active task, **When** the developer runs
   `vision start "Fix authentication timeout"`, **Then** Vision creates one active task
   with the exact title and records a task-start event.
2. **Given** an active task, **When** the developer runs `vision status` or inspects the
   task, **Then** Vision reports its title, identifier, start time, and active state.
3. **Given** an active task, **When** the developer runs `vision stop`, **Then** Vision
   records a task-stop event, marks the task stopped, and leaves all captured evidence
   readable.
4. **Given** no active task, **When** the developer attempts to start a second task,
   **Then** Vision refuses the ambiguous lifecycle transition without modifying the
   existing task.

### User Story 3 - Run Commands Through an Interactive PTY (Priority: P1)

The developer runs Claude Code, tests, or another command through Vision while retaining
normal interactive terminal behavior and exit status.

**Why this priority**: The recorder is useful only if it can observe real development
commands without disrupting them.

**Independent Test**: Run a fixture interactive CLI through `vision run --`, provide input,
observe output, resize or interrupt the process where supported, and compare the child
process result with a direct run.

**Acceptance Scenarios**:

1. **Given** an active task, **When** the developer runs `vision run -- claude`, **Then**
   Claude Code receives an interactive terminal and the developer can enter input and see
   output as in a direct terminal session.
2. **Given** a wrapped command that exits successfully, **When** it completes, **Then**
   Vision returns the same success result to the shell and records command start, finish,
   duration, and arguments.
3. **Given** a wrapped command that exits with a failure status, **When** it completes,
   **Then** Vision preserves that failure status for the shell and records it without
   replacing it with a recorder status.
4. **Given** a recorder persistence failure during a wrapped command, **When** the command
   continues or exits, **Then** the observed command's input, output, signals, and result
   are not materially changed by the failure.

### User Story 4 - Capture Claude Code Evidence (Priority: P1)

The developer can review the raw Claude Code terminal exchange together with structured
events received from documented Claude Code hooks.

**Why this priority**: This is the core forensic value: observable interaction plus useful
structured indexing of the interaction.

**Independent Test**: Replay a fixture PTY exchange and documented hook payloads without
Claude Code installed, then verify raw payloads, normalized events, and their session links.

**Acceptance Scenarios**:

1. **Given** a Claude Code command launched through Vision, **When** terminal input and
   output occur, **Then** the bidirectional raw PTY bytes are retained as authoritative
   session evidence.
2. **Given** documented prompt, tool, permission, file, or session hook payloads, **When**
   Vision receives them, **Then** it retains the original payload and records a structured
   event linked to the corresponding task and session where correlation is observable.
3. **Given** an unknown hook event type, **When** Vision receives it, **Then** the original
   event is retained as an unknown structured event and recording continues.
4. **Given** a hook event that cannot be correlated to a session, **When** Vision records
   it, **Then** it remains available with its observable metadata and is not assigned an
   unsupported session relationship.
5. **Given** raw PTY evidence and a structured hook event that appear inconsistent, **When**
   a timeline is displayed, **Then** raw PTY evidence remains unchanged and the hook event
   is shown as a structured enrichment rather than a replacement or inferred correction.

### User Story 5 - Track Workspace Changes (Priority: P1)

The developer can see files created, modified, deleted, or unchanged across meaningful task,
session, and command boundaries, including changes made outside Claude Code.

**Why this priority**: File changes connect observed activity to the resulting working tree
without claiming who authored each change.

**Independent Test**: Modify a fixture repository through a wrapped command and a separate
human edit, allow the tracker to settle, and compare recorded snapshots with the actual
working tree.

**Acceptance Scenarios**:

1. **Given** a tracked repository snapshot, **When** a file is created, modified, or deleted,
   **Then** the next debounced snapshot records the corresponding observable file change.
2. **Given** repeated edits to one file between two boundary snapshots, **When** the debounce
   window settles, **Then** Vision records one stable change observation rather than an
   unbounded duplicate sequence.
3. **Given** a file is changed by an unrecognized actor, **When** Vision displays the
   change, **Then** it labels the change as observable and unattributed rather than claiming
   Claude Code or human authorship.
4. **Given** a snapshot scan encounters an unreadable or rapidly changing path, **When** the
   scan completes, **Then** it records the limitation and continues tracking other paths.

### User Story 6 - Link Git Commits to Tasks (Priority: P1)

The developer can inspect which active debugging task was associated with a commit without
Vision changing the commit's content.

**Why this priority**: The linked commit is the durable bridge between Git's result and
Vision's evidence timeline.

**Independent Test**: Create commits with and without an active task in a fixture repository
and verify associations, commit identity, and unchanged commit contents.

**Acceptance Scenarios**:

1. **Given** an active task, **When** the developer creates a local Git commit, **Then**
   Vision records the commit identifier, branch, timestamp, and association to that task
   after the commit completes.
2. **Given** no active task, **When** the developer creates a local Git commit, **Then**
   Vision records the observable commit if available but leaves it unassociated with a
   task.
3. **Given** a commit with a known identifier, **When** Vision links it, **Then** the commit
   message, tree, author fields, and contents remain exactly as Git recorded them.
4. **Given** commit-link recording fails, **When** the Git operation completes, **Then** Git
   still returns its original result and the commit remains valid.

### User Story 7 - Inspect and Search Evidence (Priority: P2)

The developer can inspect a task or commit, browse task history, view a chronological
timeline, and search recorded evidence.

**Why this priority**: Inspection turns captured records into a practical debugging tool.

**Independent Test**: Load a fixed evidence fixture containing tasks, sessions, commands,
file changes, tests, and commits, then compare CLI output for timeline, inspect, history,
and search queries with expected results.

**Acceptance Scenarios**:

1. **Given** a task with a Claude session, raw transcript, file changes, test results, and
   a commit, **When** the developer runs `vision timeline`, **Then** Vision displays these
   records in deterministic chronological order with stable tie-breaking.
2. **Given** a commit identifier such as `HEAD`, **When** the developer runs
   `vision inspect HEAD`, **Then** Vision shows the commit and all observable evidence linked
   to it or its active task.
3. **Given** multiple completed tasks, **When** the developer runs `vision history`, **Then**
   Vision lists them in deterministic order with their lifecycle state and associated
   commit count.
4. **Given** recorded event text or identifiers, **When** the developer searches, **Then**
   Vision returns matching evidence with stable ordering and source references.
5. **Given** an interpretation is displayed, **When** the developer inspects it, **Then**
   Vision distinguishes it from directly recorded evidence and does not present unsupported
   authorship, intent, causality, or AI-versus-human percentages as fact.

### User Story 8 - Export Task Evidence (Priority: P2)

The developer can explicitly export a task's evidence as machine-readable JSON or readable
Markdown while preserving source references and event ordering.

**Why this priority**: Export enables sharing or archival without making hosted storage a
core dependency.

**Independent Test**: Export a fixed evidence fixture in both formats and compare the output
with golden files, including ordering, identifiers, raw-payload references, and limitations.

**Acceptance Scenarios**:

1. **Given** a completed task, **When** the developer runs `vision export --format json`,
   **Then** Vision writes valid JSON containing task metadata, ordered events, source
   references, commit links, and capture limitations.
2. **Given** a completed task, **When** the developer runs `vision export --format markdown`,
   **Then** Vision writes a readable chronological report containing the same evidence
   references and explicit distinction between raw records and enrichments.
3. **Given** an export destination cannot be written, **When** export is attempted, **Then**
   Vision reports the error without modifying the recorded local evidence.
4. **Given** an export contains raw transcript references, **When** the developer has not
   explicitly requested payload inclusion, **Then** the export identifies the local blob
   reference without silently claiming the payload was included.

### User Story 9 - Browse Evidence in a Read-Only TUI (Priority: P2)

The developer can browse recorded tasks and timelines interactively without the TUI running
commands or changing the repository.

**Why this priority**: A focused visual browser makes a dense forensic timeline easier to
navigate during debugging.

**Independent Test**: Open a fixed evidence fixture in the TUI, navigate each view, and
verify that no filesystem, Git, task, or evidence mutation occurs.

**Acceptance Scenarios**:

1. **Given** recorded tasks, **When** the developer opens the TUI, **Then** it shows a task
   list and allows keyboard navigation to a task timeline.
2. **Given** a selected task, **When** the developer navigates its timeline, **Then** the TUI
   can show session details, raw transcript references, file-change summaries, command and
   test results, and commit details.
3. **Given** the TUI is open, **When** the developer uses navigation or quit controls,
   **Then** the TUI performs only read operations and exits without modifying the repository
   or recorded evidence.

### Primary End-to-End Scenario

1. **Given** a clean macOS Git repository, **When** the developer runs `vision init`,
   `vision start "Fix authentication timeout"`, and `vision run -- claude`, **Then** a task,
   session, raw transcript, and structured Claude hook events are recorded.
2. **Given** the active task, **When** the developer runs `vision run -- go test ./...`
   and the test fails, **Then** the failed test result appears in the task evidence.
3. **Given** the same task, **When** a human edits a file and the developer reruns the test
   successfully, **Then** the timeline shows the observable edit and both test outcomes in
   deterministic order without assigning unsupported authorship.
4. **Given** the passing test and active task, **When** the developer creates a Git commit,
   runs `vision timeline`, and runs `vision inspect HEAD`, **Then** the commit is linked and
   the complete evidence chain is inspectable.
5. **Given** the completed task, **When** the developer runs `vision stop`, exports it, and
   opens it in the TUI, **Then** the same local record is available in both export formats
   and through read-only browsing.

### Edge Cases

- Initialization in a non-Git directory MUST fail with an actionable message and MUST NOT
  create a misleading commit-linked record.
- Starting or stopping a task repeatedly MUST be idempotent or fail without corrupting
  lifecycle state; it MUST NOT create duplicate boundary events for one accepted action.
- A wrapped command that receives an interrupt MUST retain observable bytes and process
  termination status while allowing the terminal to recover.
- A child command that emits binary data, very long lines, or no newline MUST remain
  capturable without changing the bytes presented to the terminal.
- Hook payloads with unknown fields, unknown event types, malformed optional fields, or
  delayed arrival MUST be retained when possible and MUST NOT stop PTY capture.
- A workspace with ignored files, deleted files, rename-like changes, or transient files
  MUST report only supported observable differences and MUST not infer intent.
- A commit made during a recorder outage MUST remain a valid Git commit even if no Vision
  association is recorded.
- Empty timelines, empty search results, missing blobs, and corrupt individual records
  MUST produce explicit diagnostics while leaving unrelated records readable.
- The TUI MUST handle a repository with no tasks and a task with no sessions without
  attempting writes.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Vision MUST provide `init`, `start`, `status`, `stop`, `run`, `timeline`,
  `inspect`, `history`, `export`, and read-only TUI entry points for the workflow described
  in this specification.
- **FR-002**: Vision MUST operate locally without a network connection, hosted service, or
  user account for initialization, recording, inspection, export, and TUI browsing.
- **FR-003**: Vision MUST support one explicitly active debugging task at a time, with
  durable start and stop boundaries and a task title, identifier, timestamps, and state.
- **FR-004**: Vision MUST run arbitrary commands through an interactive PTY while preserving
  terminal input/output behavior, signals, exit status, and command arguments.
- **FR-005**: Vision MUST retain raw bidirectional PTY bytes as authoritative source evidence
  for every wrapped session, including input, output, and process lifecycle data when
  observable.
- **FR-006**: Vision MUST capture documented Claude Code hook events for prompt, tool,
  permission, file, and session activity when those hooks are available, retaining original
  payloads alongside structured enrichments.
- **FR-007**: Vision MUST retain unknown hook event types and unknown payload fields without
  treating them as recording failures.
- **FR-008**: Vision MUST correlate hook events to a task and PTY session only when the
  relationship is observable; it MUST preserve uncorrelated events without inventing links.
- **FR-009**: Vision MUST record append-only events with stable identifiers, timestamps,
  task and session relationships where known, actor labels, event type, status, optional raw
  payload references, and typed payload data.
- **FR-010**: Vision MUST use SQLite for structured metadata and local content-addressed
  blobs for large raw payloads under repository-local Vision storage.
- **FR-011**: Vision MUST track workspace changes through debounced snapshots captured at
  task, session, and command boundaries, recording created, modified, deleted, and unchanged
  observations at
  task, session, and command boundaries where applicable.
- **FR-012**: Vision MUST label file changes with evidence-based attribution such as
  session-associated or unattributed and MUST NOT claim definitive AI-versus-human
  authorship.
- **FR-013**: Vision MUST record command results, including failed and passing test runs,
  with observable start, finish, duration, arguments, and exit status.
- **FR-014**: Vision MUST automatically associate a locally completed Git commit with the
  active task using commit identifier, branch, and timestamp, without changing commit
  contents; commits with no active task MUST remain unassociated.
- **FR-015**: Vision MUST isolate recording, persistence, indexing, and association failures
  so they never block, corrupt, or materially change a wrapped command, Claude Code session,
  filesystem change, or Git operation.
- **FR-016**: Vision MUST present CLI, JSON export, Markdown export, and TUI records in
  deterministic event order using stable tie-breaking when timestamps are equal.
- **FR-017**: Vision MUST provide timeline, commit/task inspection, task history, and
  evidence search with source references and explicit distinction between raw evidence and
  structured or interpretive enrichments.
- **FR-018**: Vision MUST export a selected task's evidence as JSON and Markdown, preserving
  identifiers, event order, source references, commit links, and known capture limitations.
- **FR-019**: Vision MUST provide a read-only TUI with task list, chronological timeline,
  session and raw transcript views or references, file-change summary, command/test results,
  commit details, keyboard navigation, and quit behavior; the TUI MUST NOT execute commands
  or mutate files, Git state, task state, or evidence.
- **FR-020**: Vision MUST display a prominent startup warning that raw terminal input/output
  is stored locally without automatic secret redaction; the MVP MUST NOT claim production
  privacy or security guarantees.
- **FR-021**: Vision MUST target macOS as the required platform, be delivered as one native
  binary implemented in Go, and support Claude Code as the first-class integration through
  documented hooks and PTY capture.
- **FR-022**: Vision MUST NOT depend on undocumented Claude Code internals, Claude Code
  local logs, hosted storage, accounts, GUI/IDE capture, deterministic replay, hidden model
  context, semantic prompt reconstruction, productivity scoring, compliance reporting,
  model comparison, team dashboards, or OpenCode integration in the MVP.

### Key Entities

- **Repository**: A local Git working tree where Vision is initialized and evidence is
  stored.
- **Task**: An explicit developer-defined debugging investigation containing sessions,
  commands, workspace observations, and optional commit links.
- **Session**: One wrapped interactive command execution, especially a Claude Code session,
  with process lifecycle and raw PTY evidence.
- **Raw PTY Record**: The authoritative bidirectional terminal bytes observed during a
  session, stored with a local content reference.
- **Hook Event**: A documented Claude Code event payload retained as a structured enrichment
  and optionally correlated with a session.
- **Workspace Snapshot**: An observation of repository paths and derived file differences at
  a meaningful boundary.
- **Command/Test Result**: An observable process invocation and outcome, including failures
  and passes.
- **Commit Link**: A local association between a Git commit and an active task, preserving
  the commit's original identity and contents.
- **Timeline Event**: An append-only, ordered record that references a task, session, raw
  payload, structured payload, or derived observation.
- **Export**: An explicitly requested JSON or Markdown representation of selected local
  evidence.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: On a clean supported macOS repository, a developer can initialize storage,
  start a task, run a wrapped interactive command, inspect the timeline, and stop the task
  in under 5 minutes without creating an account or connecting to a network.
- **SC-002**: In the baseline end-to-end fixture, 100% of the required evidence classes are
  visible: task, Claude session, raw terminal transcript, structured hook event, file
  change, failed test, human edit observation, passing test, and linked Git commit.
- **SC-003**: For 100% of fixture commands, Vision returns the same child exit status and
  preserves the same observable terminal byte sequence as the direct command run, except
  for explicitly documented terminal-control rendering differences.
- **SC-004**: For 100% of fixture events with equal timestamps, CLI output, JSON export,
  Markdown export, and TUI navigation use the same deterministic order.
- **SC-005**: In fixture-based failure tests, 100% of simulated recorder failures leave the
  observed command, Claude session, filesystem operation, and Git commit able to complete
  with their original result.
- **SC-006**: Unknown hook event fixtures are retained in 100% of cases without stopping
  recording or invalidating the associated PTY evidence.
- **SC-007**: A developer can locate a task, inspect its linked commit, and find a recorded
  event by identifier or text in under 30 seconds using the CLI on the baseline fixture.
- **SC-008**: JSON and Markdown exports from the same fixture contain the same event count,
  identifiers, source references, and ordering, with format-specific presentation only.
- **SC-009**: A read-only TUI session over the baseline fixture performs zero repository,
  Git, task, or evidence mutations across navigation, inspection, and quit operations.
- **SC-010**: Reviewers can distinguish raw evidence, structured hook enrichment, and
  interpretation in every baseline timeline and export without relying on hidden context or
  unsupported authorship percentages.

## Assumptions

- The MVP supports one local developer and one active task per repository; multi-user and
  team workflows are not required.
- macOS is the only required operating system for the MVP, and Claude Code is installed on
  the demonstration machine when real-session testing is performed.
- The repository is a local Git working tree and has a writable location for Vision's local
  metadata and blob storage.
- The current working tree may contain pre-existing changes; Vision records observable
  snapshots and does not assume that every change was made during a Vision session.
- Full raw PTY input/output capture is enabled by default for this prototype, with no
  automatic secret redaction and a prominent local-storage warning.
- Structured hook support is limited to documented Claude Code hooks available at the time
  of implementation; unavailable or delayed hooks do not invalidate raw PTY evidence.
- Filesystem notifications are advisory triggers for debounced snapshots; snapshots remain
  the evidence used for file-change reporting.
- A local post-commit hook is permitted to record association metadata but never changes
  commit contents or blocks Git.
- Event timestamps come from the local machine; stable event identifiers and tie-breaking
  provide deterministic ordering when timestamps are equal.
- The implementation uses Go, SQLite, and local content-addressed blobs in a single native
  binary as mandated by the project constitution; these are delivery constraints, not claims
  about hidden evidence.
- OpenCode compatibility, hosted storage, accounts, GUI capture, deterministic replay,
  semantic prompt reconstruction, productivity scoring, compliance reporting, model
  comparison, and team features are deferred or excluded from the MVP.
