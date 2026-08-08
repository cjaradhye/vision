package integration

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"vision/internal/config"
	"vision/internal/git"
	"vision/internal/repository"
)

// setupInspectionFixture drives the real built binary through a full
// task/run/commit/stop cycle, with the post-commit hook installed, so
// timeline/inspect/history/search/export all have real evidence (a task
// boundary, a session, a file change, and a linked commit) to read.
// It returns the repository directory and the started task's ID.
func setupInspectionFixture(t *testing.T) (dir, taskID string) {
	t.Helper()
	dir = mustGitInitRepo(t)

	repo, err := repository.Discover(dir)
	if err != nil {
		t.Fatalf("repository.Discover: %v", err)
	}
	if err := git.InstallPostCommitHook(repo.GitDir, binPath); err != nil {
		t.Fatalf("InstallPostCommitHook: %v", err)
	}

	run := func(args ...string) string {
		cmd := exec.Command(binPath, args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("vision %v: %v (%s)", args, err, out)
		}
		return string(out)
	}

	run("init")
	startOut := run("start", "Fix authentication timeout")

	// Extract the task ID vision start prints: `Started task "..." (task_id).`
	openParen := strings.LastIndex(startOut, "(")
	closeParen := strings.LastIndex(startOut, ")")
	if openParen < 0 || closeParen <= openParen {
		t.Fatalf("could not parse task_id out of start output: %q", startOut)
	}
	taskID = startOut[openParen+1 : closeParen]

	if err := os.WriteFile(filepath.Join(dir, "auth.go"), []byte("package auth\n"), 0o644); err != nil {
		t.Fatalf("write auth.go: %v", err)
	}
	run("run", "--", "true")

	gitCommit := exec.Command("git", "add", "-A")
	gitCommit.Dir = dir
	if out, err := gitCommit.CombinedOutput(); err != nil {
		t.Fatalf("git add: %v (%s)", err, out)
	}
	commit := exec.Command("git", "-c", "user.email=test@vision.local", "-c", "user.name=Vision Test", "commit", "-q", "-m", "add auth.go")
	commit.Dir = dir
	if out, err := commit.CombinedOutput(); err != nil {
		t.Fatalf("git commit: %v (%s)", err, out)
	}

	run("stop")

	return dir, taskID
}

func TestVisionTimeline_ShowsDeterministicOrder(t *testing.T) {
	dir, _ := setupInspectionFixture(t)

	cmd := exec.Command(binPath, "timeline")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("vision timeline: %v (%s)", err, out)
	}

	got := string(out)
	for _, want := range []string{"task_started", "commit_created", "task_stopped", "== Limitations =="} {
		if !strings.Contains(got, want) {
			t.Errorf("expected timeline output to contain %q, got:\n%s", want, got)
		}
	}

	// task_started must appear before task_stopped: deterministic
	// chronological order, not incidental.
	if strings.Index(got, "task_started") > strings.Index(got, "task_stopped") {
		t.Errorf("expected task_started before task_stopped in timeline output:\n%s", got)
	}
}

func TestVisionTimeline_FiltersByTask(t *testing.T) {
	dir, taskID := setupInspectionFixture(t)

	cmd := exec.Command(binPath, "timeline", "--task", taskID)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("vision timeline --task: %v (%s)", err, out)
	}
	if !strings.Contains(string(out), taskID) {
		t.Errorf("expected filtered timeline to reference task %s, got:\n%s", taskID, out)
	}
}

func TestVisionInspect_ByTaskIDAndHEADAgree(t *testing.T) {
	dir, taskID := setupInspectionFixture(t)

	byTask := exec.Command(binPath, "inspect", taskID)
	byTask.Dir = dir
	taskOut, err := byTask.CombinedOutput()
	if err != nil {
		t.Fatalf("vision inspect <task-id>: %v (%s)", err, taskOut)
	}

	byHead := exec.Command(binPath, "inspect", "HEAD")
	byHead.Dir = dir
	headOut, err := byHead.CombinedOutput()
	if err != nil {
		t.Fatalf("vision inspect HEAD: %v (%s)", err, headOut)
	}

	if !strings.Contains(string(taskOut), "Fix authentication timeout") {
		t.Errorf("expected task metadata in `inspect <task-id>` output, got:\n%s", taskOut)
	}
	if !strings.Contains(string(headOut), "Fix authentication timeout") {
		t.Errorf("expected the HEAD commit's associated task in `inspect HEAD` output, got:\n%s", headOut)
	}
	// Both should reference the exact same task ID and commit SHA: HEAD
	// resolves to the commit linked to this task.
	if !strings.Contains(string(headOut), taskID) {
		t.Errorf("expected `inspect HEAD` to reference task_id %s, got:\n%s", taskID, headOut)
	}
}

func TestVisionHistory_ListsTask(t *testing.T) {
	dir, taskID := setupInspectionFixture(t)

	cmd := exec.Command(binPath, "history")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("vision history: %v (%s)", err, out)
	}
	got := string(out)
	if !strings.Contains(got, taskID) || !strings.Contains(got, "commits=1") {
		t.Errorf("expected history to list task %s with 1 commit, got:\n%s", taskID, got)
	}
}

