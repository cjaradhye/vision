package pty

import (
	"io"
	"sync"

	"vision/internal/recorder"
)

// forwardBufferSize bounds each single Read/Write cycle. It is large enough
// to avoid excessive syscall overhead but small enough to keep forwarding
// latency (and per-chunk transcript granularity) low.
const forwardBufferSize = 32 * 1024

// Forward performs bidirectional copying between the local terminal (in,
// out) and the PTY master (ptyFile) until both directions finish, and
// captures every byte crossing either direction into transcript.
//
// The two directions run concurrently on their own goroutines. Forward
// returns once BOTH have finished; callers that want to return as soon as
// the child's output stream ends (without waiting for stdin, which may
// never reach EOF from a live terminal) should use ForwardAsync instead
// and only wait on the returned output-done channel.
//
// Recording is fully decoupled from forwarding: safeRecord captures a
// byte-exact copy of each chunk before it is written onward, and never
// panics or blocks the write. A bug or slow path in transcript capture can
// therefore never corrupt or stall the terminal passthrough itself
// (Safe Failure, Capture Fidelity).
func Forward(ptyFile io.ReadWriter, in io.Reader, out io.Writer, transcript *recorder.Transcript) {
	inputDone, outputDone := ForwardAsync(ptyFile, in, out, transcript)
	<-inputDone
	<-outputDone
}

// ForwardAsync starts both forwarding directions in background goroutines
// and returns immediately with two channels that close when the
// corresponding direction finishes (source reached EOF or errored).
//
// The input direction (in -> ptyFile) commonly never finishes on its own
// when in is a live terminal (stdin has no EOF until the terminal itself
// closes); callers driving a child process to completion should wait on
// outputDone (which finishes once the child exits and the PTY master is
// closed) and are not required to wait on inputDone.
func ForwardAsync(ptyFile io.ReadWriter, in io.Reader, out io.Writer, transcript *recorder.Transcript) (inputDone, outputDone <-chan struct{}) {
	inCh := make(chan struct{})
	outCh := make(chan struct{})

	go func() {
		defer close(inCh)
		forwardOne(in, ptyFile, recorder.DirectionInput, transcript)
	}()
	go func() {
		defer close(outCh)
		forwardOne(ptyFile, out, recorder.DirectionOutput, transcript)
	}()

	return inCh, outCh
}

// forwardOne copies src -> dst one buffer at a time, recording each
// non-empty chunk under direction before writing it onward. It returns
// once src.Read returns a non-nil error (EOF or otherwise) or dst.Write
// fails.
func forwardOne(src io.Reader, dst io.Writer, direction recorder.Direction, transcript *recorder.Transcript) {
	buf := make([]byte, forwardBufferSize)
	for {
		n, readErr := src.Read(buf)
		if n > 0 {
			chunk := buf[:n]
			safeRecord(transcript, direction, chunk)
			if _, writeErr := dst.Write(chunk); writeErr != nil {
				return
			}
		}
		if readErr != nil {
			return
		}
	}
}

// safeRecord records chunk into transcript, recovering from any panic so
// a defect in the recording path can never take down or stall the
// terminal-forwarding goroutine calling it.
func safeRecord(transcript *recorder.Transcript, direction recorder.Direction, chunk []byte) {
	if transcript == nil {
		return
	}
	defer func() { _ = recover() }()
	transcript.Record(direction, chunk)
}

// closeOnce lets callers close a resource (e.g. a PTY master) exactly
// once from multiple goroutines without racing on the resulting error.
type closeOnce struct {
	once sync.Once
	fn   func() error
	err  error
}

func newCloseOnce(fn func() error) *closeOnce {
	return &closeOnce{fn: fn}
}

func (c *closeOnce) Close() error {
	c.once.Do(func() { c.err = c.fn() })
	return c.err
}
