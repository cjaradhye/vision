package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func newTestBlobStore(t *testing.T) *BlobStore {
	t.Helper()
	dir := t.TempDir()
	db, err := Open(filepath.Join(dir, "vision.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := Migrate(db); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	return NewBlobStore(filepath.Join(dir, "blobs"), db)
}

func TestBlobStore_WriteAndRead(t *testing.T) {
	store := newTestBlobStore(t)

	content := []byte("hello, vision")
	digest, err := store.Write(content, "pty-transcript")
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if digest != Digest(content) {
		t.Errorf("digest = %q, want %q", digest, Digest(content))
	}

	got, err := store.Read(digest)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if string(got) != string(content) {
		t.Errorf("Read returned %q, want %q", got, content)
	}

	meta, err := store.Stat(digest)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if meta.MediaType != "pty-transcript" {
		t.Errorf("MediaType = %q, want pty-transcript", meta.MediaType)
	}
	if meta.ByteCount != int64(len(content)) {
		t.Errorf("ByteCount = %d, want %d", meta.ByteCount, len(content))
	}
}

func TestBlobStore_IdenticalContentReusesDigest(t *testing.T) {
	store := newTestBlobStore(t)
	content := []byte("duplicate content")

	digest1, err := store.Write(content, "hook-json")
	if err != nil {
		t.Fatalf("first Write: %v", err)
	}
	digest2, err := store.Write(content, "hook-json")
	if err != nil {
		t.Fatalf("second Write: %v", err)
	}
	if digest1 != digest2 {
		t.Errorf("digests differ: %q vs %q", digest1, digest2)
	}

	// Only one metadata row should exist for this digest.
	var count int
	if err := store.db.QueryRow(`SELECT COUNT(*) FROM blobs WHERE digest = ?`, digest1).Scan(&count); err != nil {
		t.Fatalf("count blobs: %v", err)
	}
	if count != 1 {
		t.Errorf("blobs row count = %d, want 1", count)
	}

	got, err := store.Read(digest1)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if string(got) != string(content) {
		t.Errorf("content changed after re-write: got %q, want %q", got, content)
	}
}

func TestBlobStore_ReadMissingDigest(t *testing.T) {
	store := newTestBlobStore(t)
	_, err := store.Read("does-not-exist")
	if err != ErrBlobNotFound {
		t.Errorf("Read = %v, want ErrBlobNotFound", err)
	}
}

func TestBlobStore_AtomicWriteLeavesNoTempFiles(t *testing.T) {
	store := newTestBlobStore(t)
	if _, err := store.Write([]byte("atomic"), "hook-json"); err != nil {
		t.Fatalf("Write: %v", err)
	}

	entries, err := os.ReadDir(store.root)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	for _, e := range entries {
		if len(e.Name()) >= 5 && e.Name()[:5] == ".tmp-" {
			t.Errorf("leftover temp file: %s", e.Name())
		}
	}
}
