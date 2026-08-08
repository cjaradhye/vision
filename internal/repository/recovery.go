package repository

import (
	"database/sql"
	"errors"
	"fmt"
)

// RecoverStaleState reports the active task for repositoryID, if any,
// without ever inventing a false stop boundary or otherwise mutating task
// state.
//
// In this MVP phase there is no live PTY session yet (that arrives in
// Phase 4), so there is no external process liveness signal to check a
// task against. What "stale" would mean is a PTY-backed session whose
// owning process no longer exists. Until that signal exists,
// RecoverStaleState is a deliberate no-op/passthrough: it only reads and
// returns the current active task (or ErrNoActiveTask), the same way
// ActiveTask does. It exists as the single place later phases will extend
// with real staleness detection, so lifecycle commands never need to
// change their call sites.
//
// The safety property that matters today is upheld by StartTask and
// StopTask themselves, not by this function: both perform their table
// update and event append inside one SQL transaction, so a process killed
// at any point before that transaction commits leaves the pre-transition
// state completely intact (SQLite rolls the partial work back). A killed
// process can therefore never leave a half-applied task/event pair, and
// recovery never needs to fabricate a task_stopped event to compensate for
// one.
func RecoverStaleState(db *sql.DB, repositoryID string) (*Task, error) {
	if repositoryID == "" {
		return nil, fmt.Errorf("repository: recover stale state: repositoryID is required")
	}

	task, err := ActiveTask(db, repositoryID)
	if err != nil {
		if errors.Is(err, ErrNoActiveTask) {
			return nil, ErrNoActiveTask
		}
		return nil, fmt.Errorf("repository: recover stale state: %w", err)
	}
	return task, nil
}
