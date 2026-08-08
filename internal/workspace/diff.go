package workspace

import (
	"encoding/json"
	"sort"

	"vision/internal/storage"
)

// DiffBlobMediaType is the BlobStore media type used for a persisted
// workspace diff, per data-model.md's Blob entity.
const DiffBlobMediaType = "workspace-diff"

// Compute returns the Diff between an older and a newer Snapshot: a path
// present only in newer is Created, present only in older is Deleted,
// present in both with a different digest is Modified, and present in
// both with the same digest is Unchanged.
func Compute(older, newer Snapshot) Diff {
	oldByPath := make(map[string]string, len(older.Paths))
	for _, e := range older.Paths {
		oldByPath[e.Path] = e.Digest
	}
	newByPath := make(map[string]string, len(newer.Paths))
	for _, e := range newer.Paths {
		newByPath[e.Path] = e.Digest
	}

	var d Diff
	for _, e := range newer.Paths {
		oldDigest, existed := oldByPath[e.Path]
		switch {
		case !existed:
			d.Created = append(d.Created, e.Path)
		case oldDigest != e.Digest:
			d.Modified = append(d.Modified, e.Path)
		default:
			d.Unchanged = append(d.Unchanged, e.Path)
		}
	}
	for _, e := range older.Paths {
		if _, stillExists := newByPath[e.Path]; !stillExists {
			d.Deleted = append(d.Deleted, e.Path)
		}
	}

	sort.Strings(d.Created)
	sort.Strings(d.Modified)
	sort.Strings(d.Deleted)
	sort.Strings(d.Unchanged)
	return d
}

// PersistDiff JSON-serializes diff and writes it as a content-addressed
// blob via store, returning its digest, but ONLY when diff has at least
// one change (created/modified/deleted). A diff with no changes has
// nothing evidentiary to persist, matching data-model.md's nullable
// Snapshot.diff_blob_digest.
func PersistDiff(store *storage.BlobStore, diff Diff) (*string, error) {
	if store == nil || !diff.HasChanges() {
		return nil, nil
	}

	payload, err := json.Marshal(diff)
	if err != nil {
		return nil, err
	}
	digest, err := store.Write(payload, DiffBlobMediaType)
	if err != nil {
		return nil, err
	}
	return &digest, nil
}
