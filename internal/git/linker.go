package git

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"vision/internal/recorder"
	"vision/internal/repository"
	"vision/internal/storage"
)

// LinkCommit records the currently-checked-out Git commit (HEAD) in
// repoRoot as a commit_links row and appends a commit_created event,
// associating it with repositoryID's active task if one exists. If there
// is no active task, the commit is still fully recorded, with task_id left
// null: an absent task is evidence of "no active task", never grounds to
// invent one (Evidence Over Inference).
//
// LinkCommit NEVER touches the commit object itself — no `git commit
// --amend`, no rewriting history, no changing the working tree or index —
// it only reads HEAD/branch/commit metadata via git.go and writes to
// Vision's own storage.
func LinkCommit(db *sql.DB, repositoryID, repoRoot string) error {
	sha, err := HeadSHA(repoRoot)
	if err != nil {
		return fmt.Errorf("git: link commit: read HEAD sha: %w", err)
	}
	branch, err := CurrentBranch(repoRoot)
	if err != nil {
		return fmt.Errorf("git: link commit: read branch: %w", err)
	}
	committedAt, err := CommitTime(repoRoot, sha)
	if err != nil {
		return fmt.Errorf("git: link commit: read commit time: %w", err)
	}

	var taskID *string
	active, err := repository.ActiveTask(db, repositoryID)
	switch {
	case err == nil:
		taskID = &active.TaskID
	case errors.Is(err, repository.ErrNoActiveTask):
		// No active task: task_id stays nil, the commit is still recorded.
	default:
		return fmt.Errorf("git: link commit: look up active task: %w", err)
	}

	linkedAt := time.Now().UTC()

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("git: link commit: begin transaction: %w", err)
	}
	defer tx.Rollback()

	linkID := storage.NewID("clink")
	if _, err := tx.Exec(
		`INSERT INTO commit_links (link_id, repository_id, task_id, commit_sha, branch, committed_at, linked_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		linkID, repositoryID, taskID, sha, branch,
		committedAt.UTC().Format(time.RFC3339Nano), linkedAt.Format(time.RFC3339Nano),
	); err != nil {
		return fmt.Errorf("git: link commit: insert commit_links: %w", err)
	}

	if _, err := recorder.AppendTx(tx, recorder.AppendParams{
		RepositoryID: repositoryID,
		TaskID:       taskID,
		Actor:        recorder.ActorVision,
		EventType:    recorder.EventCommitCreated,
		Status:       recorder.StatusObserved,
		Payload: map[string]any{
			"link_id":    linkID,
			"commit_sha": sha,
			"branch":     branch,
		},
	}); err != nil {
		return fmt.Errorf("git: link commit: append commit_created event: %w", err)
	}

	return tx.Commit()
}
