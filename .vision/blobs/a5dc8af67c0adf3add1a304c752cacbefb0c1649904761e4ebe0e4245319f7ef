# Specification Analysis Report

**Feature**: Local Flight Recorder

**Analyzed**: 2026-08-07

**Artifacts**: `constitution.md`, `spec.md`, eight files under `capabilities/`, `plan.md`,
`research.md`, `data-model.md`, all files under `contracts/`, `quickstart.md`,
`checklists/requirements.md`, and `tasks.md`.

## Findings

All findings identified during the audit were resolved at their source before this report was
finalized. No blocking findings remain.

| ID | Category | Severity | Location(s) | Summary | Resolution |
|---|---|---|---|---|---|
| A1 | Artifact coverage | CRITICAL → resolved | `spec.md` §Capability Specifications; `plan.md` §Project Structure; `tasks.md` `[CAP1]`–`[CAP8]` | The requested eight standalone capability specs under `capabilities/` were absent; capability content existed only inline in `spec.md`. | Added and linked `capabilities/01-repository-storage.md` through `08-read-only-tui.md`. |
| A2 | Requirement coverage | HIGH → resolved | `spec.md` FR-009; `data-model.md` Event; `contracts/event-contract.md`; `capabilities/01-repository-storage.md` | The standalone foundation capability did not enumerate the full append-only event field set, although the data model and contract did. | Added repository/task/session IDs, UTC timestamp, monotonic sequence, actor, event type, status, JSON payload, and optional blob digest to CAP1. |
| A3 | Failure isolation | MEDIUM → resolved | `spec.md` FR-015; `plan.md` Constitution Check; `capabilities/05-workspace-evidence.md`; `tasks.md` T054/T081 | Workspace snapshot failure behavior was described as a limitation but did not explicitly state that it cannot block or materially change observed operations in the standalone capability spec. | Added explicit fail-open language covering commands, Claude sessions, filesystem operations, and Git operations. |
| A4 | Prototype disclosure | LOW → resolved | `spec.md` FR-020; `capabilities/03-pty-runner.md`; `tasks.md` T035 | The raw-capture warning was present in the main spec but absent from the standalone PTY capability. | Added the local unredacted terminal-input/output warning to CAP3. |
| A5 | Terminology consistency | LOW → resolved | `data-model.md` Event `payload_json`; `contracts/event-contract.md` `payload`; `tasks.md` T014 | Physical SQLite naming and external event-contract naming could be mistaken for different fields. | Documented that `payload_json` maps to canonical contract field `payload`. |
| A6 | Deferred-feature terminology | LOW → resolved | `plan.md` Phase C; `spec.md` FR-022; `research.md` fixture decisions | “Replayed hook fixtures” could be confused with deferred deterministic replay. | Changed the plan wording to “recorded hook fixtures”; fixture replay remains test-only and no product replay exists. |

## Coverage Summary

All 22 functional requirements and 10 buildable success criteria have at least one ordered
task or validation task. Tasks may cover multiple requirements.

| Requirement Key | Has Task? | Task IDs | Notes |
|---|---:|---|---|
| FR-001 | Yes | T003, T017, T020, T032, T067, T074 | CLI command surface |
| FR-002 | Yes | T010, T018, T079, T082 | Local/offline operation |
| FR-003 | Yes | T019-T025 | Active task lifecycle |
| FR-004 | Yes | T027-T034 | Generic PTY behavior |
| FR-005 | Yes | T029-T034 | Authoritative raw PTY record |
| FR-006 | Yes | T037-T047 | Documented hook categories |
| FR-007 | Yes | T038, T041, T045 | Unknown event/field retention |
| FR-008 | Yes | T042, T045 | Observable session correlation |
| FR-009 | Yes | T013-T016 | Append-only event contract |
| FR-010 | Yes | T009-T012 | SQLite and local blobs |
| FR-011 | Yes | T048-T054 | Snapshots and diffs |
| FR-012 | Yes | T052-T054, T059 | Evidence-based attribution |
| FR-013 | Yes | T032-T033, T067 | Command and test results |
| FR-014 | Yes | T055-T058 | Post-commit linking |
| FR-015 | Yes | T015, T034, T043, T057, T081 | Fail-open integrations |
| FR-016 | Yes | T061-T068, T076 | Deterministic ordering |
| FR-017 | Yes | T061-T064, T067 | Query and inspection |
| FR-018 | Yes | T065-T068 | JSON/Markdown export |
| FR-019 | Yes | T070-T077 | Read-only TUI |
| FR-020 | Yes | T035 | Prototype warning |
| FR-021 | Yes | T001-T006, T079 | Go/macOS/native binary |
| FR-022 | Yes | T082, T086 | MVP exclusions |
| SC-001 | Yes | T079, T084 | Clean macOS workflow |
| SC-002 | Yes | T079-T080 | Required evidence classes |
| SC-003 | Yes | T026, T033-T034 | PTY equivalence and failure isolation |
| SC-004 | Yes | T068, T076 | Equal-timestamp ordering |
| SC-005 | Yes | T034, T043, T057, T081 | Recorder failure isolation |
| SC-006 | Yes | T038, T041, T045 | Unknown hook retention |
| SC-007 | Yes | T062-T067 | Locate and search evidence |
| SC-008 | Yes | T065-T068 | Export parity |
| SC-009 | Yes | T070-T076 | TUI no mutation |
| SC-010 | Yes | T064-T066, T080, T082 | Evidence/enrichment distinction |

