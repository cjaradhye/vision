package storage

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// ErrBlobNotFound is returned by BlobStore.Read when no blob with the
// requested digest has been persisted.
var ErrBlobNotFound = errors.New("storage: blob not found")

// BlobStore is a content-addressed store for immutable raw payloads (PTY
// transcripts, original hook JSON, workspace diffs). Content is addressed
// by its lowercase hex SHA-256 digest and stored flat under root, one file
// per digest: root/<digest>. Metadata (media type, byte count, creation
// time, path) is tracked in the blobs table so the SQLite store and blob
// files stay consistent.
type BlobStore struct {
	root string
	db   *sql.DB
}

// NewBlobStore returns a BlobStore rooted at the given directory. The
// directory must already exist; see Initialize.
func NewBlobStore(root string, db *sql.DB) *BlobStore {
	return &BlobStore{root: root, db: db}
}

// Digest returns the lowercase hex SHA-256 digest of content, without
// writing anything. It is the same digest Write would assign.
func Digest(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

// Path returns the on-disk path for the given digest, whether or not a
// blob with that digest has actually been written yet.
func (s *BlobStore) Path(digest string) string {
	return filepath.Join(s.root, digest)
}

// Write persists content as an immutable, content-addressed blob and
// records its metadata. It returns the content's digest.
//
// Re-writing identical content is idempotent: it reuses the existing
// digest, does not rewrite the file, and does not duplicate the metadata
// row. The file is written atomically (temp file + rename) so a crash or
// concurrent read never observes a partially written blob.
func (s *BlobStore) Write(content []byte, mediaType string) (digest string, err error) {
	digest = Digest(content)
	path := s.Path(digest)

	if _, statErr := os.Stat(path); statErr == nil {
		// Content already persisted; ensure metadata exists (e.g. if a
		// previous metadata insert failed after the file was written) and
		// return the existing digest without touching the file.
		if err := s.ensureMetadata(digest, mediaType, int64(len(content))); err != nil {
			return "", err
		}
		return digest, nil
	} else if !os.IsNotExist(statErr) {
		return "", fmt.Errorf("storage: stat blob %s: %w", digest, statErr)
	}

	if err := os.MkdirAll(s.root, 0o755); err != nil {
		return "", fmt.Errorf("storage: create blob root: %w", err)
	}

	tmp, err := os.CreateTemp(s.root, ".tmp-blob-*")
	if err != nil {
		return "", fmt.Errorf("storage: create temp blob file: %w", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath) // no-op once renamed

	if _, err := tmp.Write(content); err != nil {
		tmp.Close()
		return "", fmt.Errorf("storage: write temp blob file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return "", fmt.Errorf("storage: sync temp blob file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return "", fmt.Errorf("storage: close temp blob file: %w", err)
	}

	if err := os.Rename(tmpPath, path); err != nil {
		return "", fmt.Errorf("storage: place blob %s: %w", digest, err)
	}

	if err := s.ensureMetadata(digest, mediaType, int64(len(content))); err != nil {
		return "", err
	}
	return digest, nil
}

func (s *BlobStore) ensureMetadata(digest, mediaType string, byteCount int64) error {
	_, err := s.db.Exec(
		`INSERT INTO blobs (digest, media_type, byte_count, created_at, path)
		 VALUES (?, ?, ?, ?, ?)
		 ON CONFLICT(digest) DO NOTHING`,
		digest, mediaType, byteCount, time.Now().UTC().Format(time.RFC3339Nano), s.Path(digest),
	)
	if err != nil {
		return fmt.Errorf("storage: record blob metadata for %s: %w", digest, err)
	}
	return nil
}

// Read returns the raw content for digest. It returns ErrBlobNotFound if no
// blob with that digest has been persisted.
func (s *BlobStore) Read(digest string) ([]byte, error) {
	content, err := os.ReadFile(s.Path(digest))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrBlobNotFound
		}
		return nil, fmt.Errorf("storage: read blob %s: %w", digest, err)
	}
	return content, nil
}

// BlobMetadata describes a persisted blob's tracked metadata.
type BlobMetadata struct {
	Digest    string
	MediaType string
	ByteCount int64
	CreatedAt string
	Path      string
}

// Stat returns the tracked metadata for digest. It returns ErrBlobNotFound
// if no blob with that digest has been persisted.
func (s *BlobStore) Stat(digest string) (*BlobMetadata, error) {
	var m BlobMetadata
	err := s.db.QueryRow(
		`SELECT digest, media_type, byte_count, created_at, path FROM blobs WHERE digest = ?`, digest,
	).Scan(&m.Digest, &m.MediaType, &m.ByteCount, &m.CreatedAt, &m.Path)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrBlobNotFound
		}
		return nil, fmt.Errorf("storage: read blob metadata for %s: %w", digest, err)
	}
	return &m, nil
}
