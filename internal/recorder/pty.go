package recorder

import (
	"sync"
	"time"
)

// Direction distinguishes which side of a PTY session produced a captured
// chunk of raw bytes, matching the pty_input/pty_output event types from
// contracts/event-contract.md.
type Direction string

const (
	DirectionInput  Direction = EventPTYInput
	DirectionOutput Direction = EventPTYOutput
)

// Chunk is one timestamped, directional slice of raw PTY bytes observed
// during a session.
type Chunk struct {
	Direction Direction
	Timestamp time.Time
	Data      []byte
}

// Transcript accumulates every raw byte observed during one PTY session,
// in the exact order it was observed, so the full session can later be
// finalized into ONE byte-exact content-addressed blob (see
// transcript.go and data-model.md's singular Session.pty_blob_digest).
//
// Transcript is the recording side of the capture path described in
// internal/pty/stream.go: it is intentionally simple (an append-only,
// mutex-guarded slice) and Record never returns an error, so a caller on
// the terminal-forwarding hot path can call it without any risk of
// blocking or failing that path (Safe Failure).
type Transcript struct {
	mu     sync.Mutex
	chunks []Chunk
}

// NewTranscript returns an empty Transcript ready to record one session.
func NewTranscript() *Transcript {
	return &Transcript{}
}

// Record appends one chunk of observed bytes. Record copies data, so the
// caller's buffer remains safe to reuse immediately after Record returns.
// A nil Transcript is a valid no-op receiver, so callers never need to nil
// check before recording.
func (t *Transcript) Record(direction Direction, data []byte) {
	if t == nil || len(data) == 0 {
		return
	}
	cp := make([]byte, len(data))
	copy(cp, data)

	t.mu.Lock()
	t.chunks = append(t.chunks, Chunk{Direction: direction, Timestamp: time.Now().UTC(), Data: cp})
	t.mu.Unlock()
}

// Bytes returns the full transcript, interleaved in the exact order chunks
// were recorded, so it byte-exactly reconstructs what a terminal observing
// the session would have shown.
func (t *Transcript) Bytes() []byte {
	if t == nil {
		return nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()

	var total int
	for _, c := range t.chunks {
		total += len(c.Data)
	}
	out := make([]byte, 0, total)
	for _, c := range t.chunks {
		out = append(out, c.Data...)
	}
	return out
}

// Chunks returns a defensive copy of the recorded chunk metadata, for
// callers (tests, future per-chunk event emission) that need directional
// or timing detail beyond the flattened byte stream.
func (t *Transcript) Chunks() []Chunk {
	if t == nil {
		return nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]Chunk, len(t.chunks))
	copy(out, t.chunks)
	return out
}
