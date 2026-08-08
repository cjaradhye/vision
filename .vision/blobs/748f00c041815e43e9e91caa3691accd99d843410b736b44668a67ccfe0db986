package integration

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"vision/internal/config"
	"vision/internal/git"
	"vision/internal/recorder"
	"vision/internal/repository"
	"vision/internal/storage"
	"vision/internal/workspace"
)

// TestWorkspaceGitTimeline_SharedTaskContextNoAuthorshipInference starts a
// task, modifies a file (workspace tracking), and commits it (Git
// linking), then verifies:
//   - the file_change event and the commit_created event/commit_link share
//     the same task_id
//   - both appear in deterministic order in the event log
//   - the file_change's attribution is exactly session-associated or
//     unattributed, never anything else
//   - nothing stored anywhere claims a human/AI wrote the change (no
//     authorship field exists to check, by construction)
func TestWorkspaceGitTimeline_SharedTaskContextNoAuthorshipInference(t *testing.T) {
	dir := mustGitInitRepo(t)
	mustVisionInit(t, dir)

	repo, err := repository.Discover(dir)
	if err != nil {
		t.Fatalf("repository.Discover: %v", err)
	}
	cfg := config.Resolve(repo.RootPath)

	if err := git.InstallPostCommitHook(repo.GitDir, binPath); err != nil {
		t.Fatalf("InstallPostCommitHook: %v", err)
	}

	run := func(args ...string) (string, error) {
		cmd := exec.Command(binPath, args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	startOut, err := run("start", "timeline task")
	if err != nil {
		t.Fatalf("start: %v (%s)", err, startOut)
	}

	// Discover the started task's ID by reading it back, since we need it
	// to assert the shared task_id below.
	db, err := storage.Open(cfg.DBPath)
	if err != nil {
		t.Fatalf("storage.Open: %v", err)
	}
	defer db.Close()
	var repositoryID string
	if err := db.QueryRow(`SELECT repository_id FROM repositories WHERE root_path = ?`, repo.RootPath).Scan(&repositoryID); err != nil {
		t.Fatalf("look up repository_id: %v", err)
	}
	task, err := repository.ActiveTask(db, repositoryID)
	if err != nil {
		t.Fatalf("ActiveTask: %v", err)
	}

	// Workspace tracking: modify a file while the task is active.
	rec := &workspace.Recorder{
		DB:           db,
		Diag:         recorder.NewDiagnostics(cfg.DiagnosticsPath),
		RepoRoot:     repo.RootPath,
		RepositoryID: repositoryID,
	}
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	rec.Capture(&task.TaskID, nil)

	// Git linking: commit that file while the same task is still active.
	runGitCmd(t, dir, "add", "a.txt")
	runGitCmd(t, dir,
		"-c", "user.email=test@vision.local", "-c", "user.name=Vision Test",
		"commit", "-m", "add a.txt",
	)
	commitSHA := runGitCmdTrim(t, dir, "rev-parse", "HEAD")

	if out, err := run("stop"); err != nil {
		t.Fatalf("stop: %v (%s)", err, out)
	}

	// Verify the commit_link shares the task_id.
	var linkTaskID string
	if err := db.QueryRow(`SELECT task_id FROM commit_links WHERE commit_sha = ?`, commitSHA).Scan(&linkTaskID); err != nil {
		t.Fatalf("query commit_links: %v", err)
	}
	if linkTaskID != task.TaskID {
		t.Fatalf("commit_links.task_id = %q, want %q", linkTaskID, task.TaskID)
	}

	events, err := recorder.ListByRepository(db, repositoryID)
	if err != nil {
		t.Fatalf("ListByRepository: %v", err)
	}

	var fileChangeSeq, commitCreatedSeq int64 = -1, -1
	var fileChangeTaskID, commitCreatedTaskID *string
	var sawAttribution string

	for _, e := range events {
		switch e.EventType {
		case recorder.EventFileChange:
			if fileChangeSeq == -1 {
				fileChangeSeq = e.Sequence
				fileChangeTaskID = e.TaskID
			}
			if payload, ok := e.Payload.(map[string]any); ok {
				if attr, ok := payload["attribution"].(string); ok {
					sawAttribution = attr
				}
			}
		case recorder.EventCommitCreated:
			commitCreatedSeq = e.Sequence
			commitCreatedTaskID = e.TaskID
		}
	}

	if fileChangeSeq == -1 {
		t.Fatal("expected a file_change event")
	}
	if commitCreatedSeq == -1 {
		t.Fatal("expected a commit_created event")
	}
	if fileChangeSeq >= commitCreatedSeq {
		t.Fatalf("expected file_change (seq %d) to precede commit_created (seq %d) in deterministic order", fileChangeSeq, commitCreatedSeq)
	}

	if fileChangeTaskID == nil || *fileChangeTaskID != task.TaskID {
		t.Fatalf("file_change task_id = %v, want %q", fileChangeTaskID, task.TaskID)
	}
	if commitCreatedTaskID == nil || *commitCreatedTaskID != task.TaskID {
		t.Fatalf("commit_created task_id = %v, want %q", commitCreatedTaskID, task.TaskID)
	}

	if sawAttribution != string(workspace.AttributionSessionAssociated) && sawAttribution != string(workspace.AttributionUnattributed) {
		t.Fatalf("file_change attribution = %q, want exactly one of the two defined Attribution values", sawAttribution)
	}
}
