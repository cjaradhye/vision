package claudehooks

import (
	"encoding/json"
	"fmt"

	"vision/internal/recorder"
)

// HookEventNameField is the top-level JSON field Vision reads to determine
// which documented Claude Code hook produced a payload.
//
// Documented assumption: Claude Code's own hook payloads use a top-level
// "hook_event_name" string field (observed values include "UserPromptSubmit",
// "PreToolUse", "PostToolUse", "Notification", "SessionStart", "SessionEnd",
// and others such as "PreCompact" and "Stop" that Vision does not yet map to
// a documented category). If this assumption about the exact field name
// turns out to be wrong for a given Claude Code version, the payload simply
// falls back to CategoryUnknown/hook_unknown rather than failing: the field
// is read defensively with a plain type assertion, never a strict struct.
const HookEventNameField = "hook_event_name"

// fileEditingTools are Claude Code's documented tools whose PostToolUse
// payload represents an observed file change. Documented assumption: since
// Claude Code has no distinct "file changed" hook event, Vision derives
// CategoryFileChange from a PostToolUse payload naming one of these tools.
var fileEditingTools = map[string]bool{
	"Edit":         true,
	"MultiEdit":    true,
	"Write":        true,
	"NotebookEdit": true,
}

// Normalized is the result of parsing and categorizing one raw hook
// payload. Payload always retains every field from the original JSON
// object (including hook_event_name and any fields Vision does not
// recognize), per the hook contract's "unknown fields are retained"
// requirement.
type Normalized struct {
	Category     Category
	EventType    string
	Actor        recorder.Actor
	Status       recorder.Status
	OriginalType string
	Payload      map[string]any
}

// Normalize parses raw as a generic JSON object and categorizes it into a
// Normalized event. It returns an error only when raw is not valid JSON or
// is not a JSON object (Claude Code hook payloads are always documented as
// JSON objects); callers must treat that error as fail-open input, not a
// reason to block Claude Code.
func Normalize(raw []byte) (*Normalized, error) {
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("claudehooks: parse hook payload: %w", err)
	}

	hookEventName, _ := payload[HookEventNameField].(string)
	category := categorize(hookEventName, payload)

	return &Normalized{
		Category:     category,
		EventType:    category.EventType(),
		Actor:        recorder.ActorClaude,
		Status:       category.Status(),
		OriginalType: hookEventName,
		Payload:      payload,
	}, nil
}

// categorize maps a raw hook_event_name (plus, for PostToolUse, a shallow
// look at the rest of the payload) to a Category. Anything it does not
// recognize becomes CategoryUnknown; the original hookEventName string
// stays in the returned Normalized.Payload untouched, satisfying the
// contract's "unknown event types retain the original type string" rule.
func categorize(hookEventName string, payload map[string]any) Category {
	switch hookEventName {
	case "UserPromptSubmit":
		return CategoryPromptSubmission
	case "PreToolUse":
		return CategoryToolPreUse
	case "PostToolUse":
		if postToolUseFailed(payload) {
			return CategoryToolFailure
		}
		if postToolUseEditedFile(payload) {
			return CategoryFileChange
		}
		return CategoryToolPostUse
	case "Notification":
		return CategoryPermissionDecision
	case "SessionStart":
		return CategorySessionStart
	case "SessionEnd":
		return CategorySessionEnd
	default:
		return CategoryUnknown
	}
}

// postToolUseFailed reports whether a PostToolUse payload's tool_response
// (or, defensively, a top-level "error" field) indicates the tool call
// failed. Documented assumption: Claude Code does not send a distinct
// "tool failed" hook, so Vision infers it from an observed error signal
// rather than from a dedicated field.
func postToolUseFailed(payload map[string]any) bool {
	if truthyString(payload["error"]) {
		return true
	}
	response, ok := payload["tool_response"].(map[string]any)
	if !ok {
		return false
	}
	if truthyString(response["error"]) {
		return true
	}
	if exitCode, ok := response["exit_code"].(float64); ok && exitCode != 0 {
		return true
	}
	if success, ok := response["success"].(bool); ok && !success {
		return true
	}
	return false
}

// postToolUseEditedFile reports whether a PostToolUse payload names one of
// Claude Code's documented file-editing tools.
func postToolUseEditedFile(payload map[string]any) bool {
	toolName, _ := payload["tool_name"].(string)
	return fileEditingTools[toolName]
}

// truthyString reports whether v is a non-empty string or `true`, the two
// shapes an "error" style field might take in a documented hook payload.
func truthyString(v any) bool {
	switch t := v.(type) {
	case string:
		return t != ""
	case bool:
		return t
	default:
		return false
	}
}
