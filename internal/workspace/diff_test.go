package workspace

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"vision/internal/storage"
)

func TestComputeDiffCategories(t *testing.T) {
	older := NewSnapshot([]PathEntry{
		{Path: "keep.txt", Digest: "d1"},
		{Path: "change.txt", Digest: "d2"},
		{Path: "remove.txt", Digest: "d3"},
	})
	newer := NewSnapshot([]PathEntry{
		{Path: "keep.txt", Digest: "d1"},
		{Path: "change.txt", Digest: "d2-new"},
		{Path: "add.txt", Digest: "d4"},
	})

	diff := Compute(older, newer)

	assertPaths(t, "Created", diff.Created, []string{"add.txt"})
	assertPaths(t, "Modified", diff.Modified, []string{"change.txt"})
	assertPaths(t, "Deleted", diff.Deleted, []string{"remove.txt"})
	assertPaths(t, "Unchanged", diff.Unchanged, []string{"keep.txt"})
}

func assertPaths(t *testing.T, label string, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: got %v, want %v", label, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s: got %v, want %v", label, got, want)
		}
	}
}

func newTestBlobStore(t *testing.T) *storage.BlobStore {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "vision.db")
	db, err := storage.Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := storage.Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	root := filepath.Join(dir, "blobs")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	return storage.NewBlobStore(root, db)
}

func TestPersistDiffWithChangesWritesBlob(t *testing.T) {
	store := newTestBlobStore(t)
	diff := Diff{Created: []string{"a.txt"}}

	digest, err := PersistDiff(store, diff)
	if err != nil {
		t.Fatalf("PersistDiff: %v", err)
	}
	if digest == nil {
		t.Fatal("expected non-nil digest for a diff with changes")
	}

	raw, err := store.Read(*digest)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	var roundTrip Diff
	if err := json.Unmarshal(raw, &roundTrip); err != nil {
		t.Fatalf("unmarshal persisted diff: %v", err)
	}
	if len(roundTrip.Created) != 1 || roundTrip.Created[0] != "a.txt" {
		t.Fatalf("unexpected round-tripped diff: %+v", roundTrip)
	}
}

func TestPersistDiffWithoutChangesReturnsNil(t *testing.T) {
	store := newTestBlobStore(t)
	diff := Diff{Unchanged: []string{"a.txt"}}

	digest, err := PersistDiff(store, diff)
	if err != nil {
		t.Fatalf("PersistDiff: %v", err)
	}
	if digest != nil {
		t.Fatalf("expected nil digest for a diff with no changes, got %q", *digest)
	}
}

func TestPersistDiffNilStoreReturnsNil(t *testing.T) {
	digest, err := PersistDiff(nil, Diff{Created: []string{"a.txt"}})
	if err != nil {
		t.Fatalf("PersistDiff: %v", err)
	}
	if digest != nil {
		t.Fatal("expected nil digest for a nil store")
	}
}