## Requested Consistency Checks

### 1. Specification to Capability Coverage

The eight standalone capability files now cover the functional surface of `spec.md`:

- CAP1: FR-002, FR-009, FR-010.
- CAP2: FR-003 and explicit start/stop boundaries.
- CAP3: FR-004, FR-005, FR-013, and FR-020.
- CAP4: FR-006, FR-007, and FR-008.
- CAP5: FR-011, FR-012, and workspace failure isolation.
- CAP6: FR-014 and commit failure isolation.
- CAP7: FR-001 query/export portions, FR-016, FR-017, and FR-018.
- CAP8: FR-001 TUI portion and FR-019.

Cross-cutting constraints FR-021 and FR-022 are represented in `plan.md`, the constitution
check, task scope, and end-to-end conformance tasks rather than duplicated in every capability.

### 2. Capability to Plan Coverage

`plan.md` contains all eight capability seams in the source tree and five dependency-ordered
implementation phases. Every capability has a phase gate and corresponding task labels:
`CAP1` through `CAP8` in `tasks.md`.

### 3. Data Model and Deterministic Ordering

The Event entity supports repository, task, and session relationships; UTC timestamp;
repository-local monotonic sequence; stable event ID; actor; event type; status; JSON payload;
and optional blob digest. The contract and query layer use the same order:
`timestamp ASC, sequence ASC, event_id ASC`. The model also defines the active-task uniqueness
constraint and relationship indexes required by the query layer.

### 4. Contract/Data Model Alignment

The event contract and data model agree on all required fields. The only physical/logical name
difference, `payload_json` versus `payload`, is explicitly mapped in `data-model.md`. Hook
contracts preserve original JSON and permit null task/session relationships when correlation
is not observable.

### 5. Task Ordering and Completeness

All 86 tasks are sequential from `T001` through `T086`. Every task has a dependency annotation
and at least one exact source, test, fixture, or artifact path. Phase dependencies prevent
query/TUI work from preceding storage and capture foundations. No task was found before an
unmet prerequisite.

### 6. PTY Authority and Hook Enrichment

`spec.md`, CAP3, CAP4, `hook-contract.md`, `event-contract.md`, and tasks T029-T045 consistently
make raw PTY bytes authoritative and Claude hook data structured enrichment. Hook disagreement
does not rewrite PTY evidence; missing or malformed hooks remain fail-open.

### 7. Failure Paths

Recorder, PTY persistence, hook ingestion, workspace snapshots, and post-commit association
are explicitly isolated. Tasks T034, T043, T057, and T081 provide regression coverage that
these failures cannot block or materially change Claude Code, wrapped commands, filesystem
operations, or Git commits.

### 8. Deferred Features

Hosted storage, accounts, team dashboards, IDE/GUI capture, deterministic replay, hidden
context inspection, semantic prompt reconstruction, analytics, compliance, model comparison,
OpenCode, automatic redaction, and AI/human percentage scoring appear only as exclusions or
deferred roadmap items. No implementation task targets them.

### 9. Constitution Alignment

No conflicts remain with `.specify/memory/constitution.md`:

- Local-first operation is enforced by repository-local SQLite/blobs and offline tests.
- Evidence is separated from inference and attribution remains evidence-based.
- Raw PTY and original hook JSON are preserved.
- All integrations fail open.
- Deterministic acceptance scenarios and fixture-based tests are present.
- Go/macOS/native binary, SQLite/blob, documented-hook, PTY, and MVP constraints are retained.

## Unmapped Tasks

None. Setup, phase checkpoints, end-to-end validation, constitution conformance, analysis, and
convergence tasks are mapped to the corresponding phase gates and success criteria.

## Metrics

- **Total requirements**: 32 (22 functional requirements, 10 buildable success criteria)
- **Total tasks**: 86
- **Requirement coverage**: 100% (32/32 requirements have one or more task/validation links)
- **Ambiguity count**: 0 unresolved
- **Duplication count**: 0 blocking duplicates
- **Critical issues remaining**: 0
- **High issues remaining**: 0

## Next Actions

No blocking findings remain. Proceed to `$speckit-implement` after reviewing the six resolved
findings above. Run `$speckit-converge` after implementation as already specified by T086.

No extension hooks were configured.
