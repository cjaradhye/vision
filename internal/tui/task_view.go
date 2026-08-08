package tui

import (
	"fmt"
	"time"

	"vision/internal/query"
	"vision/internal/render"
)

// RenderTaskList produces the task-list screen's lines: a header, one line
// per task (marked with "> " when selected, or reverse video if color is
// enabled), in the exact order and with the exact fields query.History already
// returned (started_at ASC, task_id ASC), matching `vision history`'s
// presentation. When there are no recorded tasks, it renders an explicit empty
// state. The color parameter controls ANSI styling; the list is readable
// without it.
func RenderTaskList(tasks []query.TaskSummary, selected int, color bool) []string {
	lines := []string{
		render.StyledBold("Vision — Tasks", color),
		"(up/down or j/k to move, enter to view timeline, q to quit)",
		"",
	}

	if len(tasks) == 0 {
		lines = append(lines, "No tasks recorded.")
		return lines
	}

	for i, s := range tasks {
		stopped := "—"
		if s.Task.StoppedAt != nil {
			stopped = render.FormatLocal(*s.Task.StoppedAt, time.RFC3339)
		}
		line := fmt.Sprintf("%s  %-8s  started=%s stopped=%s  commits=%d  %q",
			s.Task.TaskID, s.Task.State, render.FormatLocal(s.Task.StartedAt, time.RFC3339), stopped, s.CommitCount, s.Task.Title)

		if i == selected {
			if color {
				line = render.StyledReverse(line, color)
			} else {
				line = "> " + line
			}
		} else {
			line = "  " + line
		}

		lines = append(lines, line)
	}
	return lines
}
