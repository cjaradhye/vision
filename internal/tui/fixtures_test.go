package tui

import (
	"time"

	"vision/internal/query"
	"vision/internal/recorder"
	"vision/internal/repository"
)

// eventFixture returns a minimal, deterministic recorder.Event for tests
// that only care about event identity and ordering, not its full field
// set.
func eventFixture(eventID string) recorder.Event {
	return recorder.Event{
		EventID:      eventID,
		RepositoryID: "repo-1",
		Timestamp:    time.Unix(0, 0).UTC(),
		Sequence:     1,
		Actor:        recorder.ActorVision,
		EventType:    recorder.EventTaskStarted,
		Status:       recorder.StatusCompleted,
	}
}

// fixtureTasks returns a small, deterministic []query.TaskSummary shared by
// model_test.go, task_view_test.go, and render_test.go.
func fixtureTasks() []query.TaskSummary {
	return []query.TaskSummary{
		{Task: repository.Task{TaskID: "task-1", Title: "Fix auth", State: repository.TaskStateStopped, StartedAt: time.Unix(0, 0).UTC(), StoppedAt: ptrTime(time.Unix(3600, 0).UTC())}, CommitCount: 1},
		{Task: repository.Task{TaskID: "task-2", Title: "Fix timeout", State: repository.TaskStateActive, StartedAt: time.Unix(10, 0).UTC()}, CommitCount: 0},
	}
}

// fixtureEvidenceSet returns a small EvidenceSet with one row of each kind
// (event, session, workspace change, commit), used by model_test.go for
// navigation-count assertions that don't depend on exact rendered text.
func fixtureEvidenceSet() *query.EvidenceSet {
	return &query.EvidenceSet{
		RepositoryID: "repo-1",
		Task:         &repository.Task{TaskID: "task-1", Title: "Fix auth"},
		Events: []query.TimelineEntry{
			{Event: eventFixture("evt-1")},
			{Event: eventFixture("evt-2")},
		},
		Sessions: []query.Session{{SessionID: "sess-1", Command: "claude"}},
		WorkspaceChanges: []query.WorkspaceChange{
			{SnapshotID: "snap-1", Path: "auth.go", ChangeType: "modified", Attribution: "human"},
		},
		Commits: []query.Commit{{LinkID: "link-1", CommitSHA: "abc123", Branch: "main"}},
	}
}

// buildFixtureEvidenceSet returns a richer, fully deterministic EvidenceSet
// covering every rendered section (task metadata, a lifecycle event, a
// structured-enrichment event with a raw blob reference, a derived
// workspace change, a session with a raw transcript reference, a linked
// commit, and an explicit limitation), for golden-string view tests
// (task_view_test.go, timeline_view_test.go, detail_view_test.go). Mirrors
// internal/render/fixtures_test.go's shape so CLI and TUI rendering tests
// exercise the same evidence.
func buildFixtureEvidenceSet() *query.EvidenceSet {
	startedAt := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	stoppedAt := time.Date(2026, 1, 1, 11, 0, 0, 0, time.UTC)

	taskID := "task_0000000000000000000001"
	sessionID := "sess_0000000000000000000001"
	hookDigest := "aaaa000000000000000000000000000000000000000000000000000000001111"
	ptyDigest := "bbbb000000000000000000000000000000000000000000000000000000002222"
	missingDigest := "cccc000000000000000000000000000000000000000000000000000000003333"

	title := "Fix authentication timeout"

	task := &repository.Task{
		TaskID:       taskID,
		RepositoryID: "repo_0000000000000000000001",
		Title:        title,
		State:        repository.TaskStateStopped,
		StartedAt:    startedAt,
		StoppedAt:    &stoppedAt,
	}

	events := []query.TimelineEntry{
		{
			Event: recorder.Event{
				EventID:      "evt_0000000000000000000001",
				RepositoryID: task.RepositoryID,
				TaskID:       &taskID,
				Timestamp:    startedAt,
				Sequence:     1,
				Actor:        recorder.ActorVision,
				EventType:    recorder.EventTaskStarted,
				Status:       recorder.StatusCompleted,
				Payload:      map[string]any{"title": title},
			},
			TaskTitle: &title,
		},
		{
			Event: recorder.Event{
				EventID:      "evt_0000000000000000000002",
				RepositoryID: task.RepositoryID,
				TaskID:       &taskID,
				SessionID:    &sessionID,
				Timestamp:    startedAt.Add(time.Minute),
				Sequence:     2,
				Actor:        recorder.ActorClaude,
				EventType:    recorder.EventToolPostUse,
				Status:       recorder.StatusCompleted,
				Payload:      map[string]any{"tool_name": "Edit"},
				BlobDigest:   &hookDigest,
			},
			TaskTitle: &title,
		},
	}

	exitCode := 0
	sessions := []query.Session{
		{
			SessionID:     sessionID,
			TaskID:        &taskID,
			Command:       "claude",
			StartedAt:     startedAt.Add(time.Minute),
			EndedAt:       ptrTime(startedAt.Add(2 * time.Minute)),
			ExitCode:      &exitCode,
			PTYBlobDigest: &ptyDigest,
		},
	}

	changes := []query.WorkspaceChange{
		{
			SnapshotID:  "wsnap_0000000000000000000001",
			TaskID:      &taskID,
			SessionID:   &sessionID,
			CapturedAt:  startedAt.Add(2 * time.Minute),
			Path:        "auth.go",
			ChangeType:  "modified",
			Attribution: "session-associated",
		},
	}

	commits := []query.Commit{
		{
			LinkID:       "clink_0000000000000000000001",
			RepositoryID: task.RepositoryID,
			TaskID:       &taskID,
			CommitSHA:    "deadbeef00000000000000000000000000000000",
			Branch:       "main",
			CommittedAt:  startedAt.Add(3 * time.Minute),
			LinkedAt:     startedAt.Add(3 * time.Minute),
		},
	}

	limitations := []query.Limitation{
		{
			Kind:    query.LimitationMissingBlob,
			Detail:  "event evt_0000000000000000000005: no blob persisted for digest " + missingDigest,
			EventID: ptrString("evt_0000000000000000000005"),
			Digest:  &missingDigest,
		},
	}

	return &query.EvidenceSet{
		RepositoryID:     task.RepositoryID,
		Task:             task,
		Events:           events,
		Sessions:         sessions,
		WorkspaceChanges: changes,
		Commits:          commits,
		Limitations:      limitations,
	}
}

func ptrTime(t time.Time) *time.Time { return &t }
func ptrString(s string) *string     { return &s }
