package integration

import (
	"os/exec"
	"strings"
	"testing"
)

func mustVisionInit(t *testing.T, dir string) {
	t.Helper()
	cmd := exec.Command(binPath, "init")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("vision init: %v (%s)", err, out)
	}
}

func TestStatus_WithNoActiveTask(t *testing.T) {
	dir := mustGitInitRepo(t)
	mustVisionInit(t, dir)

	cmd := exec.Command(binPath, "status")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("vision status: %v (%s)", err, out)
	}
	if !strings.Contains(string(out), "No active task") {
		t.Errorf("expected 'no active task' message, got: %s", out)
	}
}

func TestStatus_WithActiveTask_ReportsTitleIDAndState(t *testing.T) {
	dir := mustGitInitRepo(t)
	mustVisionInit(t, dir)

	startCmd := exec.Command(binPath, "start", "Fix authentication timeout")
	startCmd.Dir = dir
	startOut, err := startCmd.CombinedOutput()
	if err != nil {
		t.Fatalf("vision start: %v (%s)", err, startOut)
	}
	if !strings.Contains(string(startOut), "Fix authentication timeout") {
		t.Errorf("expected start output to include the task title, got: %s", startOut)
	}

	statusCmd := exec.Command(binPath, "status")
	statusCmd.Dir = dir
	out, err := statusCmd.CombinedOutput()
	if err != nil {
		t.Fatalf("vision status: %v (%s)", err, out)
	}
	got := string(out)
	if !strings.Contains(got, "Fix authentication timeout") {
		t.Errorf("expected status output to include title, got: %s", got)
	}
	if !strings.Contains(got, "active") {
		t.Errorf("expected status output to include state 'active', got: %s", got)
	}
	if !strings.Contains(got, "task_") {
		t.Errorf("expected status output to include a task ID, got: %s", got)
	}
}

func TestStatus_WithoutInit_FailsClearly(t *testing.T) {
	dir := mustGitInitRepo(t)

	cmd := exec.Command(binPath, "status")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("expected non-zero exit, got success: %s", out)
	}
}
