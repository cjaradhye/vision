package workspace

import (
	"sync"
	"time"
)

// Debouncer coalesces repeated Trigger() calls arriving within delay of
// each other into exactly one fn() call after the quiet period settles
// (classic trailing-edge debounce). It is safe for concurrent use.
//
// This is intentionally the debounce PRIMITIVE only, not a full
// filesystem-notification integration. Real fs-notification libraries
// (fsnotify or similar) are not in go.mod, and Phase 6 deliberately does
// not add a new external dependency just to watch the filesystem
// continuously. Instead, Vision triggers debounced snapshots at task,
// session, and command boundaries — `vision start`, `vision stop`, and
// before/after `vision run` — by calling Trigger() at those points (see
// internal/workspace/recorder.go for the capture cycle those triggers
// schedule). That satisfies the spec's "task, session, and command
// boundaries" snapshot requirement without depending on continuous
// fs-event-driven watching or a new dependency.
type Debouncer struct {
	delay time.Duration
	fn    func()

	mu    sync.Mutex
	timer *time.Timer
}

// NewDebouncer returns a Debouncer that calls fn once, after delay has
// elapsed with no further Trigger() calls.
func NewDebouncer(delay time.Duration, fn func()) *Debouncer {
	return &Debouncer{delay: delay, fn: fn}
}

// Trigger schedules (or reschedules) fn to run after delay. Calling
// Trigger again before the timer fires resets the timer, so a burst of
// calls arriving within delay of each other produces exactly one fn()
// call, once the burst settles.
func (d *Debouncer) Trigger() {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.timer != nil {
		d.timer.Stop()
	}
	d.timer = time.AfterFunc(d.delay, d.fn)
}

// Stop cancels any pending scheduled call. It does not wait for an
// in-flight fn() invocation to finish.
func (d *Debouncer) Stop() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.timer != nil {
		d.timer.Stop()
	}
}
