package render

import (
	"bytes"
	"testing"

	"vision/internal/query"
)

func TestRenderTimelineGolden(t *testing.T) {
	set := buildFixtureEvidenceSet()

	var buf bytes.Buffer
	RenderTimeline(&buf, set.Events, nil, false)

	want := `2026-01-01T10:00:00Z  [vision observation] task_started           actor=vision   status=completed event_id=evt_0000000000000000000001 task_id=task_0000000000000000000001 ("Fix authentication timeout")
2026-01-01T10:01:00Z  [structured enrichment] tool_post_use          actor=claude   status=completed event_id=evt_0000000000000000000002 task_id=task_0000000000000000000001 ("Fix authentication timeout") session_id=sess_0000000000000000000001
    raw evidence: blob sha256:aaaa000000000000000000000000000000000000000000000000000000001111
2026-01-01T10:02:00Z  [derived observation] file_change            actor=vision   status=observed  event_id=evt_0000000000000000000003 task_id=task_0000000000000000000001 ("Fix authentication timeout") session_id=sess_0000000000000000000001
2026-01-01T10:03:00Z  [vision observation] commit_created         actor=vision   status=observed  event_id=evt_0000000000000000000004 task_id=task_0000000000000000000001 ("Fix authentication timeout")
== Limitations ==
None.
`

	if buf.String() != want {
		t.Fatalf("RenderTimeline output mismatch.\ngot:\n%s\nwant:\n%s", buf.String(), want)
	}
}

func TestRenderTimelineEmpty(t *testing.T) {
	var buf bytes.Buffer
	RenderTimeline(&buf, nil, nil, false)

	want := "No events recorded.\n== Limitations ==\nNone.\n"
	if buf.String() != want {
		t.Fatalf("got %q, want %q", buf.String(), want)
	}
}

func TestRenderTimelineWithLimitations(t *testing.T) {
	var buf bytes.Buffer
	digest := "abc123"
	eventID := "evt_x"
	RenderTimeline(&buf, nil, []query.Limitation{
		{Kind: query.LimitationMissingBlob, Detail: "missing thing", EventID: &eventID, Digest: &digest},
	}, false)

	want := "No events recorded.\n== Limitations ==\n- [missing_blob] missing thing\n"
	if buf.String() != want {
		t.Fatalf("got %q, want %q", buf.String(), want)
	}
}

func TestRenderInspectGolden(t *testing.T) {
	set := buildFixtureEvidenceSet()

	var buf bytes.Buffer
	RenderInspect(&buf, set, false)

	got := buf.String()

	mustContain := []string{
		"Task:       Fix authentication timeout",
		"ID:         task_0000000000000000000001",
		"State:      stopped",
		"Started at: 2026-01-01T10:00:00Z",
		"Stopped at: 2026-01-01T11:00:00Z",
		"== Timeline ==",
		"[vision observation] task_started",
		"== Sessions ==",
		"sess_0000000000000000000001",
		"raw evidence: raw transcript blob sha256:bbbb000000000000000000000000000000000000000000000000000000002222",
		"== Workspace Changes (derived observation) ==",
		"session-associated",
		"auth.go",
		"== Commits ==",
		"deadbeef00000000000000000000000000000000",
		"== Limitations ==",
		"[missing_blob]",
	}
	for _, want := range mustContain {
		if !bytes.Contains([]byte(got), []byte(want)) {
			t.Fatalf("RenderInspect output missing %q; full output:\n%s", want, got)
		}
	}
}

func TestRenderInspectNoTask(t *testing.T) {
	var buf bytes.Buffer
	RenderInspect(&buf, &query.EvidenceSet{RepositoryID: "repo_1"}, false)

	got := buf.String()
	if !bytes.Contains([]byte(got), []byte("No task associated with this evidence.")) {
		t.Fatalf("expected explicit no-task message, got:\n%s", got)
	}
}

func TestRenderHistoryGolden(t *testing.T) {
	set := buildFixtureEvidenceSet()

	var buf bytes.Buffer
	RenderHistory(&buf, []query.TaskSummary{{Task: *set.Task, CommitCount: 1}}, false)

	want := "task_0000000000000000000001  stopped   started=2026-01-01T10:00:00Z stopped=2026-01-01T11:00:00Z  commits=1  \"Fix authentication timeout\"\n"
	if buf.String() != want {
		t.Fatalf("got %q, want %q", buf.String(), want)
	}
}

func TestRenderHistoryEmpty(t *testing.T) {
	var buf bytes.Buffer
	RenderHistory(&buf, nil, false)
	if buf.String() != "No tasks recorded.\n" {
		t.Fatalf("got %q", buf.String())
	}
}

func TestRenderSearchGolden(t *testing.T) {
	set := buildFixtureEvidenceSet()

	var buf bytes.Buffer
	RenderSearch(&buf, "auth", set.Events[:1], false)

	got := buf.String()
	if !bytes.Contains([]byte(got), []byte(`Search results for "auth": 1 match(es)`)) {
		t.Fatalf("expected header with match count, got:\n%s", got)
	}
	if !bytes.Contains([]byte(got), []byte("task_started")) {
		t.Fatalf("expected the matched event in output, got:\n%s", got)
	}
}

func TestRenderSearchNoMatches(t *testing.T) {
	var buf bytes.Buffer
	RenderSearch(&buf, "nothing", nil, false)

	want := `Search results for "nothing": 0 match(es)` + "\n\n"
	if buf.String() != want {
		t.Fatalf("got %q, want %q", buf.String(), want)
	}
}

// TestEvidenceCategoryLabelsDistinguishRawFromEnrichmentFromDerived pins the
// exact labeling contract that separates raw evidence, structured
// enrichment, and derived observation in every rendered view (the
// constitution's Evidence Over Inference principle applied to output, not
// just storage).
func TestEvidenceCategoryLabelsDistinguishRawFromEnrichmentFromDerived(t *testing.T) {
	cases := map[string]EvidenceCategory{
		"tool_post_use":      CategoryStructuredEnrich,
		"hook_unknown":       CategoryStructuredEnrich,
		"file_change":        CategoryDerivedObservation,
		"workspace_snapshot": CategoryDerivedObservation,
		"task_started":       CategoryVisionObservation,
		"commit_created":     CategoryVisionObservation,
	}
	for eventType, want := range cases {
		if got := ClassifyEvent(eventType); got != want {
			t.Errorf("ClassifyEvent(%q) = %q, want %q", eventType, got, want)
		}
	}
	if CategoryRawEvidence != "raw evidence" {
		t.Errorf("CategoryRawEvidence = %q", CategoryRawEvidence)
	}
}
