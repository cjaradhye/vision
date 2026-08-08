package workspace

import "testing"

func TestNewSnapshotSortsPaths(t *testing.T) {
	snap := NewSnapshot([]PathEntry{
		{Path: "b.txt", Digest: "d2"},
		{Path: "a.txt", Digest: "d1"},
	})

	if len(snap.Paths) != 2 || snap.Paths[0].Path != "a.txt" || snap.Paths[1].Path != "b.txt" {
		t.Fatalf("expected sorted paths, got %+v", snap.Paths)
	}
}

func TestComputeTreeDigestOrderIndependent(t *testing.T) {
	a := ComputeTreeDigest([]PathEntry{
		{Path: "a.txt", Digest: "d1"},
		{Path: "b.txt", Digest: "d2"},
	})
	b := ComputeTreeDigest([]PathEntry{
		{Path: "b.txt", Digest: "d2"},
		{Path: "a.txt", Digest: "d1"},
	})

	if a != b {
		t.Fatalf("expected order-independent tree digest, got %q vs %q", a, b)
	}
}

func TestComputeTreeDigestChangesWithContent(t *testing.T) {
	a := ComputeTreeDigest([]PathEntry{{Path: "a.txt", Digest: "d1"}})
	b := ComputeTreeDigest([]PathEntry{{Path: "a.txt", Digest: "d2"}})

	if a == b {
		t.Fatal("expected different tree digests for different content digests")
	}
}

func TestNewSnapshotDeterministic(t *testing.T) {
	entries := []PathEntry{
		{Path: "x.txt", Digest: "dx"},
		{Path: "y.txt", Digest: "dy"},
	}
	s1 := NewSnapshot(entries)
	s2 := NewSnapshot(entries)

	if s1.TreeDigest != s2.TreeDigest {
		t.Fatalf("expected identical tree digests for identical entries, got %q vs %q", s1.TreeDigest, s2.TreeDigest)
	}
}

func TestDiffHasChanges(t *testing.T) {
	if (Diff{Unchanged: []string{"a"}}).HasChanges() {
		t.Fatal("expected Unchanged alone not to count as a change")
	}
	if !(Diff{Created: []string{"a"}}).HasChanges() {
		t.Fatal("expected Created to count as a change")
	}
	if !(Diff{Modified: []string{"a"}}).HasChanges() {
		t.Fatal("expected Modified to count as a change")
	}
	if !(Diff{Deleted: []string{"a"}}).HasChanges() {
		t.Fatal("expected Deleted to count as a change")
	}
}

func TestAttributionExactlyTwoValues(t *testing.T) {
	valid := map[Attribution]bool{
		AttributionSessionAssociated: true,
		AttributionUnattributed:      true,
	}
	if len(valid) != 2 {
		t.Fatalf("expected exactly two Attribution values, got %d", len(valid))
	}
}
