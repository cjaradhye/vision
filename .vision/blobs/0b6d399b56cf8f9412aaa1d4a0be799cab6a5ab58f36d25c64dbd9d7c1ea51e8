package query

import (
	"encoding/json"
	"testing"
)

// TestLimitationKindsAreStable pins the exact Limitation kind strings, since
// CLI/export/TUI rendering and any external consumer of JSON export will
// switch on these values.
func TestLimitationKindsAreStable(t *testing.T) {
	cases := map[LimitationKind]string{
		LimitationMissingBlob:        "missing_blob",
		LimitationCorruptPayload:     "corrupt_payload",
		LimitationUnassociatedCommit: "unassociated_commit",
		LimitationNotFound:           "not_found",
	}
	for kind, want := range cases {
		if string(kind) != want {
			t.Errorf("LimitationKind %v: got %q, want %q", kind, string(kind), want)
		}
	}
}

// TestEvidenceSetZeroValueIsUsable ensures a zero-value EvidenceSet (e.g. one
// built without ever finding a task) has nil-safe, JSON-marshalable slices
// rather than panicking or requiring callers to special-case "no evidence"
// separately from "empty evidence".
func TestEvidenceSetZeroValueIsUsable(t *testing.T) {
	var set EvidenceSet
	b, err := json.Marshal(set)
	if err != nil {
		t.Fatalf("marshal zero-value EvidenceSet: %v", err)
	}
	if len(b) == 0 {
		t.Fatal("expected non-empty JSON for zero-value EvidenceSet")
	}
	if set.Task != nil {
		t.Fatal("expected zero-value EvidenceSet.Task to be nil")
	}
}

// TestFilterNilMeansNoTaskScope documents the zero-value contract: a nil
// TaskID means "no filter", not "filter to the empty string task".
func TestFilterNilMeansNoTaskScope(t *testing.T) {
	var f Filter
	if f.TaskID != nil {
		t.Fatal("expected zero-value Filter.TaskID to be nil")
	}
}
