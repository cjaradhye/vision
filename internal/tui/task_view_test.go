package tui

import (
	"strings"
	"testing"
)

func TestRenderTaskList_EmptyState(t *testing.T) {
	lines := RenderTaskList(nil, 0)
	found := false
	for _, l := range lines {
		if l == "No tasks recorded." {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected explicit empty state, got: %v", lines)
	}
}

func TestRenderTaskList_MarksSelectedRow(t *testing.T) {
	tasks := fixtureTasks()

	selectedFirst := RenderTaskList(tasks, 0)
	selectedSecond := RenderTaskList(tasks, 1)

	var firstRow0, firstRow1, secondRow0, secondRow1 string
	for _, l := range selectedFirst {
		if strings.Contains(l, "task-1") {
			firstRow0 = l
		}
		if strings.Contains(l, "task-2") {
			firstRow1 = l
		}
	}
	for _, l := range selectedSecond {
		if strings.Contains(l, "task-1") {
			secondRow0 = l
		}
		if strings.Contains(l, "task-2") {
			secondRow1 = l
		}
	}

	if !strings.HasPrefix(firstRow0, "> ") {
		t.Errorf("expected task-1 marked selected when index=0, got %q", firstRow0)
	}
	if !strings.HasPrefix(firstRow1, "  ") || strings.HasPrefix(firstRow1, "> ") {
		t.Errorf("expected task-2 unmarked when index=0, got %q", firstRow1)
	}
	if !strings.HasPrefix(secondRow1, "> ") {
		t.Errorf("expected task-2 marked selected when index=1, got %q", secondRow1)
	}
	if strings.HasPrefix(secondRow0, "> ") {
		t.Errorf("expected task-1 unmarked when index=1, got %q", secondRow0)
	}
}

func TestRenderTaskList_ContainsTaskFields(t *testing.T) {
	lines := RenderTaskList(fixtureTasks(), 0)
	joined := strings.Join(lines, "\n")
	for _, want := range []string{"task-1", "task-2", "Fix auth", "Fix timeout", "stopped", "active", "commits=1", "commits=0"} {
		if !strings.Contains(joined, want) {
			t.Errorf("expected task list output to contain %q, got:\n%s", want, joined)
		}
	}
}
