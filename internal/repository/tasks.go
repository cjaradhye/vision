package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"vision/internal/recorder"
	"vision/internal/storage"
)

// TaskState is the lifecycle state of a Task, per data-model.md.
type TaskState string

const (
	TaskStateActive  TaskState = "active"
	TaskStateStopped TaskState = "stopped"
)

// Task represents an explicit developer debugging boundary. StoppedAt is
// nil while the task is active.
type Task struct {
	TaskID       string
	RepositoryID string
	Title        string
	State        TaskState
	StartedAt    time.Time
	StoppedAt    *time.Time
}

// ErrTaskAlreadyActive is returned by StartTask when the repository already
// has an active task. The existing active task is left completely
// untouched.
var ErrTaskAlreadyActive = errors.New("repository: a task is already active for this repository")

// ErrNoActiveTask is returned by StopTask (and available for callers of
// ActiveTask) when the repository has no active task. No task_stopped event
// is appended and no false stop boundary is created.
var ErrNoActiveTask = errors.New("repository: no active task for this repository")

// StartTask creates a new active task with the given title and appends a
// task_started event, inside one transaction. If the repository already
// has an active task, it fails with ErrTaskAlreadyActive and leaves the
// existing active task (and its events) completely unmodified: the unique
// partial index on tasks(repository_id) WHERE state = 'active' guarantees
// this atomically even under concurrent callers, and the failed insert
// causes the whole transaction to roll back.
func StartTask(db *sql.DB, repositoryID, title string) (*Task, error) {
	if repositoryID == "" {
		return nil, fmt.Errorf("repository: start task: repositoryID is required")
	}
	if title == "" {
		return nil, fmt.Errorf("repository: start task: title is required")
	}

	tx, err := db.Begin()
	if err != nil {
		return nil, fmt.Errorf("repository: start task: begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Check explicitly first so we can return the clear ErrTaskAlreadyActive
	// error rather than a raw constraint-violation error; the unique index
	// remains the source of truth against races.
	if _, err := activeTaskTx(tx, repositoryID); err == nil {
		return nil, ErrTaskAlreadyActive
	} else if !errors.Is(err, ErrNoActiveTask) {
		return nil, err
	}

	taskID := storage.NewID("task")
	startedAt := time.Now().UTC()

	_, err = tx.Exec(
		`INSERT INTO tasks (task_id, repository_id, title, state, started_at, stopped_at)
		 VALUES (?, ?, ?, ?, ?, NULL)`,
		taskID, repositoryID, title, string(TaskStateActive), startedAt.Format(time.RFC3339Nano),
	)
	if err != nil {
		return nil, fmt.Errorf("repository: start task: %w", ErrTaskAlreadyActive)
	}

	if _, err := recorder.AppendTx(tx, recorder.AppendParams{
		RepositoryID: repositoryID,
		TaskID:       &taskID,
		Actor:        recorder.ActorVision,
		EventType:    recorder.EventTaskStarted,
		Status:       recorder.StatusCompleted,
		Payload:      map[string]any{"title": title},
	}); err != nil {
		return nil, fmt.Errorf("repository: start task: append task_started event: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("repository: start task: commit: %w", err)
	}

	return &Task{
		TaskID:       taskID,
		RepositoryID: repositoryID,
		Title:        title,
		State:        TaskStateActive,
		StartedAt:    startedAt,
	}, nil
}

// ActiveTask returns the currently active task for repositoryID, or
// ErrNoActiveTask if none exists.
func ActiveTask(db *sql.DB, repositoryID string) (*Task, error) {
	row := db.QueryRow(
		`SELECT task_id, repository_id, title, state, started_at, stopped_at
		 FROM tasks WHERE repository_id = ? AND state = 'active'`,
		repositoryID,
	)
	return scanTask(row)
}

// activeTaskTx is the transaction-scoped equivalent of ActiveTask, used
// internally so StartTask/StopTask observe a consistent view within their
// own transaction.
func activeTaskTx(tx *sql.Tx, repositoryID string) (*Task, error) {
	row := tx.QueryRow(
		`SELECT task_id, repository_id, title, state, started_at, stopped_at
		 FROM tasks WHERE repository_id = ? AND state = 'active'`,
		repositoryID,
	)
	return scanTask(row)
}

// StopTask stops the active task for repositoryID and appends a
// task_stopped event, inside one transaction. If there is no active task,
// it fails with ErrNoActiveTask and neither modifies the tasks table nor
// appends any event, so repeated calls after a task is already stopped
// fail the same way every time without creating a duplicate event.
func StopTask(db *sql.DB, repositoryID string) (*Task, error) {
	if repositoryID == "" {
		return nil, fmt.Errorf("repository: stop task: repositoryID is required")
	}

	tx, err := db.Begin()
	if err != nil {
		return nil, fmt.Errorf("repository: stop task: begin transaction: %w", err)
	}
	defer tx.Rollback()

	active, err := activeTaskTx(tx, repositoryID)
	if err != nil {
		if errors.Is(err, ErrNoActiveTask) {
			return nil, ErrNoActiveTask
		}
		return nil, fmt.Errorf("repository: stop task: %w", err)
	}

	stoppedAt := time.Now().UTC()
	_, err = tx.Exec(
		`UPDATE tasks SET state = ?, stopped_at = ? WHERE task_id = ?`,
		string(TaskStateStopped), stoppedAt.Format(time.RFC3339Nano), active.TaskID,
	)
	if err != nil {
		return nil, fmt.Errorf("repository: stop task: update task: %w", err)
	}

	if _, err := recorder.AppendTx(tx, recorder.AppendParams{
		RepositoryID: repositoryID,
		TaskID:       &active.TaskID,
		Actor:        recorder.ActorVision,
		EventType:    recorder.EventTaskStopped,
		Status:       recorder.StatusCompleted,
		Payload:      map[string]any{"title": active.Title},
	}); err != nil {
		return nil, fmt.Errorf("repository: stop task: append task_stopped event: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("repository: stop task: commit: %w", err)
	}

	active.State = TaskStateStopped
	active.StoppedAt = &stoppedAt
	return active, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanTask(row rowScanner) (*Task, error) {
	var (
		t         Task
		state     string
		startedAt string
		stoppedAt sql.NullString
	)
	err := row.Scan(&t.TaskID, &t.RepositoryID, &t.Title, &state, &startedAt, &stoppedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNoActiveTask
		}
		return nil, fmt.Errorf("repository: scan task: %w", err)
	}

	t.State = TaskState(state)
	started, err := time.Parse(time.RFC3339Nano, startedAt)
	if err != nil {
		return nil, fmt.Errorf("repository: parse task started_at %q: %w", startedAt, err)
	}
	t.StartedAt = started

	if stoppedAt.Valid {
		stopped, err := time.Parse(time.RFC3339Nano, stoppedAt.String)
		if err != nil {
			return nil, fmt.Errorf("repository: parse task stopped_at %q: %w", stoppedAt.String, err)
		}
		t.StoppedAt = &stopped
	}

	return &t, nil
}
