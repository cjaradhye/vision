# Capability 4: Claude Code Hook Ingestion

## Behavior

Vision ingests documented Claude Code prompt, tool, permission, file, and session hook events
as structured enrichments while retaining raw PTY evidence as the source record.

## Technical Design

Hook handlers accept documented JSON on stdin, retain the original payload, normalize known
event types, and correlate them to task/session context only when observable. Handlers fail
open: malformed or unavailable enrichment never blocks Claude Code or PTY capture. Unknown
event types and fields are retained.

## Acceptance Scenarios

- **Given** a wrapped Claude session, **when** a documented hook event arrives, **then** its
  original payload and normalized enrichment are stored with observable relationships.
- **Given** an unknown event type, **when** it arrives, **then** it is retained and PTY capture
  continues.
- **Given** malformed input or ingestion failure, **when** Claude Code continues, **then** the
  hook handler fails open without altering Claude Code.
- **Given** hook and PTY records disagree, **when** evidence is inspected, **then** PTY remains
  authoritative and the hook is labeled enrichment.
