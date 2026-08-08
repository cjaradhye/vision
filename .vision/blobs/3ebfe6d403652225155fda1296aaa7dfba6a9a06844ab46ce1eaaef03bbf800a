// Package workspace observes and records workspace filesystem state as
// evidence: point-in-time snapshots, path-level diffs, and evidence-based
// attribution. It never infers or asserts human/AI authorship of file
// contents (see the constitution's Evidence Over Inference principle).
package workspace

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"
)

// PathEntry is one file observed in a workspace snapshot: its path
// relative to the repository root (forward-slash separated, so digests and
// tree digests are stable across platforms) and the SHA-256 content digest
// of its current contents.
type PathEntry struct {
	Path   string
	Digest string
}

// Snapshot is a deterministic point-in-time enumeration of workspace file
// contents. Paths is always sorted ascending by Path so two Snapshots
// built from the same (path, digest) pairs are byte-for-byte comparable.
type Snapshot struct {
	Paths      []PathEntry
	TreeDigest string
}

// NewSnapshot builds a Snapshot from entries, sorting them by path and
// computing the deterministic tree digest over the sorted listing.
func NewSnapshot(entries []PathEntry) Snapshot {
	sorted := make([]PathEntry, len(entries))
	copy(sorted, entries)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Path < sorted[j].Path })
	return Snapshot{Paths: sorted, TreeDigest: ComputeTreeDigest(sorted)}
}

// ComputeTreeDigest returns the deterministic SHA-256 digest over a sorted,
// newline-joined "path:digest" listing of entries. Two sets of entries with
// the same (path, digest) pairs always produce the same tree digest,
// regardless of the order entries were supplied in.
func ComputeTreeDigest(entries []PathEntry) string {
	sorted := make([]PathEntry, len(entries))
	copy(sorted, entries)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Path < sorted[j].Path })

	var b strings.Builder
	for i, e := range sorted {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(e.Path)
		b.WriteByte(':')
		b.WriteString(e.Digest)
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}

// Diff is the set of path-level differences between two Snapshots. Every
// path present in the newer snapshot appears in exactly one of Created,
// Modified, or Unchanged; every path only present in the older snapshot
// appears in Deleted. All four lists are sorted ascending for determinism.
type Diff struct {
	Created   []string `json:"created"`
	Modified  []string `json:"modified"`
	Deleted   []string `json:"deleted"`
	Unchanged []string `json:"unchanged"`
}

// HasChanges reports whether Diff contains any created, modified, or
// deleted paths. Unchanged paths alone are not a change worth persisting a
// diff blob for.
func (d Diff) HasChanges() bool {
	return len(d.Created) > 0 || len(d.Modified) > 0 || len(d.Deleted) > 0
}

// Attribution labels a file change per the constitution's Evidence Over
// Inference principle: Vision never guesses human/AI authorship and never
// assigns a confidence percentage. There are EXACTLY two possible values.
type Attribution string

const (
	// AttributionSessionAssociated marks a change observed while there was
	// an observable session correlation (see internal/workspace/attribution.go).
	AttributionSessionAssociated Attribution = "session-associated"
	// AttributionUnattributed marks a change with no observable session
	// correlation. This is the safe default whenever evidence is
	// insufficient to say more.
	AttributionUnattributed Attribution = "unattributed"
)
