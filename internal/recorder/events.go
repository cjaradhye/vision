// Package recorder appends session events and evidence to local storage.
package recorder

import "time"

// Actor identifies who or what produced an event. Actor is evidence-based
// and never asserts authorship of file contents.
type Actor string

const (
	ActorVision  Actor = "vision"
	ActorClaude  Actor = "claude"
	ActorHuman   Actor = "human"
	ActorSystem  Actor = "system"
	ActorUnknown Actor = "unknown"
)

// Status is the observed outcome of an event.
type Status string

const (
	StatusStarted   Status = "started"
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
	StatusObserved  Status = "observed"
	StatusUnknown   Status = "unknown"
)

// Known event types from contracts/event-contract.md. event_type is a plain
// string in storage: unknown or future types are retained as-is, never
// rejected.
const (
	EventTaskStarted        = "task_started"
	EventTaskStopped        = "task_stopped"
	EventSessionStarted     = "session_started"
	EventSessionEnded       = "session_ended"
	EventPTYInput           = "pty_input"
	EventPTYOutput          = "pty_output"
	EventPromptSubmitted    = "prompt_submitted"
	EventToolPreUse         = "tool_pre_use"
	EventToolPostUse        = "tool_post_use"
	EventToolFailure        = "tool_failure"
	EventHookFileChanged    = "hook_file_changed"
	EventPermissionDecision = "permission_decision"
	EventCommandStarted     = "command_started"
	EventCommandFinished    = "command_finished"
	EventWorkspaceSnapshot  = "workspace_snapshot"
	EventFileChange         = "file_change"
	EventCommitCreated      = "commit_created"
	EventHookUnknown        = "hook_unknown"
)

// Event is the canonical append-only forensic record described in
// contracts/event-contract.md. The storage column payload_json is exposed
// here as Payload; the distinction is physical-column naming only.
type Event struct {
	EventID      string
	RepositoryID string
	TaskID       *string
	SessionID    *string
	Timestamp    time.Time
	Sequence     int64
	Actor        Actor
	EventType    string
	Status       Status
	Payload      any
	BlobDigest   *string
}
