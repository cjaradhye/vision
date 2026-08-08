package query

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"vision/internal/git"
	"vision/internal/recorder"
	"vision/internal/repository"
)

// InspectTask returns the full EvidenceSet for one task: its lifecycle
// record, ordered events, sessions, derived workspace changes, and linked
// commits. It returns an error only if taskID does not resolve to a task in
// repositoryID; that is reported as a Limitation-free hard error because
// there is nothing else meaningful to return.
func InspectTask(db *sql.DB, repositoryID, taskID string) (*EvidenceSet, error) {
	task, err := fetchTask(db, repositoryID, taskID)
	if err != nil {
		return nil, err
	}

	return buildTaskEvidence(db, repositoryID, task)
}

// InspectCommit resolves commitSHAOrHEAD (the literal string "HEAD" is
// resolved by reading the current HEAD commit in repoRoot via `git
// rev-parse HEAD`; anything else is treated as an explicit commit SHA) and
// returns the EvidenceSet for the task associated with that commit, if any.
// Resolving HEAD is read-only: it never mutates repoRoot's Git state.
//
// If the commit has no associated task (data-model.md's "unassociated
// commit observation" state), the returned EvidenceSet still carries the
// Commit itself, with an explicit LimitationUnassociatedCommit rather than
// an empty/misleading result.
func InspectCommit(db *sql.DB, repositoryID, repoRoot, commitSHAOrHEAD string) (*EvidenceSet, error) {
	sha := commitSHAOrHEAD
	if commitSHAOrHEAD == "HEAD" {
		resolved, err := git.HeadSHA(repoRoot)
		if err != nil {
			return nil, fmt.Errorf("query: inspect commit: resolve HEAD: %w", err)
		}
		sha = resolved
	}

	link, err := fetchCommitLink(db, repositoryID, sha)
	if err != nil {
		return nil, err
	}

	if link.TaskID == nil {
		return &EvidenceSet{
			RepositoryID: repositoryID,
			Commits:      []Commit{*link},
			Limitations: []Limitation{{
				Kind:   LimitationUnassociatedCommit,
				Detail: fmt.Sprintf("commit %s has no associated task: no task was active when it was linked", link.CommitSHA),
			}},
		}, nil
	}

	task, err := fetchTask(db, repositoryID, *link.TaskID)
	if err != nil {
		return nil, err
	}

	return buildTaskEvidence(db, repositoryID, task)
}

