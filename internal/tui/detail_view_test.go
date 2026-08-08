package tui

import (
	"strings"
	"testing"

	"vision/internal/query"
)

func TestRenderDetail_NilSet(t *testing.T) {
	lines := RenderDetail(nil, Row{Kind: RowEvent, Index: 0}, false)
	joined := strings.Join(lines, "\n")
	if !strings.Contains(joined, "Nothing selected.") {
		t.Fatalf("expected explicit empty state, got:\n%s", joined)
	}
}

func TestRenderDetail_Event(t *testing.T) {
	set := buildFixtureEvidenceSet()
	joined := strings.Join(RenderDetail(set, Row{Kind: RowEvent, Index: 1}, false), "\n")

	for _, want := range []string{
		"== Event ==",
		"evt_0000000000000000000002",
		"tool_post_use",
		"structured enrichment",
		"raw blob sha256:aaaa",
		"payload:",
		"tool_name",
		"Edit",
		"task_0000000000000000000001",
		"Fix authentication timeout",
		"sess_0000000000000000000001",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("expected event detail to contain %q, got:\n%s", want, joined)
		}
	}
}

func TestRenderDetail_Session(t *testing.T) {
	set := buildFixtureEvidenceSet()
	joined := strings.Join(RenderDetail(set, Row{Kind: RowSession, Index: 0}, false), "\n")

	for _, want := range []string{
		"== Session ==",
		"sess_0000000000000000000001",
		`command:    "claude"`,
		"exit_code:  0",
		"raw transcript blob sha256:bbbb",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("expected session detail to contain %q, got:\n%s", want, joined)
		}
	}
}

func TestRenderDetail_WorkspaceChange(t *testing.T) {
	set := buildFixtureEvidenceSet()
	joined := strings.Join(RenderDetail(set, Row{Kind: RowWorkspaceChange, Index: 0}, false), "\n")

	for _, want := range []string{
		"== Workspace Change (derived observation) ==",
		"auth.go",
		"modified",
		"session-associated",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("expected workspace change detail to contain %q, got:\n%s", want, joined)
		}
	}
}

func TestRenderDetail_Commit(t *testing.T) {
	set := buildFixtureEvidenceSet()
	joined := strings.Join(RenderDetail(set, Row{Kind: RowCommit, Index: 0}, false), "\n")

	for _, want := range []string{
		"== Commit ==",
		"deadbeef00000000000000000000000000000000",
		"main",
		"task_0000000000000000000001",
		"Fix authentication timeout",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("expected commit detail to contain %q, got:\n%s", want, joined)
		}
	}
}

func TestRenderDetail_UnassociatedCommit(t *testing.T) {
	set := &query.EvidenceSet{
		Commits: []query.Commit{{CommitSHA: "cafef00d", Branch: "main"}},
	}
	joined := strings.Join(RenderDetail(set, Row{Kind: RowCommit, Index: 0}, false), "\n")
	if !strings.Contains(joined, "unassociated") {
		t.Errorf("expected unassociated commit note, got:\n%s", joined)
	}
}

func TestRenderDetail_OutOfRangeIndexIsExplicit(t *testing.T) {
	set := buildFixtureEvidenceSet()
	joined := strings.Join(RenderDetail(set, Row{Kind: RowEvent, Index: 99}, false), "\n")
	if !strings.Contains(joined, "No event at this position.") {
		t.Errorf("expected explicit out-of-range message, got:\n%s", joined)
	}
}
