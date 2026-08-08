package render

import (
	"encoding/json"
	"io"
	"time"

	"vision/internal/query"
	"vision/internal/recorder"
)

// JSONSchemaVersion is the schema_version field of every JSON export root
// object. Bump it if the root shape or a field's meaning changes in a way
// that could break a consumer relying on the current shape.
const JSONSchemaVersion = 1

// jsonEvent mirrors the canonical event fields from
// contracts/event-contract.md exactly: event_id, repository_id, task_id,
// session_id, timestamp, sequence, actor, event_type, status, payload, and
// blob_digest. Payload is the normalized structured value already
// unmarshaled by the query layer; the raw source (PTY bytes, original hook
// JSON) is referenced by BlobDigest, never inlined here.
type jsonEvent struct {
	EventID      string  `json:"event_id"`
	RepositoryID string  `json:"repository_id"`
	TaskID       *string `json:"task_id"`
	SessionID    *string `json:"session_id"`
	Timestamp    string  `json:"timestamp"`
	Sequence     int64   `json:"sequence"`
	Actor        string  `json:"actor"`
	EventType    string  `json:"event_type"`
	Status       string  `json:"status"`
	Payload      any     `json:"payload"`
	BlobDigest   *string `json:"blob_digest"`
}

type jsonTask struct {
	TaskID       string  `json:"task_id"`
	RepositoryID string  `json:"repository_id"`
	Title        string  `json:"title"`
	State        string  `json:"state"`
	StartedAt    string  `json:"started_at"`
	StoppedAt    *string `json:"stopped_at"`
}

type jsonSession struct {
	SessionID     string                 `json:"session_id"`
	TaskID        *string                `json:"task_id"`
	Command       string                 `json:"command"`
	StartedAt     string                 `json:"started_at"`
	EndedAt       *string                `json:"ended_at"`
	ExitCode      *int                   `json:"exit_code"`
	TerminalSize  *recorder.TerminalSize `json:"terminal_size"`
	PTYBlobDigest *string                `json:"pty_blob_digest"`
}

type jsonWorkspaceChange struct {
	SnapshotID   string  `json:"snapshot_id"`
	TaskID       *string `json:"task_id"`
	SessionID    *string `json:"session_id"`
	CapturedAt   string  `json:"captured_at"`
	Path         string  `json:"path"`
	ChangeType   string  `json:"change_type"`
	Attribution  string  `json:"attribution"`
	BeforeDigest *string `json:"before_digest"`
	AfterDigest  *string `json:"after_digest"`
}

type jsonCommit struct {
	LinkID       string  `json:"link_id"`
	RepositoryID string  `json:"repository_id"`
	TaskID       *string `json:"task_id"`
	CommitSHA    string  `json:"commit_sha"`
	Branch       string  `json:"branch"`
	CommittedAt  string  `json:"committed_at"`
	LinkedAt     string  `json:"linked_at"`
}

type jsonLimitation struct {
	Kind    string  `json:"kind"`
	Detail  string  `json:"detail"`
	EventID *string `json:"event_id,omitempty"`
	Digest  *string `json:"digest,omitempty"`
}

// jsonRoot is the exact JSON export root object shape required by
// contracts/query-export-contract.md.
type jsonRoot struct {
	SchemaVersion    int                   `json:"schema_version"`
	Repository       string                `json:"repository"`
	Task             *jsonTask             `json:"task"`
	Events           []jsonEvent           `json:"events"`
	Sessions         []jsonSession         `json:"sessions"`
	WorkspaceChanges []jsonWorkspaceChange `json:"workspace_changes"`
	Commits          []jsonCommit          `json:"commits"`
	Limitations      []jsonLimitation      `json:"limitations"`
}

// ExportJSON writes set as indented JSON matching jsonRoot's shape to w. It
// performs no mutation of any kind: it only serializes the already-loaded
// EvidenceSet.
func ExportJSON(w io.Writer, set *query.EvidenceSet) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(buildJSONRoot(set))
}

func buildJSONRoot(set *query.EvidenceSet) jsonRoot {
	root := jsonRoot{
		SchemaVersion:    JSONSchemaVersion,
		Repository:       set.RepositoryID,
		Events:           make([]jsonEvent, 0, len(set.Events)),
		Sessions:         make([]jsonSession, 0, len(set.Sessions)),
		WorkspaceChanges: make([]jsonWorkspaceChange, 0, len(set.WorkspaceChanges)),
		Commits:          make([]jsonCommit, 0, len(set.Commits)),
		Limitations:      make([]jsonLimitation, 0, len(set.Limitations)),
	}

	if set.Task != nil {
		t := set.Task
		jt := &jsonTask{
			TaskID:       t.TaskID,
			RepositoryID: t.RepositoryID,
			Title:        t.Title,
			State:        string(t.State),
			StartedAt:    formatTime(t.StartedAt),
		}
		if t.StoppedAt != nil {
			s := formatTime(*t.StoppedAt)
			jt.StoppedAt = &s
		}
		root.Task = jt
	}

	for _, entry := range set.Events {
		e := entry.Event
		root.Events = append(root.Events, jsonEvent{
			EventID:      e.EventID,
			RepositoryID: e.RepositoryID,
			TaskID:       e.TaskID,
			SessionID:    e.SessionID,
			Timestamp:    formatTime(e.Timestamp),
			Sequence:     e.Sequence,
			Actor:        string(e.Actor),
			EventType:    e.EventType,
			Status:       string(e.Status),
			Payload:      e.Payload,
			BlobDigest:   e.BlobDigest,
		})
	}

	for _, s := range set.Sessions {
		js := jsonSession{
			SessionID:     s.SessionID,
			TaskID:        s.TaskID,
			Command:       s.Command,
			StartedAt:     formatTime(s.StartedAt),
			ExitCode:      s.ExitCode,
			TerminalSize:  s.TerminalSize,
			PTYBlobDigest: s.PTYBlobDigest,
		}
		if s.EndedAt != nil {
			ended := formatTime(*s.EndedAt)
			js.EndedAt = &ended
		}
		root.Sessions = append(root.Sessions, js)
	}

	for _, c := range set.WorkspaceChanges {
		root.WorkspaceChanges = append(root.WorkspaceChanges, jsonWorkspaceChange{
			SnapshotID:   c.SnapshotID,
			TaskID:       c.TaskID,
			SessionID:    c.SessionID,
			CapturedAt:   formatTime(c.CapturedAt),
			Path:         c.Path,
			ChangeType:   c.ChangeType,
			Attribution:  c.Attribution,
			BeforeDigest: c.BeforeDigest,
			AfterDigest:  c.AfterDigest,
		})
	}

	for _, c := range set.Commits {
		root.Commits = append(root.Commits, jsonCommit{
			LinkID:       c.LinkID,
			RepositoryID: c.RepositoryID,
			TaskID:       c.TaskID,
			CommitSHA:    c.CommitSHA,
			Branch:       c.Branch,
			CommittedAt:  formatTime(c.CommittedAt),
			LinkedAt:     formatTime(c.LinkedAt),
		})
	}

	for _, l := range set.Limitations {
		root.Limitations = append(root.Limitations, jsonLimitation{
			Kind:    string(l.Kind),
			Detail:  l.Detail,
			EventID: l.EventID,
			Digest:  l.Digest,
		})
	}

	return root
}

func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}
