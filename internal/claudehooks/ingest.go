package claudehooks

import (
	"fmt"
	"io"

	"vision/internal/storage"
)

// HookJSONMediaType is the BlobStore media type used for a preserved raw
// Claude Code hook payload, mirroring recorder.TranscriptMediaType's
// convention and the hook contract's "hook-json" blob naming.
const HookJSONMediaType = "hook-json"

// ReadPayload reads r (typically os.Stdin) to EOF and returns exactly the
// raw bytes received, with no parsing. It is a pure "read" step: nothing
// here can determine whether the bytes are valid JSON or a documented hook
// shape, so it never fails open or closed on content, only on the read
// itself failing (e.g. stdin already closed with an I/O error).
func ReadPayload(r io.Reader) ([]byte, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("claudehooks: read hook payload from stdin: %w", err)
	}
	return raw, nil
}

// PersistPayload preserves raw as an immutable hook-json content-addressed
// blob and returns its digest. Persistence failures are returned to the
// caller (rather than swallowed here) so the caller's fail-open wrapper can
// log a diagnostic; this function itself has no opinion on whether a
// failure should block anything.
func PersistPayload(store *storage.BlobStore, raw []byte) (digest string, err error) {
	digest, err = store.Write(raw, HookJSONMediaType)
	if err != nil {
		return "", fmt.Errorf("claudehooks: persist hook payload blob: %w", err)
	}
	return digest, nil
}
