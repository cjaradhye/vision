package tui

import (
	"fmt"
	"time"

	"vision/internal/query"
)

// RenderTaskList produces the task-list screen's lines: a header, one line
// per task (marked with "> " when selected), in the exact order and with
// the exact fields query.History already returned (started_at ASC,
// task_id ASC), matching `vision history`'s presentation
// (query-export-contract.md: "same ordering and source/enrichment labels as
// CLI and export"). When there are no recorded tasks, it renders an
// explicit empty state instead of an empty list (capabilities/
// 08-read-only-tui.md's Acceptance Scenario 3).
func RenderTaskList(tasks []query.TaskSummary, selected int) []string {
	lines := []string{
		"Vision — Tasks",
		"(up/down or j/k to move, enter to view timeline, q to quit)",
		"",
	}

	if len(tasks) == 0 {
		lines = append(lines, "No tasks recorded.")
		return lines
	}

	for i, s := range tasks {
		marker := "  "
		if i == selected {
			marker = "> "
		}
		stopped := "—"
		if s.Task.StoppedAt != nil {
			stopped = s.Task.StoppedAt.UTC().Format(time.RFC3339)
		}
		lines = append(lines, fmt.Sprintf("%s%s  %-8s  started=%s stopped=%s  commits=%d  %q",
			marker, s.Task.TaskID, s.Task.State, s.Task.StartedAt.UTC().Format(time.RFC3339), stopped, s.CommitCount, s.Task.Title))
	}
	return lines
}
