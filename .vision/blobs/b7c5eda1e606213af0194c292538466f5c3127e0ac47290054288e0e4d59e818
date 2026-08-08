package claudehooks

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"vision/internal/recorder"
)

// fixtureManifest mirrors tests/fixtures/claude-hooks/manifest.json, kept as
// a small parallel struct here (rather than importing the integration test
// tree) so this package's tests have no dependency on tests/integration.
type fixtureManifestEntry struct {
	File                 string   `json:"file"`
	ValidJSON            bool     `json:"valid_json"`
	Category             string   `json:"category"`
	ExpectEventType      string   `json:"expect_event_type"`
	ExpectActor          string   `json:"expect_actor"`
	ExpectStatus         string   `json:"expect_status"`
	ExpectOriginalType   string   `json:"expect_original_type"`
	ExpectRetainedFields []string `json:"expect_retained_fields"`
}

type fixtureManifest struct {
	Fixtures []fixtureManifestEntry `json:"fixtures"`
}

func fixturesDir(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd: %v", err)
	}
	return filepath.Join(wd, "..", "..", "tests", "fixtures", "claude-hooks")
}

func loadManifest(t *testing.T) fixtureManifest {
	t.Helper()
	dir := fixturesDir(t)
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		t.Fatalf("read manifest.json: %v", err)
	}
	var m fixtureManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("parse manifest.json: %v", err)
	}
	return m
}

func TestNormalize_MatchesManifestForEveryFixture(t *testing.T) {
	dir := fixturesDir(t)
	manifest := loadManifest(t)

	for _, entry := range manifest.Fixtures {
		entry := entry
		t.Run(entry.File, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join(dir, entry.File))
			if err != nil {
				t.Fatalf("read fixture %s: %v", entry.File, err)
			}

			normalized, err := Normalize(raw)
			if !entry.ValidJSON {
				if err == nil {
					t.Fatalf("Normalize(%s): expected an error for invalid JSON, got none", entry.File)
				}
				return
			}
			if err != nil {
				t.Fatalf("Normalize(%s): unexpected error: %v", entry.File, err)
			}

			if got := string(normalized.Category); got != entry.Category {
				t.Errorf("Normalize(%s).Category = %q, want %q", entry.File, got, entry.Category)
			}
			if normalized.EventType != entry.ExpectEventType {
				t.Errorf("Normalize(%s).EventType = %q, want %q", entry.File, normalized.EventType, entry.ExpectEventType)
			}
			if entry.ExpectActor != "" && string(normalized.Actor) != entry.ExpectActor {
				t.Errorf("Normalize(%s).Actor = %q, want %q", entry.File, normalized.Actor, entry.ExpectActor)
			}
			if entry.ExpectStatus != "" && string(normalized.Status) != entry.ExpectStatus {
				t.Errorf("Normalize(%s).Status = %q, want %q", entry.File, normalized.Status, entry.ExpectStatus)
			}
			if entry.ExpectOriginalType != "" && normalized.OriginalType != entry.ExpectOriginalType {
				t.Errorf("Normalize(%s).OriginalType = %q, want %q", entry.File, normalized.OriginalType, entry.ExpectOriginalType)
			}
			for _, field := range entry.ExpectRetainedFields {
				if _, ok := normalized.Payload[field]; !ok {
					t.Errorf("Normalize(%s).Payload missing retained field %q", entry.File, field)
				}
			}
			// hook_event_name must always survive into the stored payload,
			// per the contract's "unknown fields are retained" rule.
			if _, ok := normalized.Payload[HookEventNameField]; !ok {
				t.Errorf("Normalize(%s).Payload missing %q", entry.File, HookEventNameField)
			}
		})
	}
}

func TestNormalize_InvalidJSONReturnsError(t *testing.T) {
	_, err := Normalize([]byte(`{not valid json`))
	if err == nil {
		t.Fatal("Normalize: expected an error for invalid JSON")
	}
}

func TestNormalize_UnknownEventTypeRetainsOriginalTypeString(t *testing.T) {
	normalized, err := Normalize([]byte(`{"hook_event_name": "SomethingVisionDoesNotKnow", "foo": "bar"}`))
	if err != nil {
		t.Fatalf("Normalize: unexpected error: %v", err)
	}
	if normalized.Category != CategoryUnknown {
		t.Errorf("Category = %q, want %q", normalized.Category, CategoryUnknown)
	}
	if normalized.EventType != recorder.EventHookUnknown {
		t.Errorf("EventType = %q, want %q", normalized.EventType, recorder.EventHookUnknown)
	}
	if normalized.OriginalType != "SomethingVisionDoesNotKnow" {
		t.Errorf("OriginalType = %q, want %q", normalized.OriginalType, "SomethingVisionDoesNotKnow")
	}
	if got, ok := normalized.Payload["hook_event_name"]; !ok || got != "SomethingVisionDoesNotKnow" {
		t.Errorf("Payload[hook_event_name] = %v, want %q retained", got, "SomethingVisionDoesNotKnow")
	}
	if normalized.Payload["foo"] != "bar" {
		t.Errorf("Payload[foo] = %v, want %q retained", normalized.Payload["foo"], "bar")
	}
}

func TestNormalize_MissingHookEventNameBecomesUnknown(t *testing.T) {
	normalized, err := Normalize([]byte(`{"some_other_field": 1}`))
	if err != nil {
		t.Fatalf("Normalize: unexpected error: %v", err)
	}
	if normalized.Category != CategoryUnknown {
		t.Errorf("Category = %q, want %q", normalized.Category, CategoryUnknown)
	}
	if normalized.OriginalType != "" {
		t.Errorf("OriginalType = %q, want empty", normalized.OriginalType)
	}
}
