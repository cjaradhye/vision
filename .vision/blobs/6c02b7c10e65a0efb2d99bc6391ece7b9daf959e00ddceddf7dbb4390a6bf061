<!--
Sync Impact Report
- Version change: template -> 1.0.0
- Modified principles: none; all five principles established
- Added sections: Project Constraints, Development Workflow
- Removed sections: none
- Follow-up TODOs: none
-->

# Vision Constitution

## Core Principles

### I. Local-First Evidence

Vision MUST operate without a required hosted service, account, or network connection.
Recorded evidence MUST remain in the local project workspace unless the user explicitly
exports it.

### II. Evidence Over Inference

The system MUST distinguish observable evidence from interpretation. It MUST NOT claim
hidden model context, exact authorship, intent, causality, or AI-versus-human percentages
when those facts were not directly recorded.

### III. Capture Fidelity

Raw observable session data MUST be preserved as the source record. Structured events MAY
enrich or index raw records, but MUST NOT silently replace, rewrite, or overstate them.

### IV. Safe Failure

Recording failures MUST NOT block, corrupt, or materially change the developer's command,
AI session, filesystem changes, or Git operation. Observability is secondary to the work
being observed.

### V. Minimal, Testable Design

Every capability MUST have deterministic acceptance scenarios and fixture-based tests where
external tools are involved. The MVP MUST prefer small interfaces and the simplest design
that proves the forensic workflow.

## Project Constraints

- The MVP targets macOS and Claude Code.
- The implementation language is Go and the deliverable is a single native binary.
- Structured metadata uses SQLite; large raw payloads use local blobs.
- The MVP uses Claude Code hooks plus PTY capture; it does not depend on undocumented
  Claude Code internals or local logs.
- Raw transcript capture is intentionally prototype-only and has no automatic secret
  redaction requirement.

## Development Workflow

- Specifications MUST be reviewed before planning.
- Plans MUST be reviewed before tasks are generated.
- Checklists and cross-artifact analysis MUST pass before implementation.
- Implementation MUST follow dependency-ordered tasks.
- Convergence MUST be run after implementation to identify gaps against the specifications.
- Technical decisions MUST be recorded in the relevant Spec Kit artifacts.

## Governance

This constitution supersedes conflicting project practices. Amendments require an updated
version, a sync impact report, and review against all active specifications. Changes that
remove or redefine a principle require a major version increment; new principles or
materially expanded governance require a minor increment; clarifications require a patch
increment. Every implementation review MUST check conformance with these principles.

**Version**: 1.0.0 | **Ratified**: 2026-08-07 | **Last Amended**: 2026-08-07