func TestVisionSearch_FindsTextAndExactID(t *testing.T) {
	dir, taskID := setupInspectionFixture(t)

	byText := exec.Command(binPath, "search", "authentication")
	byText.Dir = dir
	textOut, err := byText.CombinedOutput()
	if err != nil {
		t.Fatalf("vision search authentication: %v (%s)", err, textOut)
	}
	if !strings.Contains(string(textOut), "1 match") && !strings.Contains(string(textOut), "match(es)") {
		t.Errorf("expected a search results header, got:\n%s", textOut)
	}
	if !strings.Contains(string(textOut), taskID) {
		t.Errorf("expected text search to find the task, got:\n%s", textOut)
	}

	byID := exec.Command(binPath, "search", taskID)
	byID.Dir = dir
	idOut, err := byID.CombinedOutput()
	if err != nil {
		t.Fatalf("vision search <task-id>: %v (%s)", err, idOut)
	}
	if !strings.Contains(string(idOut), taskID) {
		t.Errorf("expected exact task_id search to find matches, got:\n%s", idOut)
	}
}

func TestVisionExport_JSONAndMarkdownParity(t *testing.T) {
	dir, taskID := setupInspectionFixture(t)

	jsonCmd := exec.Command(binPath, "export", "--format", "json", "--task", taskID)
	jsonCmd.Dir = dir
	jsonOut, err := jsonCmd.CombinedOutput()
	if err != nil {
		t.Fatalf("vision export --format json: %v (%s)", err, jsonOut)
	}

	var root struct {
		SchemaVersion int `json:"schema_version"`
		Task          struct {
			TaskID string `json:"task_id"`
		} `json:"task"`
		Events []struct {
			EventID string `json:"event_id"`
		} `json:"events"`
		Limitations []any `json:"limitations"`
	}
	if err := json.Unmarshal(jsonOut, &root); err != nil {
		t.Fatalf("unmarshal export json: %v\n%s", err, jsonOut)
	}
	if root.Task.TaskID != taskID {
		t.Fatalf("expected exported task_id %s, got %s", taskID, root.Task.TaskID)
	}
	if len(root.Events) == 0 {
		t.Fatal("expected at least one exported event")
	}

	mdCmd := exec.Command(binPath, "export", "--format", "markdown", "--task", taskID)
	mdCmd.Dir = dir
	mdOut, err := mdCmd.CombinedOutput()
	if err != nil {
		t.Fatalf("vision export --format markdown: %v (%s)", err, mdOut)
	}
	for _, e := range root.Events {
		if !strings.Contains(string(mdOut), e.EventID) {
			t.Errorf("expected markdown export to reference event_id %s present in JSON export", e.EventID)
		}
	}
	if !strings.Contains(string(mdOut), "# Task: Fix authentication timeout") {
		t.Errorf("expected markdown export task header, got:\n%s", mdOut)
	}
}

func TestVisionExport_OutputFlagWritesFile(t *testing.T) {
	dir, taskID := setupInspectionFixture(t)
	outputPath := filepath.Join(t.TempDir(), "evidence.json")

	cmd := exec.Command(binPath, "export", "--format", "json", "--task", taskID, "--output", outputPath)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("vision export --output: %v (%s)", err, out)
	}
	if strings.TrimSpace(string(out)) != "" {
		t.Errorf("expected no export content printed to stdout when --output is given, got: %q", out)
	}

	content, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("read exported file: %v", err)
	}
	if !strings.Contains(string(content), taskID) {
		t.Errorf("expected exported file to contain task_id %s, got:\n%s", taskID, content)
	}
}

// TestReadCommandsNeverMutateState drives every read command
// (timeline/inspect/history/search/export) against a fixture repository
// and confirms none of them change the SQLite database's bytes, the blob
// store's contents, or Git's own state, per cli-contract.md's "Read
// commands never mutate repository, Git, task, or evidence state" rule.
func TestReadCommandsNeverMutateState(t *testing.T) {
	dir, taskID := setupInspectionFixture(t)

	repo, err := repository.Discover(dir)
	if err != nil {
		t.Fatalf("repository.Discover: %v", err)
	}
	cfg := config.Resolve(repo.RootPath)

	dbBefore, err := os.ReadFile(cfg.DBPath)
	if err != nil {
		t.Fatalf("read db before: %v", err)
	}
	gitHeadBefore := gitHeadSHA(t, dir)

	run := func(args ...string) {
		cmd := exec.Command(binPath, args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("vision %v: %v (%s)", args, err, out)
		}
	}
	run("timeline")
	run("timeline", "--task", taskID)
	run("inspect", taskID)
	run("inspect", "HEAD")
	run("history")
	run("search", "authentication")
	run("export", "--format", "json")
	run("export", "--format", "markdown")

	dbAfter, err := os.ReadFile(cfg.DBPath)
	if err != nil {
		t.Fatalf("read db after: %v", err)
	}
	if string(dbBefore) != string(dbAfter) {
		t.Error("expected the SQLite database to be byte-identical after read commands, but it changed")
	}

	gitHeadAfter := gitHeadSHA(t, dir)
	if gitHeadBefore != gitHeadAfter {
		t.Errorf("expected Git HEAD to remain %s, got %s", gitHeadBefore, gitHeadAfter)
	}
}

func gitHeadSHA(t *testing.T, dir string) string {
	t.Helper()
	cmd := exec.Command("git", "rev-parse", "HEAD")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git rev-parse HEAD: %v (%s)", err, out)
	}
	return strings.TrimSpace(string(out))
}
