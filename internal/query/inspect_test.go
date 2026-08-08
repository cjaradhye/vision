package query

import (
	"testing"

	"vision/internal/git"
	"vision/internal/recorder"
	"vision/internal/repository"
)

func TestInspectTaskReturnsFullEvidence(t *testing.T) {
	store := newTestStore(t)
	db := store.DB
	repoID := store.RepositoryID

	task := startTask(t, db, repoID, "fix bug")
	appendEvent(t, db, recorder.AppendParams{
		RepositoryID: repoID, TaskID: &task.TaskID, Actor: recorder.ActorClaude,
		EventType: recorder.EventToolPostUse, Status: recorder.StatusCompleted,
	})

	set, err := InspectTask(db, repoID, task.TaskID)
	if err != nil {
		t.Fatalf("InspectTask: %v", err)
	}
	if set.Task == nil || set.Task.TaskID != task.TaskID {
		t.Fatalf("expected resolved task %s, got %v", task.TaskID, set.Task)
	}
	// task_started (from StartTask) + the manually appended tool_post_use.
	if len(set.Events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(set.Events))
	}
}

func TestInspectTaskUnknownIDFails(t *testing.T) {
	store := newTestStore(t)
	if _, err := InspectTask(store.DB, store.RepositoryID, "task_does_not_exist"); err == nil {
		t.Fatal("expected an error for an unknown task_id")
	}
}

func TestInspectCommitResolvesHEAD(t *testing.T) {
	store := newTestStore(t)
	db := store.DB
	repoID := store.RepositoryID

	task := startTask(t, db, repoID, "ship feature")

	repoRoot := store.Config.RepoRoot
	runGit(t, repoRoot, "commit", "--allow-empty", "-q", "-m", "feature commit")

	if err := git.LinkCommit(db, repoID, repoRoot); err != nil {
		t.Fatalf("LinkCommit: %v", err)
	}

	set, err := InspectCommit(db, repoID, repoRoot, "HEAD")
	if err != nil {
		t.Fatalf("InspectCommit: %v", err)
	}
	if set.Task == nil || set.Task.TaskID != task.TaskID {
		t.Fatalf("expected commit associated with task %s, got %v", task.TaskID, set.Task)
	}
	if len(set.Commits) != 1 {
		t.Fatalf("expected 1 commit link, got %d", len(set.Commits))
	}
}

func TestInspectCommitUnassociatedReportsLimitation(t *testing.T) {
	store := newTestStore(t)
	db := store.DB
	repoID := store.RepositoryID
	repoRoot := store.Config.RepoRoot

	runGit(t, repoRoot, "commit", "--allow-empty", "-q", "-m", "unassociated commit")

	// No active task: LinkCommit still records the commit, with task_id null.
	if err := git.LinkCommit(db, repoID, repoRoot); err != nil {
		t.Fatalf("LinkCommit: %v", err)
	}

	set, err := InspectCommit(db, repoID, repoRoot, "HEAD")
	if err != nil {
		t.Fatalf("InspectCommit: %v", err)
	}
	if set.Task != nil {
		t.Fatalf("expected no associated task, got %v", set.Task)
	}
	if len(set.Commits) != 1 {
		t.Fatalf("expected the commit itself to still be reported, got %d", len(set.Commits))
	}
	if len(set.Limitations) != 1 || set.Limitations[0].Kind != LimitationUnassociatedCommit {
		t.Fatalf("expected exactly one LimitationUnassociatedCommit, got %v", set.Limitations)
	}
}

func TestHistoryOrdersTasksWithCommitCounts(t *testing.T) {
	store := newTestStore(t)
	db := store.DB
	repoID := store.RepositoryID
	repoRoot := store.Config.RepoRoot

	taskA := startTask(t, db, repoID, "task A")
	runGit(t, repoRoot, "commit", "--allow-empty", "-q", "-m", "commit for A")
	if err := git.LinkCommit(db, repoID, repoRoot); err != nil {
		t.Fatalf("LinkCommit: %v", err)
	}
	if _, err := repository.StopTask(db, repoID); err != nil {
		t.Fatalf("StopTask: %v", err)
	}

	taskB := startTask(t, db, repoID, "task B")

	summaries, err := History(db, repoID)
	if err != nil {
		t.Fatalf("History: %v", err)
	}
	if len(summaries) != 2 {
		t.Fatalf("expected 2 task summaries, got %d", len(summaries))
	}
	if summaries[0].Task.TaskID != taskA.TaskID {
		t.Fatalf("expected task A first (started earlier), got %s", summaries[0].Task.TaskID)
	}
	if summaries[0].CommitCount != 1 {
		t.Fatalf("expected task A to have 1 linked commit, got %d", summaries[0].CommitCount)
	}
	if summaries[1].Task.TaskID != taskB.TaskID {
		t.Fatalf("expected task B second, got %s", summaries[1].Task.TaskID)
	}
	if summaries[1].CommitCount != 0 {
		t.Fatalf("expected task B to have 0 linked commits, got %d", summaries[1].CommitCount)
	}
	if summaries[1].Task.State != repository.TaskStateActive {
		t.Fatalf("expected task B to still be active, got %s", summaries[1].Task.State)
	}
}

func TestRepositoryEvidenceAggregatesAcrossTasks(t *testing.T) {
	store := newTestStore(t)
	db := store.DB
	repoID := store.RepositoryID
	repoRoot := store.Config.RepoRoot

	taskA := startTask(t, db, repoID, "task A")
	runGit(t, repoRoot, "commit", "--allow-empty", "-q", "-m", "commit for A")
	if err := git.LinkCommit(db, repoID, repoRoot); err != nil {
		t.Fatalf("LinkCommit: %v", err)
	}
	if _, err := repository.StopTask(db, repoID); err != nil {
		t.Fatalf("StopTask: %v", err)
	}
	startTask(t, db, repoID, "task B")

	set, err := RepositoryEvidence(db, repoID)
	if err != nil {
		t.Fatalf("RepositoryEvidence: %v", err)
	}
	if set.Task != nil {
		t.Fatalf("expected no scoping task for repository-wide evidence, got %v", set.Task)
	}
	if len(set.Events) != 4 { // task_started x2 + task_stopped + commit_created
		t.Fatalf("expected 4 events across both tasks, got %d: %+v", len(set.Events), set.Events)
	}
	if len(set.Commits) != 1 {
		t.Fatalf("expected 1 linked commit, got %d", len(set.Commits))
	}
	if set.Commits[0].TaskID == nil || *set.Commits[0].TaskID != taskA.TaskID {
		t.Fatalf("expected the commit to be associated with task A, got %v", set.Commits[0].TaskID)
	}
}
