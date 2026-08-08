package storage

import (
	"sort"
	"testing"
	"time"
)

func TestNewID_HasExpectedPrefix(t *testing.T) {
	id := NewID("evt")
	if len(id) < 5 || id[:4] != "evt_" {
		t.Errorf("NewID(%q) = %q, want evt_ prefix", "evt", id)
	}
}

func TestNewID_Unique(t *testing.T) {
	seen := make(map[string]bool)
	for i := 0; i < 10000; i++ {
		id := NewID("evt")
		if seen[id] {
			t.Fatalf("duplicate ID generated: %s", id)
		}
		seen[id] = true
	}
}

func TestNewID_SortableByGenerationTime(t *testing.T) {
	var ids []string
	for i := 0; i < 5; i++ {
		ids = append(ids, NewID("evt"))
		time.Sleep(2 * time.Millisecond)
	}

	sorted := make([]string, len(ids))
	copy(sorted, ids)
	sort.Strings(sorted)

	for i := range ids {
		if ids[i] != sorted[i] {
			t.Errorf("IDs not in sorted order: generated %v, sorted %v", ids, sorted)
			break
		}
	}
}
