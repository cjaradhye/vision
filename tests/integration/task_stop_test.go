package integration

import (
	"os/exec"
	"strings"
	"testing"
)

func TestStop_WithActiveTask_Succeeds(t *testing.T) {
	dir := mustGitInitRepo(t)
	mustVisionInit(t, dir)

	startCmd := exec.Command(binPath, "start", "Investigate flaky test")
	startCmd.Dir = dir
	if out, err := startCmd.CombinedOutput(); err != nil {
		t.Fatalf("vision start: %v (%s)", err, out)
	}

	stopCmd := exec.Command(binPath, "stop")
	stopCmd.Dir = dir
	out, err := stopCmd.CombinedOutput()
	if err != nil {
		t.Fatalf("vision stop: %v (%s)", err, out)
	}
	if !strings.Contains(string(out), "Stopped") {
		t.Errorf("expected confirmation message, got: %s", out)
	}

	statusCmd := exec.Command(binPath, "status")
	statusCmd.Dir = dir
	statusOut, err := statusCmd.CombinedOutput()
	if err != nil {
		t.Fatalf("vision status: %v (%s)", err, statusOut)
	}
	if !strings.Contains(string(statusOut), "No active task") {
		t.Errorf("expected no active task after stop, got: %s", statusOut)
	}
}

func TestStop_WithNoActiveTask_FailsWithClearMessage(t *testing.T) {
	dir := mustGitInitRepo(t)
	mustVisionInit(t, dir)

	cmd := exec.Command(binPath, "stop")
	cmd.Dir = dir
	var stderr strings.Builder
	cmd.Stderr = &stderr
	err := cmd.Run()

	exitErr, ok := err.(*exec.ExitError)
	if !ok {
		t.Fatalf("expected non-zero exit error, got: %v", err)
	}
	if exitErr.ExitCode() == 0 {
		t.Error("expected non-zero exit code")
	}
	if !strings.Contains(stderr.String(), "no task to stop") {
		t.Errorf("expected 'no task to stop' diagnostic, got: %s", stderr.String())
	}
}

func TestStop_Repeated_FailsCleanlyWithoutFalseBoundary(t *testing.T) {
	dir := mustGitInitRepo(t)
	mustVisionInit(t, dir)

	startCmd := exec.Command(binPath, "start", "One-shot task")
	startCmd.Dir = dir
	if out, err := startCmd.CombinedOutput(); err != nil {
		t.Fatalf("vision start: %v (%s)", err, out)
	}

	firstStop := exec.Command(binPath, "stop")
	firstStop.Dir = dir
	if out, err := firstStop.CombinedOutput(); err != nil {
		t.Fatalf("vision stop (first): %v (%s)", err, out)
	}

	secondStop := exec.Command(binPath, "stop")
	secondStop.Dir = dir
	out, err := secondStop.CombinedOutput()
	if err == nil {
		t.Fatalf("expected second stop to fail, got success: %s", out)
	}
}
