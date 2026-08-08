package query

import (
	"time"

	"vision/internal/recorder"
	"vision/internal/repository"
)

// TimelineEntry wraps one recorded Event together with resolved task/session
// context available at query time. The resolved context (TaskTitle,
// SessionCommand) is convenience enrichment for rendering; the Event itself
// remains the source of truth (constitution's Evidence Over Inference and
// Capture Fidelity principles).
type TimelineEntry struct {
	Event          recorder.Event
	TaskTitle      *string
	SessionCommand *string
}

// Filter narrows a query to one task's evidence. A nil TaskID means no
// filter: every event for the repository is returned.
type Filter struct {
	TaskID *string
}

// LimitationKind identifies the category of an explicit capture limitation,
// so renderers can label it consistently instead of inventing prose per
// call site.
type LimitationKind string

const (
	// LimitationMissingBlob marks an event or session whose blob_digest (or
	// pty_blob_digest) reference does not resolve to a persisted blob.
	LimitationMissingBlob LimitationKind = "missing_blob"
	// LimitationCorruptPayload marks an individual event row whose
	// payload_json could not be parsed; the row is skipped from results but
	// unrelated rows remain readable.
	LimitationCorruptPayload LimitationKind = "corrupt_payload"
	// LimitationUnassociatedCommit marks a commit link with no associated
	// task: an absent task is evidence, never a reason to invent one.
	LimitationUnassociatedCommit LimitationKind = "unassociated_commit"
	// LimitationNotFound marks a query target (task, commit) that could not
	// be resolved at all.
	LimitationNotFound LimitationKind = "not_found"
)

// Limitation is an explicit, renderable description of a gap in captured
// evidence. Limitations are surfaced to every caller (CLI, export, TUI)
// rather than silently dropped or papered over with an inferred value.
type Limitation struct {
	Kind    LimitationKind
	Detail  string
	EventID *string
	Digest  *string
}

// Session mirrors the `sessions` table (data-model.md's Session entity).
type Session struct {
	SessionID     string
	TaskID        *string
	Command       string
	StartedAt     time.Time
	EndedAt       *time.Time
	ExitCode      *int
	TerminalSize  *recorder.TerminalSize
	PTYBlobDigest *string
}

// WorkspaceChange is one derived `file_change` observation, joined with its
// owning `workspace_snapshot`'s capture context. It is a derived
// observation, not a raw record: the raw record is the blob referenced by
// BeforeDigest/AfterDigest, when persisted.
type WorkspaceChange struct {
	SnapshotID   string
	TaskID       *string
	SessionID    *string
	CapturedAt   time.Time
	Path         string
	ChangeType   string
	Attribution  string
	BeforeDigest *string
	AfterDigest  *string
}

// Commit mirrors one `commit_links` row.
type Commit struct {
	LinkID       string
	RepositoryID string
	TaskID       *string
	CommitSHA    string
	Branch       string
	CommittedAt  time.Time
	LinkedAt     time.Time
}

// TaskSummary is one task's lifecycle summary for `vision history`.
type TaskSummary struct {
	Task        repository.Task
	CommitCount int
}

// EvidenceSet bundles everything a CLI, export, or TUI view needs for a
// repository or one task within it: the repository identity, an optional
// scoping task, the ordered event timeline, sessions, derived workspace
// changes, linked commits, and any explicit capture limitations.
//
// Every slice is ordered deterministically: Events by
// (timestamp ASC, sequence ASC, event_id ASC); Sessions, WorkspaceChanges,
// and Commits by their own natural chronological key with a stable ID
// tie-break. Callers must never rely on map iteration order or database
// incidental order.
type EvidenceSet struct {
	RepositoryID     string
	Task             *repository.Task
	Events           []TimelineEntry
	Sessions         []Session
	WorkspaceChanges []WorkspaceChange
	Commits          []Commit
	Limitations      []Limitation
}
