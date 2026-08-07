# Implementation Plan: Local Flight Recorder

**Branch**: `001-local-flight-recorder` | **Date**: 2026-08-07 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/001-local-flight-recorder/spec.md`

## Summary

Build a single native Go/macOS binary that records the observable path from an explicit
debugging task through Claude Code interaction, command execution, workspace changes, test
results, and Git commits. The design keeps raw PTY bytes authoritative, treats documented
Claude Code hook events as structured enrichments, stores metadata in SQLite and large
payloads in local content-addressed blobs, and exposes one read-only query layer to CLI,
exports, and TUI.

Implementation is organized around repository-local storage, append-only event recording,
fail-open capture adapters, deterministic queries, and fixture-driven integration tests. No
hosted service, network runtime dependency, undocumented Claude Code state, OpenCode support,
or replay subsystem is introduced.

## Technical Context

**Language/Version**: Go, with the supported version pinned in `go.mod`; one native macOS
binary and no version-specific language feature required.

**Primary Dependencies**: Go standard library; `modernc.org/sqlite` for a pure-Go SQLite
driver; `github.com/creack/pty` for PTY allocation and terminal forwarding; `golang.org/x/term`
for terminal mode and size handling. The TUI uses a minimal internal renderer over terminal
input rather than a hosted or network-backed UI framework.

**Storage**: SQLite for structured metadata and append-only events; repository-local
content-addressed blobs under `.vision/` for raw PTY transcripts, original hook JSON, and
workspace diffs. Blob names are SHA-256 digests and writes are atomic.

**Testing**: Go unit tests; fake interactive CLI fixtures; recorded Claude Code hook JSON
fixtures; temporary Git repository integration tests; golden JSON/Markdown export fixtures;
TUI read-only fixture tests.

**Target Platform**: macOS-first, with PTY and terminal behavior acceptance defined for
supported macOS versions used by the MVP.

**Project Type**: Local CLI with a read-only terminal UI.

**Performance Goals**: PTY forwarding MUST preserve fixture byte streams with zero dropped
bytes; recorder writes MUST be asynchronous or isolated enough that capture failures do not
block the child; timeline, inspect, history, search, and export MUST return a 100,000-event
fixture in under 2 seconds on the development machine; filesystem debounce MUST coalesce one
edit burst into one settled snapshot.

**Constraints**: Runtime is offline and local-only; exactly one active task per repository;
explicit `vision start`/`vision stop` boundaries; raw PTY evidence is authoritative; hook
handlers fail open and retain unknown events; commits are never rewritten; no automatic raw
transcript redaction is required for the hackathon prototype; no undocumented Claude Code
files or local logs; no hosted services, accounts, OpenCode, or replay.

**Scale/Scope**: One developer and one local Git repository per running instance; hackathon
MVP evidence volumes are expected to fit on local disk, with behavior defined for at least
100,000 append-only events and large transcript blobs.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle / requirement | Status | Evidence in this plan |
|---|---|---|
| Local-First Evidence | PASS | SQLite and content-addressed blobs remain under repository-local `.vision/`; no runtime network dependency. |
| Evidence Over Inference | PASS | PTY bytes are authoritative; hook data is enrichment; attribution is limited to `session-associated` and `unattributed`. |
| Capture Fidelity | PASS | Original PTY bytes and original hook JSON are preserved; structured events reference source blobs. |
| Safe Failure | PASS | PTY, hook, snapshot, and post-commit adapters fail open and cannot alter the observed command or commit. |
| Minimal, Testable Design | PASS | Eight capability seams, deterministic contracts, fixtures, temporary Git repositories, and end-to-end quickstart checks are defined. |
| MVP Constraints | PASS | Go/macOS/native binary, SQLite, local blobs, documented hooks plus PTY, and no undocumented logs are fixed. |
| Development Workflow | PASS | Approved spec and constitution are inputs; this plan produces research, model, contracts, and quickstart before task generation. |

**Gate result**: PASS. No constitution violation or complexity exception is required.

## Project Structure

### Documentation (this feature)

```text
specs/001-local-flight-recorder/
├── spec.md
├── plan.md
├── capabilities/
│   ├── 01-repository-storage.md
│   ├── 02-task-lifecycle.md
│   ├── 03-pty-runner.md
│   ├── 04-claude-hooks.md
│   ├── 05-workspace-evidence.md
│   ├── 06-git-linking.md
│   ├── 07-query-export.md
│   └── 08-read-only-tui.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── cli-contract.md
│   ├── event-contract.md
│   ├── hook-contract.md
│   └── query-export-contract.md
└── tasks.md                 # Created by $speckit-tasks, not this plan
```

### Source Code (repository root)

```text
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
```

**Structure Decision**: Use one Go binary entry point in `cmd/vision/` and capability-focused
internal packages. `internal/storage` owns SQLite and blobs; `internal/recorder` owns event
append and failure isolation; `internal/query` is the only read path consumed by CLI,
rendering, exports, and TUI. Fixtures and temporary-repository tests remain outside the
production packages.

## Implementation Phase Boundaries

These boundaries are dependency order for task generation; each phase has a demonstrable
acceptance gate.

### Phase A - Local Foundation

Deliver repository detection, configuration, `.vision/` initialization, SQLite schema,
content-addressed blobs, append-only event insertion, and deterministic sequence allocation.
Gate: repeated `vision init` is safe, an event and blob can be written/read locally, and no
network is used.

### Phase B - Task and PTY Capture

Deliver explicit task lifecycle, generic PTY execution, terminal forwarding, signals,
resizing, command lifecycle events, and authoritative transcript blobs.
Gate: fake interactive CLI fixture behaves like direct execution and recorder failure cannot
change its exit result or terminal behavior.

### Phase C - Claude and Workspace Enrichment

Deliver documented hook installation/ingestion, original JSON retention, session correlation,
unknown-event handling, filesystem notifications, debounced snapshots, digest/diff blobs,
and evidence-based attribution.
Gate: recorded hook fixtures and workspace edits produce correlated enrichments without
blocking PTY capture, and unknown/malformed hooks fail open.

### Phase D - Git Association and Read Models

Deliver local post-commit linking, deterministic query layer, timeline/inspect/history/search,
and JSON/Markdown export.
Gate: temporary Git integration proves commit contents and exit status are unchanged and all
read formats agree on event ordering and identifiers.

### Phase E - Read-Only Explorer and End-to-End Proof

Deliver the read-only TUI, full CLI wiring, golden fixtures, and the complete
Claude/test/edit/commit demonstration.
Gate: TUI navigation performs no writes and the quickstart workflow exposes every required
evidence class.

## Complexity Tracking

No constitution violations require justification. The only deliberate complexity is the
separation between raw capture, structured enrichment, and read-only querying; it is required
to preserve capture fidelity and safe failure while supporting multiple views.

## Post-Design Constitution Check

**Status**: PASS after Phase 1 design. The data model preserves raw source records, contracts
make failure isolation and deterministic ordering testable, and the design contains no
hosted-service, undocumented-log, OpenCode, or replay dependency.
