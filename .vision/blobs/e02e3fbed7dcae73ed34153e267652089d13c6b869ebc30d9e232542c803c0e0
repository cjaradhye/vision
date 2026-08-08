package render

import (
	"bytes"
	"os"
	"testing"

	"vision/internal/query"
)

const markdownGoldenPath = "../../tests/fixtures/exports/task_evidence.md"

func TestExportMarkdownMatchesGoldenFixture(t *testing.T) {
	set := buildFixtureEvidenceSet()

	var buf bytes.Buffer
	if err := ExportMarkdown(&buf, set); err != nil {
		t.Fatalf("ExportMarkdown: %v", err)
	}

	golden, err := os.ReadFile(markdownGoldenPath)
	if err != nil {
		t.Fatalf("read golden fixture %s: %v", markdownGoldenPath, err)
	}

	if buf.String() != string(golden) {
		t.Fatalf("ExportMarkdown output does not match golden fixture %s.\ngot:\n%s\nwant:\n%s", markdownGoldenPath, buf.String(), string(golden))
	}
}

func TestExportMarkdownContainsRawEnrichmentDerivedLabelsAndLimitations(t *testing.T) {
	set := buildFixtureEvidenceSet()

	var buf bytes.Buffer
	if err := ExportMarkdown(&buf, set); err != nil {
		t.Fatalf("ExportMarkdown: %v", err)
	}
	got := buf.String()

	mustContain := []string{
		"# Task: Fix authentication timeout",
		"## Timeline",
		"[structured enrichment]",
		"[vision observation]",
		"raw evidence: raw blob `sha256:aaaa",
		"## Sessions",
		"raw evidence: raw transcript `sha256:bbbb",
		"## Workspace Changes (derived observation)",
		"session-associated",
		"## Commits",
		"deadbeef",
		"## Limitations",
		"missing_blob",
	}
	for _, want := range mustContain {
		if !bytes.Contains([]byte(got), []byte(want)) {
			t.Fatalf("ExportMarkdown output missing %q; full output:\n%s", want, got)
		}
	}
}

func TestExportMarkdownEmptySetShowsExplicitEmptyStates(t *testing.T) {
	var buf bytes.Buffer
	if err := ExportMarkdown(&buf, &query.EvidenceSet{RepositoryID: "repo_empty"}); err != nil {
		t.Fatalf("ExportMarkdown: %v", err)
	}
	got := buf.String()

	for _, want := range []string{
		"No events recorded.",
		"No sessions recorded.",
		"No workspace changes recorded.",
		"No linked commits.",
		"None.",
	} {
		if !bytes.Contains([]byte(got), []byte(want)) {
			t.Fatalf("expected explicit empty-state text %q, got:\n%s", want, got)
		}
	}
}
