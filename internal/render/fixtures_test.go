package render

import (
	"time"

	"vision/internal/query"
	"vision/internal/recorder"
	"vision/internal/repository"
)

// buildFixtureEvidenceSet returns a small, fully deterministic EvidenceSet
// covering every rendered section (task metadata, a lifecycle event, a
// structured-enrichment event with a raw blob reference, a derived
// workspace change, a session with a raw transcript reference, a linked
// commit, and an explicit limitation) so CLI/JSON/Markdown golden tests can
// all exercise the same shape without depending on a real database.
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
		{
			Event: recorder.Event{
				EventID:      "evt_0000000000000000000003",
				RepositoryID: task.RepositoryID,
				TaskID:       &taskID,
				SessionID:    &sessionID,
				Timestamp:    startedAt.Add(2 * time.Minute),
				Sequence:     3,
				Actor:        recorder.ActorVision,
				EventType:    recorder.EventFileChange,
				Status:       recorder.StatusObserved,
				Payload:      map[string]any{"path": "auth.go", "change_type": "modified"},
			},
			TaskTitle: &title,
		},
		{
			Event: recorder.Event{
				EventID:      "evt_0000000000000000000004",
				RepositoryID: task.RepositoryID,
				TaskID:       &taskID,
				Timestamp:    startedAt.Add(3 * time.Minute),
				Sequence:     4,
				Actor:        recorder.ActorVision,
				EventType:    recorder.EventCommitCreated,
				Status:       recorder.StatusObserved,
				Payload:      map[string]any{"commit_sha": "deadbeef00000000000000000000000000000000"},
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
