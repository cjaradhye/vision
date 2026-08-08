package repository

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"vision/internal/recorder"
	"vision/internal/storage"
)

// newTaskTestDB creates a fresh migrated database with one repositories row,
// returning the open db and that repository's ID.
func newTaskTestDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	dir := t.TempDir()
	db, err := storage.Open(filepath.Join(dir, "vision.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := storage.Migrate(db); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	repoID := storage.NewID("repo")
	if _, err := db.Exec(
		`INSERT INTO repositories (repository_id, root_path, git_dir, created_at, schema_version)
		 VALUES (?, ?, ?, datetime('now'), 1)`,
		repoID, dir, filepath.Join(dir, ".git"),
	); err != nil {
		t.Fatalf("insert repository: %v", err)
	}
	return db, repoID
}

func TestStartTask_WithNoActiveTask_Succeeds(t *testing.T) {
	db, repoID := newTaskTestDB(t)

	task, err := StartTask(db, repoID, "Fix authentication timeout")
	if err != nil {
		t.Fatalf("StartTask: %v", err)
	}
	if task.Title != "Fix authentication timeout" {
		t.Errorf("Title = %q, want exact title", task.Title)
	}
	if task.State != TaskStateActive {
		t.Errorf("State = %q, want active", task.State)
	}
	if task.TaskID == "" {
		t.Error("expected non-empty TaskID")
	}

	events, err := recorder.ListByRepository(db, repoID)
	if err != nil {
		t.Fatalf("ListByRepository: %v", err)
	}
	if len(events) != 1 || events[0].EventType != recorder.EventTaskStarted {
		t.Fatalf("expected exactly one task_started event, got %+v", events)
	}
	if events[0].TaskID == nil || *events[0].TaskID != task.TaskID {
		t.Errorf("event TaskID = %v, want %s", events[0].TaskID, task.TaskID)
	}
}

func TestStartTask_WhileActive_FailsAndLeavesFirstTaskUntouched(t *testing.T) {
	db, repoID := newTaskTestDB(t)

	first, err := StartTask(db, repoID, "First task")
	if err != nil {
		t.Fatalf("StartTask (first): %v", err)
	}

	_, err = StartTask(db, repoID, "Second task")
	if !errors.Is(err, ErrTaskAlreadyActive) {
		t.Fatalf("StartTask (second): got %v, want ErrTaskAlreadyActive", err)
	}

	active, err := ActiveTask(db, repoID)
	if err != nil {
		t.Fatalf("ActiveTask: %v", err)
	}
	if active.TaskID != first.TaskID || active.Title != "First task" {
		t.Errorf("active task changed: got %+v, want first task untouched", active)
	}

	events, err := recorder.ListByRepository(db, repoID)
	if err != nil {
		t.Fatalf("ListByRepository: %v", err)
	}
	if len(events) != 1 {
		t.Errorf("expected exactly one event (no event from the failed second start), got %d: %+v", len(events), events)
	}
}

func TestActiveTask_WithNoActiveTask_ReturnsErrNoActiveTask(t *testing.T) {
	db, repoID := newTaskTestDB(t)

	_, err := ActiveTask(db, repoID)
	if !errors.Is(err, ErrNoActiveTask) {
		t.Fatalf("ActiveTask: got %v, want ErrNoActiveTask", err)
	}
}

func TestStopTask_WithActiveTask_Succeeds(t *testing.T) {
	db, repoID := newTaskTestDB(t)

	started, err := StartTask(db, repoID, "Investigate flaky test")
	if err != nil {
		t.Fatalf("StartTask: %v", err)
	}

	stopped, err := StopTask(db, repoID)
	if err != nil {
		t.Fatalf("StopTask: %v", err)
	}
	if stopped.TaskID != started.TaskID {
		t.Errorf("StopTask returned a different task: got %s, want %s", stopped.TaskID, started.TaskID)
	}
	if stopped.State != TaskStateStopped {
		t.Errorf("State = %q, want stopped", stopped.State)
	}
	if stopped.StoppedAt == nil {
		t.Error("expected StoppedAt to be set")
	}

	if _, err := ActiveTask(db, repoID); !errors.Is(err, ErrNoActiveTask) {
		t.Errorf("ActiveTask after stop: got %v, want ErrNoActiveTask", err)
	}

	events, err := recorder.ListByRepository(db, repoID)
	if err != nil {
		t.Fatalf("ListByRepository: %v", err)
	}
	if len(events) != 2 || events[1].EventType != recorder.EventTaskStopped {
		t.Fatalf("expected task_started then task_stopped events, got %+v", events)
	}
}

func TestStopTask_WithNoActiveTask_FailsWithoutEvent(t *testing.T) {
	db, repoID := newTaskTestDB(t)

	_, err := StopTask(db, repoID)
	if !errors.Is(err, ErrNoActiveTask) {
		t.Fatalf("StopTask: got %v, want ErrNoActiveTask", err)
	}

	events, err := recorder.ListByRepository(db, repoID)
	if err != nil {
		t.Fatalf("ListByRepository: %v", err)
	}
	if len(events) != 0 {
		t.Errorf("expected no events from a failed stop, got %+v", events)
	}
}

func TestStopTask_Repeated_FailsCleanlyWithoutDuplicateEvent(t *testing.T) {
	db, repoID := newTaskTestDB(t)

	if _, err := StartTask(db, repoID, "One-shot task"); err != nil {
		t.Fatalf("StartTask: %v", err)
	}
	if _, err := StopTask(db, repoID); err != nil {
		t.Fatalf("StopTask (first): %v", err)
	}

	_, err := StopTask(db, repoID)
	if !errors.Is(err, ErrNoActiveTask) {
		t.Fatalf("StopTask (second): got %v, want ErrNoActiveTask", err)
	}

	events, err := recorder.ListByRepository(db, repoID)
	if err != nil {
		t.Fatalf("ListByRepository: %v", err)
	}
	stoppedCount := 0
	for _, e := range events {
		if e.EventType == recorder.EventTaskStopped {
			stoppedCount++
		}
	}
	if stoppedCount != 1 {
		t.Errorf("expected exactly one task_stopped event, got %d: %+v", stoppedCount, events)
	}
}
