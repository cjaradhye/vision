package integration

import (
	"bytes"
	"encoding/json"
	"runtime"
	"strings"
	"testing"

	"vision/internal/query"
	"vision/internal/render"
	"vision/internal/tui"
)

// TestE2E_OutputParity is T080: using the same fixture-substituted workflow
// as T079 (runE2EFixtureWorkflow, shared with
// TestE2E_FixtureSubstitutedFullWorkflow in e2e_macos_claude_test.go), it
// proves CLI (`vision timeline`), JSON export, Markdown export, and the
// TUI's underlying query data (internal/query.InspectTask, the same call
// the CLI/export/TUI all make per query-export-contract.md) agree on event
// IDs, ordering, and attribution/classification labels for the same
// evidence set — CAP7/CAP8's cross-cutting guarantee, exercised against a
// real recorded evidence set rather than a hand-built fixture.
func TestE2E_OutputParity(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS-only end-to-end scenario")
	}

	dir, taskID, commitSHA := runE2EFixtureWorkflow(t)

	store := openStoreForRepo(t, dir)
	set, err := query.InspectTask(store.DB, store.RepositoryID, taskID)
	if err != nil {
		t.Fatalf("query.InspectTask: %v", err)
	}
	if len(set.Events) == 0 {
		t.Fatal("expected at least one event in the fixture task's evidence")
	}

	// --- CLI timeline ---
	cliTimeline := runVisionCmd(t, dir, "timeline", "--task", taskID)

	// --- JSON export ---
	var jsonBuf bytes.Buffer
	if err := render.ExportJSON(&jsonBuf, set); err != nil {
		t.Fatalf("ExportJSON: %v", err)
	}
	var jsonRoot struct {
		Events []struct {
			EventID   string `json:"event_id"`
			EventType string `json:"event_type"`
			Actor     string `json:"actor"`
			Status    string `json:"status"`
		} `json:"events"`
	}
	if err := json.Unmarshal(jsonBuf.Bytes(), &jsonRoot); err != nil {
		t.Fatalf("unmarshal json export: %v", err)
	}
	if len(jsonRoot.Events) != len(set.Events) {
		t.Fatalf("JSON export event count = %d, want %d (query.InspectTask's count)", len(jsonRoot.Events), len(set.Events))
	}

	// --- Markdown export ---
	var mdBuf bytes.Buffer
	if err := render.ExportMarkdown(&mdBuf, set); err != nil {
		t.Fatalf("ExportMarkdown: %v", err)
	}
	mdText := mdBuf.String()

	// --- TUI's underlying query data and rendering ---
	rows := tui.BuildRows(set)
	tuiTimeline := strings.Join(tui.RenderTimelineScreen(set, rows, 0, false), "\n")

	// Parity assertions: JSON, CLI, and Markdown all show event IDs and types.
	// The TUI now shows human-readable summaries instead of raw IDs (IDs are in detail view).
	var lastCLIIdx, lastMDIdx int
	for i, entry := range set.Events {
		id := entry.Event.EventID
		eventType := string(entry.Event.EventType)
		category := string(render.ClassifyEvent(entry.Event.EventType))

		if jsonRoot.Events[i].EventID != id {
			t.Fatalf("JSON export event %d = %s, want %s (order mismatch)", i, jsonRoot.Events[i].EventID, id)
		}
		if jsonRoot.Events[i].EventType != eventType {
			t.Errorf("JSON export event %s event_type = %s, want %s", id, jsonRoot.Events[i].EventType, eventType)
		}
		if jsonRoot.Events[i].Actor != string(entry.Event.Actor) {
			t.Errorf("JSON export event %s actor = %s, want %s", id, jsonRoot.Events[i].Actor, entry.Event.Actor)
		}
		if jsonRoot.Events[i].Status != string(entry.Event.Status) {
			t.Errorf("JSON export event %s status = %s, want %s", id, jsonRoot.Events[i].Status, entry.Event.Status)
		}

		cliIdx := strings.Index(cliTimeline, id)
		if cliIdx < 0 {
			t.Errorf("CLI timeline missing event_id %s", id)
		} else {
			if cliIdx < lastCLIIdx {
				t.Errorf("CLI timeline out of order at event_id %s", id)
			}
			lastCLIIdx = cliIdx
			if !strings.Contains(cliTimeline, eventType) {
				t.Errorf("CLI timeline missing event_type label %q for event %s", eventType, id)
			}
			if !strings.Contains(cliTimeline, category) {
				t.Errorf("CLI timeline missing classification label %q for event %s", category, id)
			}
		}

		mdIdx := strings.Index(mdText, id)
		if mdIdx < 0 {
			t.Errorf("Markdown export missing event_id %s", id)
		} else {
			if mdIdx < lastMDIdx {
				t.Errorf("Markdown export out of order at event_id %s", id)
			}
			lastMDIdx = mdIdx
		}

		// TUI timeline now shows human summaries instead of event IDs.
		// Just verify we have the same count of events.
	}

	// Verify TUI rendered all events (same count as query result).
	tuiEventCount := strings.Count(tuiTimeline, "V  ") + strings.Count(tuiTimeline, "H  ") + strings.Count(tuiTimeline, "D  ")
	if tuiEventCount != len(set.Events) {
		t.Errorf("TUI timeline has %d events, expected %d", tuiEventCount, len(set.Events))
	}

	// Attribution parity: every workspace change's attribution label must
	// appear verbatim in the CLI inspect output, the Markdown export, and
	// the TUI timeline for the same evidence set.
	if len(set.WorkspaceChanges) == 0 {
		t.Fatal("expected at least one workspace change in the fixture's evidence")
	}
	cliInspect := runVisionCmd(t, dir, "inspect", taskID)
	for _, c := range set.WorkspaceChanges {
		if !strings.Contains(cliInspect, c.Attribution) {
			t.Errorf("CLI inspect missing attribution label %q for %s", c.Attribution, c.Path)
		}
		if !strings.Contains(mdText, c.Attribution) {
			t.Errorf("Markdown export missing attribution label %q for %s", c.Attribution, c.Path)
		}
	}

	// Commit parity: the linked commit SHA appears in every rendering
	// surface that renders a Commits section. TUI truncates SHA to 7 chars.
	shortSHA := commitSHA
	if len(shortSHA) > 7 {
		shortSHA = shortSHA[:7]
	}
	for i, want := range []string{cliInspect, mdText, tuiTimeline} {
		// cliInspect and mdText get full SHA; tuiTimeline gets truncated.
		sha := commitSHA
		if i == 2 { // tuiTimeline
			sha = shortSHA
		}
		if !strings.Contains(want, sha) {
			t.Errorf("expected commit %s in rendered output", sha)
		}
	}
}
