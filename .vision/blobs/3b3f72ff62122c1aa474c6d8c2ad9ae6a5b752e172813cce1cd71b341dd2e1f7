# Capability 7: Timeline, Inspection, Search, and Export

## Behavior

CLI views and exports expose tasks, sessions, raw evidence, structured events, file changes,
tests, commits, and limitations in deterministic order. JSON and Markdown represent the same
evidence set.

## Technical Design

A shared read-only query layer orders events by timestamp, monotonic sequence, and stable ID;
resolves relationships; and distinguishes raw records, structured enrichments, and
interpretations. CLI, JSON, and Markdown renderers consume the same query results.

## Acceptance Scenarios

- **Given** a fixture timeline, **when** `vision timeline` runs, **then** all records appear in
  deterministic chronological order with stable tie-breaking.
- **Given** a task or commit identifier, **when** inspection or search runs, **then** matching
  records and source references are returned.
- **Given** a completed task, **when** JSON and Markdown exports run, **then** both contain the
  same identifiers, event count, references, limitations, and order.
- **Given** a missing blob or corrupt enrichment, **when** evidence is inspected, **then** the
  limitation is explicit and unrelated records remain readable.
