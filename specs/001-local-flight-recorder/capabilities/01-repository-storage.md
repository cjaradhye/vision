# Capability 1: Repository and Local Storage Foundation

## Behavior

`vision init` establishes one repository-local Vision store, reports its state, and is safe to
repeat without deleting or duplicating evidence. Core operation works offline.

## Technical Design

The Go binary creates repository-local `.vision/` storage, SQLite metadata, and
content-addressed local blobs for large raw payloads. Events are append-only with stable
identifiers, repository/task/session IDs, UTC timestamps, a repository-local monotonic
sequence, actor, event type, status, JSON payload, optional blob digest, and repeat-safe schema
initialization.

## Acceptance Scenarios

- **Given** a Git repository without Vision storage, **when** the developer runs `vision init`,
  **then** SQLite metadata and local blob storage are created without network access.
- **Given** existing metadata and blobs, **when** `vision init` runs again, **then** existing
  records remain readable and no duplicate initialization evidence is created.
- **Given** a non-Git directory, **when** `vision init` runs, **then** it fails clearly without
  creating a misleading repository record.
