package recorder

import "vision/internal/storage"

// TranscriptMediaType is the BlobStore media type used for a finalized PTY
// session transcript, per data-model.md's Blob entity.
const TranscriptMediaType = "pty-transcript"

// FinalizeTranscript writes transcript's full byte-exact content into ONE
// content-addressed blob in store and returns its digest. There is exactly
// one blob per session, matching data-model.md's singular
// Session.pty_blob_digest field: the whole session is one raw source
// record, not one blob per read.
//
// FinalizeTranscript returns a non-nil error only so callers that want to
// observe the underlying failure directly (tests, diagnostics) can; it
// performs no fail-open behavior itself. Production callers on the safe
// failure path must use FinalizeTranscriptFailOpen instead, which never
// lets a storage failure here affect the wrapped command's result.
func FinalizeTranscript(store *storage.BlobStore, transcript *Transcript) (digest *string, err error) {
	if store == nil || transcript == nil {
		return nil, nil
	}

	d, err := store.Write(transcript.Bytes(), TranscriptMediaType)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

// FinalizeTranscriptFailOpen finalizes transcript and swallows any error,
// logging it to diag instead of returning it. It always returns without
// panicking or blocking, so a `vision run` command path can call it
// unconditionally after a PTY session ends: a nil result here means the
// raw bytes were observed but not durably persisted (recorder failure),
// never that the session or command itself failed (Safe Failure).
func FinalizeTranscriptFailOpen(diag *Diagnostics, store *storage.BlobStore, transcript *Transcript) *string {
	digest, err := FinalizeTranscript(store, transcript)
	if err != nil {
		diag.Log("finalize_transcript", err)
		return nil
	}
	return digest
}
