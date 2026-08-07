# Research: Local Flight Recorder

## Decision: Use pure-Go local SQLite and content-addressed blobs

**Rationale**: A pure-Go SQLite driver keeps the native binary easy to build on macOS without
requiring a system SQLite development toolchain. SQLite provides transactional metadata and
indexes, while SHA-256-addressed files keep large PTY transcripts, hook payloads, and diffs
out of hot metadata rows. Atomic blob writes and immutable digests support capture fidelity.

**Alternatives considered**: A system SQLite/CGO driver was rejected for additional build
toolchain requirements. A hosted database was rejected by the local-first constitution.
Storing all raw payloads in SQLite was rejected because large transcripts would inflate the
metadata store and complicate streaming.

## Decision: Use a macOS PTY wrapper with an isolated recorder path

**Rationale**: A PTY is required to preserve interactive Claude Code and terminal behavior,
including input/output, signals, terminal size, duration, and exit code. The child process's
stdio and exit result remain controlled by the runner; recorder persistence is best-effort
and cannot become the command's error path.

**Alternatives considered**: Pipe-based execution was rejected because it does not reproduce
interactive terminal semantics. A shell-specific wrapper was rejected because the MVP must
run arbitrary commands.

## Decision: Correlate hooks through Vision-owned process context

**Rationale**: `vision run` creates the task/session identifiers and passes them through the
child process environment to documented hook commands. The hook ingestion command reads the
documented JSON payload from stdin and uses the inherited Vision context when present. This
avoids dependence on undocumented Claude Code files or local logs. If context is absent or
ambiguous, the event remains retained but uncorrelated.

**Alternatives considered**: Parsing Claude Code local logs or private state was rejected by
the MVP constraints. Matching only by timestamps was rejected because it can misattribute
concurrent or delayed events. A hosted correlation service was rejected as incompatible with
offline operation.

## Decision: Preserve original hook JSON and retain unknown events

**Rationale**: Hook schemas can evolve. Storing the original JSON as a blob and recording a
normalized known-event projection preserves evidence even when normalization cannot interpret
the event. Hook handlers fail open so enrichment failures never block Claude Code.

**Alternatives considered**: Rejecting unknown schemas was rejected because it loses evidence
and violates safe failure. Reconstructing a replacement payload was rejected by capture
fidelity.

## Decision: Use notification-triggered debounced snapshots

**Rationale**: Notifications provide responsive rescan triggers, while snapshots and digest
comparison provide a deterministic evidence record and handle missed notifications. A debounce
window avoids duplicate observations during one editor or tool write burst.

**Alternatives considered**: Polling alone was rejected for unnecessary overhead and poorer
responsiveness. Notifications without snapshots were rejected because individual notifications
do not prove final file state. Full content history was deferred; the MVP records digests and
diff evidence needed for the timeline.

## Decision: Link commits using a local post-commit hook

**Rationale**: Git invokes the hook only after the commit succeeds, allowing Vision to record
SHA, branch, timestamp, and active task without modifying the commit. Fail-open behavior keeps
Git independent from recorder availability.

**Alternatives considered**: Rewriting commit messages or trailers was rejected because commit
contents must remain unchanged. Polling Git history was rejected because it weakens the
association boundary and adds delay.

## Decision: One read-only query layer for all views

**Rationale**: Shared query semantics prevent CLI, export, and TUI ordering differences. The
query layer applies the same stable timestamp/sequence/event-ID ordering and distinguishes raw
records, structured enrichments, and interpretations.

**Alternatives considered**: Separate view-specific SQL was rejected because it invites
inconsistent forensic results. A live event stream was deferred; the MVP reads persisted
records deterministically.

## Decision: Fixture-first testing strategy

**Rationale**: PTY behavior, hook schemas, filesystem changes, and Git association are all
external boundaries. Fake interactive CLIs, recorded hook JSON, golden exports, and temporary
Git repositories make acceptance scenarios deterministic and runnable without Claude Code or
network access.

**Alternatives considered**: Tests against a live Claude Code installation were rejected as
the sole strategy because they are not deterministic. Manual-only testing was rejected by the
constitution's fixture-based testing requirement.
