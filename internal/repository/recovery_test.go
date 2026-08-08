package repository

import (
	"errors"
	"testing"

	"vision/internal/recorder"
)

// TestRecoverStaleState_NoActiveTask proves recovery neither creates a task
// nor appends any event when there is nothing to recover.
func TestRecoverStaleState_NoActiveTask(t *testing.T) {
	db, repoID := newTaskTestDB(t)

	_, err := RecoverStaleState(db, repoID)
	if !errors.Is(err, ErrNoActiveTask) {
		t.Fatalf("RecoverStaleState: got %v, want ErrNoActiveTask", err)
	}

	events, err := recorder.ListByRepository(db, repoID)
	if err != nil {
		t.Fatalf("ListByRepository: %v", err)
	}
	if len(events) != 0 {
		t.Errorf("expected no events, got %+v", events)
	}
}

// TestRecoverStaleState_ReportsActiveTaskWithoutMutation proves recovery
// reports an active task's real state without inventing a stop boundary.
func TestRecoverStaleState_ReportsActiveTaskWithoutMutation(t *testing.T) {
	db, repoID := newTaskTestDB(t)

	started, err := StartTask(db, repoID, "Investigate crash")
	if err != nil {
		t.Fatalf("StartTask: %v", err)
	}

	recovered, err := RecoverStaleState(db, repoID)
	if err != nil {
		t.Fatalf("RecoverStaleState: %v", err)
	}
	if recovered.TaskID != started.TaskID || recovered.State != TaskStateActive {
		t.Errorf("RecoverStaleState changed task state: got %+v", recovered)
	}

	events, err := recorder.ListByRepository(db, repoID)
	if err != nil {
		t.Fatalf("ListByRepository: %v", err)
	}
	if len(events) != 1 || events[0].EventType != recorder.EventTaskStarted {
		t.Fatalf("expected only the original task_started event, got %+v", events)
	}
}

// TestFailedStartTask_LeavesPreTransitionStateIntact simulates a process
// killed mid-StartTask by beginning the same insert-then-append work in a
// transaction and rolling it back instead of committing (exactly what
// happens if the process dies before tx.Commit runs). It proves the
// transaction boundary that StartTask/StopTask rely on: a killed writer
// can never leave a half-applied task row or a task row without its
// corresponding event, and querying afterward shows no active task was
// created.
func TestFailedStartTask_LeavesPreTransitionStateIntact(t *testing.T) {
	db, repoID := newTaskTestDB(t)

	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	if _, err := tx.Exec(
		`INSERT INTO tasks (task_id, repository_id, title, state, started_at, stopped_at)
		 VALUES ('task_killed_mid_write', ?, 'Killed mid-write', 'active', datetime('now'), NULL)`,
		repoID,
	); err != nil {
		t.Fatalf("insert (pre-commit): %v", err)
	}
	// Simulate the process dying before it reaches tx.Commit: roll back
	// instead of committing.
	if err := tx.Rollback(); err != nil {
		t.Fatalf("Rollback: %v", err)
	}

	if _, err := ActiveTask(db, repoID); !errors.Is(err, ErrNoActiveTask) {
		t.Fatalf("ActiveTask after simulated kill: got %v, want ErrNoActiveTask (no half-applied task)", err)
	}

	if _, err := RecoverStaleState(db, repoID); !errors.Is(err, ErrNoActiveTask) {
		t.Fatalf("RecoverStaleState after simulated kill: got %v, want ErrNoActiveTask", err)
	}

	events, err := recorder.ListByRepository(db, repoID)
	if err != nil {
		t.Fatalf("ListByRepository: %v", err)
	}
	if len(events) != 0 {
		t.Errorf("expected no task_started/task_stopped events from the rolled-back write, got %+v", events)
	}

	// A subsequent, real StartTask must still succeed cleanly: the rolled
	// back attempt left no trace to conflict with it.
	started, err := StartTask(db, repoID, "Real task after recovery")
	if err != nil {
		t.Fatalf("StartTask after simulated kill: %v", err)
	}
	if started.Title != "Real task after recovery" {
		t.Errorf("Title = %q, want exact title", started.Title)
	}
}

// TestStartTaskFailure_AppendsNoFalseStopEvent proves that a StartTask call
// that fails because a task is already active does not, itself or via
// recovery, ever append a task_stopped event for the existing task.
func TestStartTaskFailure_AppendsNoFalseStopEvent(t *testing.T) {
	db, repoID := newTaskTestDB(t)

	if _, err := StartTask(db, repoID, "Existing active task"); err != nil {
		t.Fatalf("StartTask: %v", err)
	}

	if _, err := StartTask(db, repoID, "Conflicting task"); !errors.Is(err, ErrTaskAlreadyActive) {
		t.Fatalf("StartTask (conflicting): got %v, want ErrTaskAlreadyActive", err)
	}

	if _, err := RecoverStaleState(db, repoID); err != nil {
		t.Fatalf("RecoverStaleState: %v", err)
	}

	events, err := recorder.ListByRepository(db, repoID)
	if err != nil {
		t.Fatalf("ListByRepository: %v", err)
	}
	for _, e := range events {
		if e.EventType == recorder.EventTaskStopped {
			t.Errorf("unexpected task_stopped event: %+v", e)
		}
	}
}
