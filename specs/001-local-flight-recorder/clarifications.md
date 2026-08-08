# Clarifications: Local Flight Recorder

**Feature**: [spec.md](spec.md)

**Purpose**: Record the resolved decisions that remove all ambiguity from the Local Flight
Recorder specification before implementation. These decisions are already integrated inline
in `spec.md`'s "Clarifications" section (Session 2026-08-07); this file exists as the
standalone decision log expected by the project handoff.

## Session 2026-08-07

| # | Decision | Integrated in |
|---|----------|----------------|
| 1 | One project feature contains eight capability specifications; the capability boundaries are the planning and implementation seams for this MVP. | spec.md §Clarifications, §Capability Specifications |
| 2 | The eight capabilities are: repository and local storage foundation; task lifecycle; generic PTY command runner; Claude Code hook ingestion; filesystem snapshots and change evidence; Git commit linking; timeline, inspection, search, and export; and read-only terminal explorer. | spec.md §Capability Specifications (CAP1–CAP8), `capabilities/01..08-*.md` |
| 3 | Each capability specification includes behavior, technical design, and acceptance scenarios; future work is recorded only in the deferred roadmap. | spec.md §Capability Specifications, §Deferred Roadmap |
| 4 | Claude Code hooks provide structured enrichment, while PTY capture is the authoritative raw observable record. | spec.md §Capability 3, §Capability 4, FR-005, FR-006 |
| 5 | File attribution uses only the evidence-based labels `session-associated` and `unattributed`. | spec.md §Capability 5, FR-012 |
| 6 | Raw transcript capture is enabled for this hackathon prototype and has no automatic redaction requirement. | spec.md §Assumptions, FR-020 |
| 7 | Hook handlers fail open, and unknown hook events are retained. | spec.md §Capability 4, FR-007, FR-015 |
| 8 | Commit linking uses a local post-commit hook and never rewrites commits. | spec.md §Capability 6, FR-014 |
| 9 | Explicit `vision start` and `vision stop` boundaries are required for task lifecycle evidence. | spec.md §Capability 2, FR-003 |

## Scope guardrail

Only the MVP described in `spec.md` is in scope. OpenCode integration, hosted/team evidence
sharing, GUI/IDE capture, deterministic replay, semantic prompt reconstruction, automatic
redaction, authorship/contribution analysis, productivity/compliance reporting, and model
comparison remain deferred per `spec.md` §Deferred Roadmap and are not reintroduced by this
clarification pass.

## Status

No `[NEEDS CLARIFICATION]` markers remain anywhere in `specs/001-local-flight-recorder/`. No
new questions were raised in this session — the ambiguity scan found all taxonomy categories
already Clear (functional scope, data model, interaction flow, non-functional attributes,
integration/dependencies, edge cases, constraints/tradeoffs, terminology, completion signals)
against the existing spec, plan, capability specs, and contracts.