// History returns every task recorded for repositoryID, in deterministic
// order (started_at ASC, task_id ASC tie-break), each with its lifecycle
// state and the count of commits linked to it.
func History(db *sql.DB, repositoryID string) ([]TaskSummary, error) {
	rows, err := db.Query(
		`SELECT task_id, repository_id, title, state, started_at, stopped_at
		 FROM tasks WHERE repository_id = ? ORDER BY started_at ASC, task_id ASC`,
		repositoryID,
	)
	if err != nil {
		return nil, fmt.Errorf("query: history: list tasks: %w", err)
	}
	defer rows.Close()

	var tasks []repository.Task
	for rows.Next() {
		t, err := scanTaskRow(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, *t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("query: history: list tasks: %w", err)
	}

	summaries := make([]TaskSummary, 0, len(tasks))
	for _, t := range tasks {
		count, err := countCommitsForTask(db, t.TaskID)
		if err != nil {
			return nil, err
		}
		summaries = append(summaries, TaskSummary{Task: t, CommitCount: count})
	}
	return summaries, nil
}

// RepositoryEvidence returns the EvidenceSet for every task in
// repositoryID combined: every event (Timeline with no filter), every
// session and workspace change attributable to the repository (via a task
// in it, or a session correlated with one of its events), and every linked
// commit. Task is left nil: this is repository-wide evidence, not scoped
// to one task boundary.
func RepositoryEvidence(db *sql.DB, repositoryID string) (*EvidenceSet, error) {
	events, limitations, err := Timeline(db, repositoryID, Filter{})
	if err != nil {
		return nil, err
	}

	sessions, err := fetchSessionsForRepository(db, repositoryID)
	if err != nil {
		return nil, err
	}

	changes, err := fetchWorkspaceChangesForRepository(db, repositoryID)
	if err != nil {
		return nil, err
	}

	commits, err := fetchCommitsForRepository(db, repositoryID)
	if err != nil {
		return nil, err
	}

	return &EvidenceSet{
		RepositoryID:     repositoryID,
		Events:           events,
		Sessions:         sessions,
		WorkspaceChanges: changes,
		Commits:          commits,
		Limitations:      limitations,
	}, nil
}

// buildTaskEvidence assembles the EvidenceSet for an already-resolved task:
// its events, sessions, workspace changes, and commits.
func buildTaskEvidence(db *sql.DB, repositoryID string, task *repository.Task) (*EvidenceSet, error) {
	taskID := task.TaskID

	events, limitations, err := Timeline(db, repositoryID, Filter{TaskID: &taskID})
	if err != nil {
		return nil, err
	}

	sessions, err := fetchSessionsForTask(db, taskID)
	if err != nil {
		return nil, err
	}

	changes, err := fetchWorkspaceChangesForTask(db, taskID)
	if err != nil {
		return nil, err
	}

	commits, err := fetchCommitsForTask(db, repositoryID, taskID)
	if err != nil {
		return nil, err
	}

	return &EvidenceSet{
		RepositoryID:     repositoryID,
		Task:             task,
		Events:           events,
		Sessions:         sessions,
		WorkspaceChanges: changes,
		Commits:          commits,
		Limitations:      limitations,
	}, nil
}

func fetchTask(db *sql.DB, repositoryID, taskID string) (*repository.Task, error) {
	row := db.QueryRow(
		`SELECT task_id, repository_id, title, state, started_at, stopped_at
		 FROM tasks WHERE repository_id = ? AND task_id = ?`,
		repositoryID, taskID,
	)
	task, err := scanTaskRow(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("query: task %s not found in repository %s", taskID, repositoryID)
		}
		return nil, err
	}
	return task, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanTaskRow(row rowScanner) (*repository.Task, error) {
	var (
		t         repository.Task
		state     string
		startedAt string
		stoppedAt sql.NullString
	)
	if err := row.Scan(&t.TaskID, &t.RepositoryID, &t.Title, &state, &startedAt, &stoppedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, sql.ErrNoRows
		}
		return nil, fmt.Errorf("query: scan task: %w", err)
	}
	t.State = repository.TaskState(state)

	started, err := time.Parse(time.RFC3339Nano, startedAt)
	if err != nil {
		return nil, fmt.Errorf("query: parse task started_at %q: %w", startedAt, err)
	}
	t.StartedAt = started

	if stoppedAt.Valid {
		stopped, err := time.Parse(time.RFC3339Nano, stoppedAt.String)
		if err != nil {
			return nil, fmt.Errorf("query: parse task stopped_at %q: %w", stoppedAt.String, err)
		}
		t.StoppedAt = &stopped
	}
	return &t, nil
}

func fetchSessionsForTask(db *sql.DB, taskID string) ([]Session, error) {
	rows, err := db.Query(
		`SELECT session_id, task_id, command, started_at, ended_at, exit_code, terminal_size, pty_blob_digest
		 FROM sessions WHERE task_id = ? ORDER BY started_at ASC, session_id ASC`,
		taskID,
	)
	if err != nil {
		return nil, fmt.Errorf("query: list sessions for task %s: %w", taskID, err)
	}
	defer rows.Close()

	var sessions []Session
	for rows.Next() {
		s, err := scanSessionRow(rows)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, *s)
	}
	return sessions, rows.Err()
}

func scanSessionRow(rows *sql.Rows) (*Session, error) {
	var (
		s            Session
		startedAt    string
		endedAt      sql.NullString
		exitCode     sql.NullInt64
		terminalSize sql.NullString
		blobDigest   sql.NullString
	)
	if err := rows.Scan(&s.SessionID, &s.TaskID, &s.Command, &startedAt, &endedAt, &exitCode, &terminalSize, &blobDigest); err != nil {
		return nil, fmt.Errorf("query: scan session: %w", err)
	}

	started, err := time.Parse(time.RFC3339Nano, startedAt)
	if err != nil {
		return nil, fmt.Errorf("query: parse session started_at %q: %w", startedAt, err)
	}
	s.StartedAt = started

	if endedAt.Valid {
		ended, err := time.Parse(time.RFC3339Nano, endedAt.String)
		if err != nil {
			return nil, fmt.Errorf("query: parse session ended_at %q: %w", endedAt.String, err)
		}
		s.EndedAt = &ended
	}
	if exitCode.Valid {
		code := int(exitCode.Int64)
		s.ExitCode = &code
	}
	if terminalSize.Valid {
		var size recorder.TerminalSize
		if jsonErr := json.Unmarshal([]byte(terminalSize.String), &size); jsonErr == nil {
			s.TerminalSize = &size
		}
	}
	if blobDigest.Valid {
		digest := blobDigest.String
		s.PTYBlobDigest = &digest
	}
	return &s, nil
}

