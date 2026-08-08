package tui

import (
	"strings"
	"testing"
)

func TestRenderTimelineScreen_NilSetIsExplicit(t *testing.T) {
	lines := RenderTimelineScreen(nil, nil, 0, false)
	if len(lines) != 1 || lines[0] != "No task selected." {
		t.Fatalf("expected a single explicit line, got: %v", lines)
	}
}

func TestRenderTimelineScreen_SectionsAndOrder(t *testing.T) {
	set := buildFixtureEvidenceSet()
	rows := BuildRows(set)
	lines := RenderTimelineScreen(set, rows, 0, false)
	joined := strings.Join(lines, "\n")

	// The new timeline shows human-readable summaries, not raw event types and IDs.
	// IDs are still in the detail view (drill-down), not on the list.
	for _, want := range []string{
		"Events",
		"Sessions",
		"Workspace Changes",
		"Commits",
		"Limitations",
		"Task started",     // humanSummary for task_started
		"Edit finished",    // humanSummary for tool_post_use on Edit
		"claude",           // session command
		"auth.go",
		"deadbee",          // shortened commit SHA
		"missing_blob",     // limitation detail
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("expected timeline screen to contain %q, got:\n%s", want, joined)
		}
	}

	// Section order: Events before Sessions before Workspace Changes
	// before Commits before Limitations, same order as CLI's RenderInspect.
	idx := func(s string) int { return strings.Index(joined, s) }
	if !(idx("Events") < idx("Sessions") &&
		idx("Sessions") < idx("Workspace Changes") &&
		idx("Workspace Changes") < idx("Commits") &&
		idx("Commits") < idx("Limitations")) {
		t.Errorf("expected sections in order, got:\n%s", joined)
	}

	// Event order is deterministic (from the database), but we now show human
	// summaries instead of raw IDs, so we can't easily test order via the
	// displayed output. The order is guaranteed by the underlying query.
}

func TestRenderTimelineScreen_MarksSelectedRow(t *testing.T) {
	set := buildFixtureEvidenceSet()
	rows := BuildRows(set)

	// rows[1] is the second event. With color=false, selected rows should have "> " prefix.
	lines := RenderTimelineScreen(set, rows, 1, false)

	// Find lines containing distinctive event summaries (not IDs, which are now hidden from list view).
	var eventLine1, eventLine2, sessionLine string
	for _, l := range lines {
		if strings.Contains(l, "Task started") {
			eventLine1 = l
		}
		if strings.Contains(l, "Edit finished") {
			eventLine2 = l
		}
		if strings.Contains(l, "Session:") {
			sessionLine = l
		}
	}

	// First event (rows[0]) should be unmarked: starts with "  " (two spaces).
	if strings.HasPrefix(eventLine1, "> ") {
		t.Errorf("expected first event unmarked, got %q", eventLine1)
	}
	// Second event (rows[1]) is selected: starts with "> ".
	if !strings.HasPrefix(eventLine2, "> ") {
		t.Errorf("expected second event marked selected, got %q", eventLine2)
	}
	// Session line (different row section, not selected) should be unmarked.
	if strings.HasPrefix(sessionLine, "> ") {
		t.Errorf("expected session row unmarked, got %q", sessionLine)
	}
}

func TestRenderTimelineScreen_BlobReferencesAreLabeledRawEvidence(t *testing.T) {
	set := buildFixtureEvidenceSet()
	rows := BuildRows(set)
	joined := strings.Join(RenderTimelineScreen(set, rows, 0, false), "\n")

	if !strings.Contains(joined, "[blob]") {
		t.Errorf("expected event blob reference, got:\n%s", joined)
	}
	if !strings.Contains(joined, "[pty blob]") {
		t.Errorf("expected session PTY blob reference, got:\n%s", joined)
	}
}

// TestEventSummary_CommandFinishedHasSingleParenPair proves the
// command_finished summary doesn't double-wrap the duration in parentheses
// (a bug observed in the wild as "Command finished (exit 0 (1m31s))" instead
// of "Command finished (exit 0, 1m31s)").
func TestEventSummary_CommandFinishedHasSingleParenPair(t *testing.T) {
	payload := map[string]any{
		"exit_code":   float64(0),
		"duration_ms": float64(91000), // 1m31s
	}
	got := eventSummary("command_finished", payload)

	if !strings.Contains(got, "(exit 0, ") {
		t.Errorf("expected single paren pair around exit and duration, got %q", got)
	}
	if strings.Contains(got, "(exit 0 (") {
		t.Errorf("expected no doubled parentheses, got %q", got)
	}
}

// TestEventSummary_HookFileChangedIsHumanized proves hook_file_changed events
// (Claude Code's PostToolUse hook naming a file-editing tool) get a sentence
// summary instead of falling through to the raw event_type string — a bug
// observed in the wild as bare "hook_file_changed" rows in the timeline.
func TestEventSummary_HookFileChangedIsHumanized(t *testing.T) {
	payload := map[string]any{
		"tool_name": "Edit",
		"tool_input": map[string]any{
			"file_path": "/repo/internal/auth.go",
		},
	}
	got := eventSummary("hook_file_changed", payload)

	if got == "hook_file_changed" {
		t.Fatalf("expected a humanized summary, got the raw event_type %q", got)
	}
	if !strings.Contains(got, "Edit") || !strings.Contains(got, "/repo/internal/auth.go") {
		t.Errorf("expected summary to mention the tool and file path, got %q", got)
	}
}

// TestEventSummary_HookFileChangedFallsBackWithoutToolName proves a
// hook_file_changed payload missing tool_name still gets a sentence, never
// the raw event_type.
func TestEventSummary_HookFileChangedFallsBackWithoutToolName(t *testing.T) {
	got := eventSummary("hook_file_changed", map[string]any{})
	if got == "hook_file_changed" {
		t.Fatalf("expected a humanized fallback, got the raw event_type %q", got)
	}
}
