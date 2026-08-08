package tui

import (
	"strings"
	"testing"
)

func TestRenderTimelineScreen_NilSetIsExplicit(t *testing.T) {
	lines := RenderTimelineScreen(nil, nil, 0)
	if len(lines) != 1 || lines[0] != "No task selected." {
		t.Fatalf("expected a single explicit line, got: %v", lines)
	}
}

func TestRenderTimelineScreen_SectionsAndOrder(t *testing.T) {
	set := buildFixtureEvidenceSet()
	rows := BuildRows(set)
	lines := RenderTimelineScreen(set, rows, 0)
	joined := strings.Join(lines, "\n")

	for _, want := range []string{
		"== Timeline ==",
		"== Sessions ==",
		"== Workspace Changes (derived observation) ==",
		"== Commits ==",
		"== Limitations ==",
		"task_started",
		"tool_post_use",
		"vision observation",
		"structured enrichment",
		"evt_0000000000000000000001",
		"evt_0000000000000000000002",
		"sess_0000000000000000000001",
		"auth.go",
		"deadbeef00000000000000000000000000000000",
		"missing_blob",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("expected timeline screen to contain %q, got:\n%s", want, joined)
		}
	}

	// Section order: Timeline before Sessions before Workspace Changes
	// before Commits before Limitations, same order as CLI's RenderInspect.
	idx := func(s string) int { return strings.Index(joined, s) }
	if !(idx("== Timeline ==") < idx("== Sessions ==") &&
		idx("== Sessions ==") < idx("== Workspace Changes") &&
		idx("== Workspace Changes") < idx("== Commits ==") &&
		idx("== Commits ==") < idx("== Limitations ==")) {
		t.Errorf("expected sections in CLI order, got:\n%s", joined)
	}

	// Event order within Timeline: evt...0001 before evt...0002.
	if idx("evt_0000000000000000000001") > idx("evt_0000000000000000000002") {
		t.Errorf("expected events in deterministic order, got:\n%s", joined)
	}
}

func TestRenderTimelineScreen_MarksSelectedRow(t *testing.T) {
	set := buildFixtureEvidenceSet()
	rows := BuildRows(set)

	// rows[1] is the second event (evt...0002).
	lines := RenderTimelineScreen(set, rows, 1)
	var eventLine1, eventLine2, sessionLine string
	for _, l := range lines {
		trimmed := strings.TrimLeft(l, "> ")
		if strings.Contains(l, "evt_0000000000000000000001") {
			eventLine1 = l
		}
		if strings.Contains(l, "evt_0000000000000000000002") {
			eventLine2 = l
		}
		if strings.Contains(trimmed, "sess_0000000000000000000001") && strings.Contains(l, "command=") {
			sessionLine = l
		}
	}

	if strings.HasPrefix(eventLine1, "> ") {
		t.Errorf("expected first event unmarked, got %q", eventLine1)
	}
	if !strings.HasPrefix(eventLine2, "> ") {
		t.Errorf("expected second event marked selected, got %q", eventLine2)
	}
	if strings.HasPrefix(sessionLine, "> ") {
		t.Errorf("expected session row unmarked, got %q", sessionLine)
	}
}

func TestRenderTimelineScreen_BlobReferencesAreLabeledRawEvidence(t *testing.T) {
	set := buildFixtureEvidenceSet()
	rows := BuildRows(set)
	joined := strings.Join(RenderTimelineScreen(set, rows, 0), "\n")

	if !strings.Contains(joined, "raw evidence: blob sha256:aaaa") {
		t.Errorf("expected event blob reference labeled raw evidence, got:\n%s", joined)
	}
	if !strings.Contains(joined, "raw transcript blob sha256:bbbb") {
		t.Errorf("expected session PTY blob reference, got:\n%s", joined)
	}
}