func fetchWorkspaceChangesForTask(db *sql.DB, taskID string) ([]WorkspaceChange, error) {
	rows, err := db.Query(
		`SELECT ws.snapshot_id, ws.task_id, ws.session_id, ws.captured_at,
			fc.path, fc.change_type, fc.attribution, fc.before_digest, fc.after_digest
		 FROM workspace_snapshots ws
		 JOIN file_changes fc ON fc.snapshot_id = ws.snapshot_id
		 WHERE ws.task_id = ?
		 ORDER BY ws.captured_at ASC, ws.snapshot_id ASC, fc.path ASC`,
		taskID,
	)
	if err != nil {
		return nil, fmt.Errorf("query: list workspace changes for task %s: %w", taskID, err)
	}
	defer rows.Close()

	var changes []WorkspaceChange
	for rows.Next() {
		c, err := scanWorkspaceChangeRow(rows)
		if err != nil {
			return nil, err
		}
		changes = append(changes, *c)
	}
	return changes, rows.Err()
}

func scanWorkspaceChangeRow(rows *sql.Rows) (*WorkspaceChange, error) {
	var (
		c            WorkspaceChange
		capturedAt   string
		beforeDigest sql.NullString
		afterDigest  sql.NullString
	)
	if err := rows.Scan(&c.SnapshotID, &c.TaskID, &c.SessionID, &capturedAt,
		&c.Path, &c.ChangeType, &c.Attribution, &beforeDigest, &afterDigest); err != nil {
		return nil, fmt.Errorf("query: scan workspace change: %w", err)
	}

	captured, err := time.Parse(time.RFC3339Nano, capturedAt)
	if err != nil {
		return nil, fmt.Errorf("query: parse workspace snapshot captured_at %q: %w", capturedAt, err)
	}
	c.CapturedAt = captured

	if beforeDigest.Valid {
		d := beforeDigest.String
		c.BeforeDigest = &d
	}
	if afterDigest.Valid {
		d := afterDigest.String
		c.AfterDigest = &d
	}
	return &c, nil
}

// fetchSessionsForRepository finds every session attributable to
// repositoryID: sessions belonging to one of its tasks, or sessions whose
// session_id is directly referenced by one of its events (covers sessions
// with no active task at launch, per data-model.md's nullable
// Session.task_id).
func fetchSessionsForRepository(db *sql.DB, repositoryID string) ([]Session, error) {
	rows, err := db.Query(
		`SELECT session_id, task_id, command, started_at, ended_at, exit_code, terminal_size, pty_blob_digest
		 FROM sessions
		 WHERE task_id IN (SELECT task_id FROM tasks WHERE repository_id = ?)
		    OR session_id IN (SELECT DISTINCT session_id FROM events WHERE repository_id = ? AND session_id IS NOT NULL)
		 ORDER BY started_at ASC, session_id ASC`,
		repositoryID, repositoryID,
	)
	if err != nil {
		return nil, fmt.Errorf("query: list sessions for repository %s: %w", repositoryID, err)
	}
	defer rows.Close()

	var sessions []Session
	for rows.Next() {
		s, err := scanSessionRow(rows)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, *s)
	}
	return sessions, rows.Err()
}

