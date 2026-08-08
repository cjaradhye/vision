package render

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"vision/internal/query"
)

const jsonGoldenPath = "../../tests/fixtures/exports/task_evidence.json"

func TestExportJSONMatchesGoldenFixture(t *testing.T) {
	set := buildFixtureEvidenceSet()

	var buf bytes.Buffer
	if err := ExportJSON(&buf, set); err != nil {
		t.Fatalf("ExportJSON: %v", err)
	}

	golden, err := os.ReadFile(jsonGoldenPath)
	if err != nil {
		t.Fatalf("read golden fixture %s: %v", jsonGoldenPath, err)
	}

	if buf.String() != string(golden) {
		t.Fatalf("ExportJSON output does not match golden fixture %s.\ngot:\n%s\nwant:\n%s", jsonGoldenPath, buf.String(), string(golden))
	}
}

func TestExportJSONShape(t *testing.T) {
	set := buildFixtureEvidenceSet()

	var buf bytes.Buffer
	if err := ExportJSON(&buf, set); err != nil {
		t.Fatalf("ExportJSON: %v", err)
	}

	var root map[string]any
	if err := json.Unmarshal(buf.Bytes(), &root); err != nil {
		t.Fatalf("unmarshal export: %v", err)
	}

	for _, key := range []string{"schema_version", "repository", "task", "events", "sessions", "workspace_changes", "commits", "limitations"} {
		if _, ok := root[key]; !ok {
			t.Errorf("expected root JSON key %q, got keys %v", key, keysOf(root))
		}
	}

	events, ok := root["events"].([]any)
	if !ok || len(events) != len(set.Events) {
		t.Fatalf("expected %d events, got %v", len(set.Events), root["events"])
	}
	first, ok := events[0].(map[string]any)
	if !ok {
		t.Fatalf("expected event to be an object, got %T", events[0])
	}
	for _, field := range []string{"event_id", "repository_id", "task_id", "session_id", "timestamp", "sequence", "actor", "event_type", "status", "payload", "blob_digest"} {
		if _, ok := first[field]; !ok {
			t.Errorf("expected event field %q, got keys %v", field, keysOf(first))
		}
	}

	// Raw payloads are referenced by digest, never inlined.
	second := events[1].(map[string]any)
	if _, ok := second["payload"].(map[string]any)["raw_bytes"]; ok {
		t.Fatal("payload must not inline raw bytes")
	}
	if second["blob_digest"] == nil {
		t.Fatal("expected blob_digest reference on the tool_post_use event")
	}
}

func TestExportJSONEmptySetProducesEmptyArraysNotNull(t *testing.T) {
	var buf bytes.Buffer
	if err := ExportJSON(&buf, &query.EvidenceSet{RepositoryID: "repo_empty"}); err != nil {
		t.Fatalf("ExportJSON: %v", err)
	}

	var root map[string]any
	if err := json.Unmarshal(buf.Bytes(), &root); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	for _, key := range []string{"events", "sessions", "workspace_changes", "commits", "limitations"} {
		arr, ok := root[key].([]any)
		if !ok {
			t.Fatalf("expected %s to be a JSON array, got %T", key, root[key])
		}
		if arr == nil {
			t.Fatalf("expected %s to be [] not null", key)
		}
	}
	if root["task"] != nil {
		t.Fatalf("expected task to be null when unset, got %v", root["task"])
	}
}

func keysOf(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
