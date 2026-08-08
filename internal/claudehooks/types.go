// Package claudehooks ingests documented Claude Code hook payloads (see
// specs/001-local-flight-recorder/contracts/hook-contract.md) and normalizes
// them into Vision's append-only event stream. Everything in this package
// must fail open: a malformed payload, missing correlation context, or a
// storage failure is a local diagnostic, never a reason to block Claude
// Code or change the hook command's exit code.
package claudehooks

import "vision/internal/recorder"

// Category is one of the documented Claude Code hook boundaries Vision
// consumes, plus a catch-all Unknown for anything else. Categories are
// Vision's own vocabulary; they are distinct from Claude Code's raw
// "hook_event_name" field, which normalize.go maps into a Category.
type Category string

const (
	// CategoryPromptSubmission covers the user submitting a prompt to
	// Claude Code (Claude Code's documented "UserPromptSubmit" hook).
	CategoryPromptSubmission Category = "prompt_submission"
	// CategoryToolPreUse covers Claude Code about to invoke a tool
	// ("PreToolUse").
	CategoryToolPreUse Category = "tool_pre_use"
	// CategoryToolPostUse covers a tool invocation that completed without
	// an observed error ("PostToolUse").
	CategoryToolPostUse Category = "tool_post_use"
	// CategoryToolFailure covers a tool invocation that completed with an
	// observed error. Claude Code does not document a distinct hook event
	// for this; normalize.go derives it from a "PostToolUse" payload whose
	// tool response reports an error (see normalize.go's documented
	// assumption).
	CategoryToolFailure Category = "tool_failure"
	// CategoryFileChange covers a tool invocation that is observed to have
	// changed a file on disk. Claude Code does not document a distinct
	// hook event for this either; normalize.go derives it from a
	// "PostToolUse" payload whose tool is a known file-editing tool (Edit,
	// MultiEdit, Write, NotebookEdit).
	CategoryFileChange Category = "file_change"
	// CategoryPermissionDecision covers Claude Code surfacing a permission
	// or attention-worthy event to the user. normalize.go maps Claude
	// Code's documented "Notification" hook to this category, since
	// Notification is the closest documented boundary for
	// permission/attention events (see normalize.go's documented
	// assumption).
	CategoryPermissionDecision Category = "permission_decision"
	// CategorySessionStart covers Claude Code's documented "SessionStart"
	// hook.
	CategorySessionStart Category = "session_start"
	// CategorySessionEnd covers Claude Code's documented "SessionEnd" hook.
	CategorySessionEnd Category = "session_end"
	// CategoryUnknown is the catch-all for any hook_event_name Vision does
	// not recognize, or any payload it cannot parse as documented.
	CategoryUnknown Category = "unknown"
)

// EventType returns the normalized event_type (see contracts/event-contract.md)
// that this category is recorded as. Unrecognized categories fall back to
// recorder.EventHookUnknown.
func (c Category) EventType() string {
	if eventType, ok := categoryEventTypes[c]; ok {
		return eventType
	}
	return recorder.EventHookUnknown
}

// Status returns the normalized status (see contracts/event-contract.md)
// this category is recorded with by default.
func (c Category) Status() recorder.Status {
	if status, ok := categoryStatuses[c]; ok {
		return status
	}
	return recorder.StatusUnknown
}

var categoryEventTypes = map[Category]string{
	CategoryPromptSubmission:   recorder.EventPromptSubmitted,
	CategoryToolPreUse:         recorder.EventToolPreUse,
	CategoryToolPostUse:        recorder.EventToolPostUse,
	CategoryToolFailure:        recorder.EventToolFailure,
	CategoryFileChange:         recorder.EventHookFileChanged,
	CategoryPermissionDecision: recorder.EventPermissionDecision,
	CategorySessionStart:       recorder.EventSessionStarted,
	CategorySessionEnd:         recorder.EventSessionEnded,
	CategoryUnknown:            recorder.EventHookUnknown,
}

var categoryStatuses = map[Category]recorder.Status{
	CategoryPromptSubmission:   recorder.StatusObserved,
	CategoryToolPreUse:         recorder.StatusStarted,
	CategoryToolPostUse:        recorder.StatusCompleted,
	CategoryToolFailure:        recorder.StatusFailed,
	CategoryFileChange:         recorder.StatusObserved,
	CategoryPermissionDecision: recorder.StatusObserved,
	CategorySessionStart:       recorder.StatusStarted,
	CategorySessionEnd:         recorder.StatusCompleted,
	CategoryUnknown:            recorder.StatusUnknown,
}

// AllCategories lists every documented category (excluding CategoryUnknown)
// in a stable order, for tests and the installer.
func AllCategories() []Category {
	return []Category{
		CategoryPromptSubmission,
		CategoryToolPreUse,
		CategoryToolPostUse,
		CategoryToolFailure,
		CategoryFileChange,
		CategoryPermissionDecision,
		CategorySessionStart,
		CategorySessionEnd,
	}
}