// fetchWorkspaceChangesForRepository finds every workspace change
// attributable to repositoryID, with the same task-or-session
// attribution rule as fetchSessionsForRepository.
func fetchWorkspaceChangesForRepository(db *sql.DB, repositoryID string) ([]WorkspaceChange, error) {
	rows, err := db.Query(
		`SELECT ws.snapshot_id, ws.task_id, ws.session_id, ws.captured_at,
			fc.path, fc.change_type, fc.attribution, fc.before_digest, fc.after_digest
		 FROM workspace_snapshots ws
		 JOIN file_changes fc ON fc.snapshot_id = ws.snapshot_id
		 WHERE ws.task_id IN (SELECT task_id FROM tasks WHERE repository_id = ?)
		    OR ws.session_id IN (SELECT DISTINCT session_id FROM events WHERE repository_id = ? AND session_id IS NOT NULL)
		 ORDER BY ws.captured_at ASC, ws.snapshot_id ASC, fc.path ASC`,
		repositoryID, repositoryID,
	)
	if err != nil {
		return nil, fmt.Errorf("query: list workspace changes for repository %s: %w", repositoryID, err)
	}
	defer rows.Close()

	var changes []WorkspaceChange
	for rows.Next() {
		c, err := scanWorkspaceChangeRow(rows)
		if err != nil {
			return nil, err
		}
		changes = append(changes, *c)
	}
	return changes, rows.Err()
}

// fetchCommitsForRepository returns every commit link recorded for
// repositoryID, regardless of task association.
func fetchCommitsForRepository(db *sql.DB, repositoryID string) ([]Commit, error) {
	rows, err := db.Query(
		`SELECT link_id, repository_id, task_id, commit_sha, branch, committed_at, linked_at
		 FROM commit_links WHERE repository_id = ?
		 ORDER BY committed_at ASC, link_id ASC`,
		repositoryID,
	)
	if err != nil {
		return nil, fmt.Errorf("query: list commits for repository %s: %w", repositoryID, err)
	}
	defer rows.Close()

	var commits []Commit
	for rows.Next() {
		c, err := scanCommitRow(rows)
		if err != nil {
			return nil, err
		}
		commits = append(commits, *c)
	}
	return commits, rows.Err()
}

func fetchCommitsForTask(db *sql.DB, repositoryID, taskID string) ([]Commit, error) {
	rows, err := db.Query(
		`SELECT link_id, repository_id, task_id, commit_sha, branch, committed_at, linked_at
		 FROM commit_links WHERE repository_id = ? AND task_id = ?
		 ORDER BY committed_at ASC, link_id ASC`,
		repositoryID, taskID,
	)
	if err != nil {
		return nil, fmt.Errorf("query: list commits for task %s: %w", taskID, err)
	}
	defer rows.Close()

	var commits []Commit
	for rows.Next() {
		c, err := scanCommitRow(rows)
		if err != nil {
			return nil, err
		}
		commits = append(commits, *c)
	}
	return commits, rows.Err()
}

func fetchCommitLink(db *sql.DB, repositoryID, commitSHA string) (*Commit, error) {
	row := db.QueryRow(
		`SELECT link_id, repository_id, task_id, commit_sha, branch, committed_at, linked_at
		 FROM commit_links WHERE repository_id = ? AND commit_sha = ?
		 ORDER BY linked_at DESC, link_id DESC LIMIT 1`,
		repositoryID, commitSHA,
	)
	c, err := scanCommitRow(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("query: no commit link found for %s in repository %s", commitSHA, repositoryID)
		}
		return nil, err
	}
	return c, nil
}

func scanCommitRow(row rowScanner) (*Commit, error) {
	var (
		c           Commit
		taskID      sql.NullString
		committedAt string
		linkedAt    string
	)
	if err := row.Scan(&c.LinkID, &c.RepositoryID, &taskID, &c.CommitSHA, &c.Branch, &committedAt, &linkedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, sql.ErrNoRows
		}
		return nil, fmt.Errorf("query: scan commit link: %w", err)
	}
	if taskID.Valid {
		id := taskID.String
		c.TaskID = &id
	}

	committed, err := time.Parse(time.RFC3339Nano, committedAt)
	if err != nil {
		return nil, fmt.Errorf("query: parse commit committed_at %q: %w", committedAt, err)
	}
	c.CommittedAt = committed

	linked, err := time.Parse(time.RFC3339Nano, linkedAt)
	if err != nil {
		return nil, fmt.Errorf("query: parse commit linked_at %q: %w", linkedAt, err)
	}
	c.LinkedAt = linked

	return &c, nil
}

func countCommitsForTask(db *sql.DB, taskID string) (int, error) {
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM commit_links WHERE task_id = ?`, taskID).Scan(&count); err != nil {
		return 0, fmt.Errorf("query: count commits for task %s: %w", taskID, err)
	}
	return count, nil
}
