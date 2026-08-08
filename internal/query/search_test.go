package query

import (
	"testing"

	"vision/internal/git"
	"vision/internal/recorder"
)

func TestSearchMatchesPayloadText(t *testing.T) {
	store := newTestStore(t)
	db := store.DB
	repoID := store.RepositoryID

	appendEvent(t, db, recorder.AppendParams{
		RepositoryID: repoID, Actor: recorder.ActorClaude, EventType: recorder.EventToolPostUse,
		Status: recorder.StatusCompleted, Payload: map[string]any{"tool_name": "Edit", "note": "fixed the auth timeout"},
	})
	appendEvent(t, db, recorder.AppendParams{
		RepositoryID: repoID, Actor: recorder.ActorClaude, EventType: recorder.EventToolPostUse,
		Status: recorder.StatusCompleted, Payload: map[string]any{"tool_name": "Read", "note": "unrelated"},
	})

	entries, err := Search(db, repoID, "auth timeout")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 match, got %d", len(entries))
	}
}

func TestSearchIsCaseInsensitive(t *testing.T) {
	store := newTestStore(t)
	db := store.DB
	repoID := store.RepositoryID

	appendEvent(t, db, recorder.AppendParams{
		RepositoryID: repoID, Actor: recorder.ActorVision, EventType: recorder.EventTaskStarted,
		Status: recorder.StatusCompleted, Payload: map[string]any{"title": "Fix Authentication Timeout"},
	})

	entries, err := Search(db, repoID, "AUTHENTICATION")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 case-insensitive match, got %d", len(entries))
	}
}

func TestSearchByExactEventID(t *testing.T) {
	store := newTestStore(t)
	db := store.DB
	repoID := store.RepositoryID

	event := appendEvent(t, db, recorder.AppendParams{
		RepositoryID: repoID, Actor: recorder.ActorVision, EventType: recorder.EventTaskStarted,
		Status: recorder.StatusCompleted,
	})

	entries, err := Search(db, repoID, event.EventID)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(entries) != 1 || entries[0].Event.EventID != event.EventID {
		t.Fatalf("expected exact event_id match, got %v", entries)
	}
}

func TestSearchByExactTaskID(t *testing.T) {
	store := newTestStore(t)
	db := store.DB
	repoID := store.RepositoryID

	task := startTask(t, db, repoID, "search target task")

	entries, err := Search(db, repoID, task.TaskID)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("expected at least the task_started event to match by task_id")
	}
	for _, e := range entries {
		if e.Event.TaskID == nil || *e.Event.TaskID != task.TaskID {
			t.Fatalf("expected every match to belong to task %s, got %v", task.TaskID, e.Event.TaskID)
		}
	}
}

func TestSearchByCommitSHAFindsAssociatedTaskEvents(t *testing.T) {
	store := newTestStore(t)
	db := store.DB
	repoID := store.RepositoryID
	repoRoot := store.Config.RepoRoot

	task := startTask(t, db, repoID, "commit search task")
	runGit(t, repoRoot, "commit", "--allow-empty", "-q", "-m", "searchable commit")
	if err := git.LinkCommit(db, repoID, repoRoot); err != nil {
		t.Fatalf("LinkCommit: %v", err)
	}

	sha := runGitOutput(t, repoRoot, "rev-parse", "HEAD")

	entries, err := Search(db, repoID, sha)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	found := false
	for _, e := range entries {
		if e.Event.TaskID != nil && *e.Event.TaskID == task.TaskID {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected search by commit SHA to surface the associated task's events, got %v", entries)
	}
}

func runGitOutput(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out := runGit(t, dir, args...)
	// runGit trims nothing; commit sha output ends in a newline.
	for len(out) > 0 && (out[len(out)-1] == '\n' || out[len(out)-1] == '\r') {
		out = out[:len(out)-1]
	}
	return out
}

func TestSearchOrdersDeterministically(t *testing.T) {
	store := newTestStore(t)
	db := store.DB
	repoID := store.RepositoryID

	for i := 0; i < 3; i++ {
		appendEvent(t, db, recorder.AppendParams{
			RepositoryID: repoID, Actor: recorder.ActorVision, EventType: "match_me",
			Status: recorder.StatusObserved,
		})
	}

	entries, err := Search(db, repoID, "match_me")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(entries) != 3 {
		t.Fatalf("expected 3 matches, got %d", len(entries))
	}
	for i := 1; i < len(entries); i++ {
		if entries[i].Event.Sequence <= entries[i-1].Event.Sequence {
			t.Fatalf("expected strictly increasing sequence order, got %d then %d", entries[i-1].Event.Sequence, entries[i].Event.Sequence)
		}
	}
}
