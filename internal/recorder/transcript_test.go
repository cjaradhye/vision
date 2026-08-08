package recorder

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"vision/internal/storage"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := storage.Open(filepath.Join(t.TempDir(), "vision.db"))
	if err != nil {
		t.Fatalf("storage.Open: %v", err)
	}
	if err := storage.Migrate(db); err != nil {
		t.Fatalf("storage.Migrate: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestFinalizeTranscriptRoundTrip(t *testing.T) {
	db := openTestDB(t)
	blobRoot := filepath.Join(t.TempDir(), "blobs")
	store := storage.NewBlobStore(blobRoot, db)

	transcript := NewTranscript()
	transcript.Record(DirectionOutput, []byte("hello "))
	transcript.Record(DirectionInput, []byte("world"))

	digest, err := FinalizeTranscript(store, transcript)
	if err != nil {
		t.Fatalf("FinalizeTranscript: %v", err)
	}
	if digest == nil || *digest == "" {
		t.Fatalf("FinalizeTranscript returned nil/empty digest")
	}

	got, err := store.Read(*digest)
	if err != nil {
		t.Fatalf("store.Read: %v", err)
	}
	want := "hello world"
	if string(got) != want {
		t.Fatalf("read back %q, want %q", got, want)
	}

	meta, err := store.Stat(*digest)
	if err != nil {
		t.Fatalf("store.Stat: %v", err)
	}
	if meta.MediaType != TranscriptMediaType {
		t.Fatalf("MediaType = %q, want %q", meta.MediaType, TranscriptMediaType)
	}
}

func TestFinalizeTranscriptNilInputs(t *testing.T) {
	if digest, err := FinalizeTranscript(nil, NewTranscript()); digest != nil || err != nil {
		t.Fatalf("FinalizeTranscript(nil store, ...) = (%v, %v), want (nil, nil)", digest, err)
	}
	db := openTestDB(t)
	store := storage.NewBlobStore(filepath.Join(t.TempDir(), "blobs"), db)
	if digest, err := FinalizeTranscript(store, nil); digest != nil || err != nil {
		t.Fatalf("FinalizeTranscript(..., nil transcript) = (%v, %v), want (nil, nil)", digest, err)
	}
}

// TestFinalizeTranscriptStorageFailureIsIsolated proves the fail-open
// contract: when the underlying blob store cannot persist anything (here,
// its root is nested under a path component that is a regular file, so
// os.MkdirAll can never succeed), FinalizeTranscriptFailOpen must not
// panic, must not return an error to the caller, and must simply report a
// nil digest. This is the same isolation `vision run` depends on so a
// recorder/persistence failure never blocks or changes the wrapped
// command's result (Safe Failure).
func TestFinalizeTranscriptStorageFailureIsIsolated(t *testing.T) {
	db := openTestDB(t)

	blockingFile := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(blockingFile, []byte("x"), 0o644); err != nil {
		t.Fatalf("write blocking file: %v", err)
	}
	brokenRoot := filepath.Join(blockingFile, "blobs") // a file, not a dir, blocks MkdirAll
	store := storage.NewBlobStore(brokenRoot, db)

	transcript := NewTranscript()
	transcript.Record(DirectionOutput, []byte("this must not be lost or panic"))

	// Direct call: the caller that wants the underlying error can still
	// see it.
	if digest, err := FinalizeTranscript(store, transcript); err == nil || digest != nil {
		t.Fatalf("FinalizeTranscript against a broken store = (%v, %v), want (nil, non-nil error)", digest, err)
	}

	// Fail-open wrapper: no error escapes, no panic, digest is nil.
	diag := NewDiagnostics(filepath.Join(t.TempDir(), "diagnostics.log"))
	digest := FinalizeTranscriptFailOpen(diag, store, transcript)
	if digest != nil {
		t.Fatalf("FinalizeTranscriptFailOpen = %v, want nil on storage failure", *digest)
	}
}
