package tui

import (
	"fmt"

	"vision/internal/query"
	"vision/internal/recorder"
	"vision/internal/render"
)

// RenderTimelineScreen produces one task's timeline screen: task metadata,
// then the same four sections and ordering as `vision inspect`/RenderInspect
// (events, sessions, workspace changes, commits) and an explicit
// Limitations section. The row at rows[selected] (if any) is marked with
// reverse video (and "> " for NO_COLOR) so keyboard navigation is visible.
// The color parameter controls whether ANSI styling is emitted; all rendering
// is readable in plain text when color=false.
func RenderTimelineScreen(set *query.EvidenceSet, rows []Row, selected int, color bool) []string {
	if set == nil {
		return []string{"No task selected."}
	}

	var selRow Row
	hasSel := selected >= 0 && selected < len(rows)
	if hasSel {
		selRow = rows[selected]
	}

	var lines []string
	lines = append(lines, render.StyledBold(taskHeaderLine(set), color))
	lines = append(lines, "(up/down or j/k to move, enter for detail, esc back, q to quit)", "")

	lines = append(lines, render.StyledBold("Events", color))
	if len(set.Events) == 0 {
		lines = append(lines, "No events recorded.")
	}
	for i, e := range set.Events {
		isSelected := hasSel && selRow.Kind == RowEvent && selRow.Index == i
		lines = append(lines, formatEventLine(e, isSelected, color))
	}
	lines = append(lines, "")

	lines = append(lines, render.StyledBold("Sessions", color))
	if len(set.Sessions) == 0 {
		lines = append(lines, "No sessions recorded.")
	}
	for i, s := range set.Sessions {
		isSelected := hasSel && selRow.Kind == RowSession && selRow.Index == i
		lines = append(lines, formatSessionLine(s, isSelected, color))
	}
	lines = append(lines, "")

	lines = append(lines, render.StyledBold("Workspace Changes", color))
	if len(set.WorkspaceChanges) == 0 {
		lines = append(lines, "No workspace changes recorded.")
	}
	for i, c := range set.WorkspaceChanges {
		isSelected := hasSel && selRow.Kind == RowWorkspaceChange && selRow.Index == i
		lines = append(lines, formatWorkspaceChangeLine(c, isSelected, color))
	}
	lines = append(lines, "")

	lines = append(lines, render.StyledBold("Commits", color))
	if len(set.Commits) == 0 {
		lines = append(lines, "No linked commits.")
	}
	for i, c := range set.Commits {
		isSelected := hasSel && selRow.Kind == RowCommit && selRow.Index == i
		lines = append(lines, formatCommitLine(c, isSelected, color))
	}
	lines = append(lines, "")

	lines = append(lines, formatLimitations(set.Limitations, color)...)
	return lines
}

// taskHeaderLine renders the timeline screen's task-identity line, or an
// explicit statement that no task is associated (an unassociated-commit
// EvidenceSet).
func taskHeaderLine(set *query.EvidenceSet) string {
	if set.Task == nil {
		return "No task associated with this evidence."
	}
	t := set.Task
	return fmt.Sprintf("Task: %q", t.Title)
}

// formatEventLine renders one timeline event as a human-readable summary.
// Time-of-day, category badge, and a human summary of what happened.
// IDs are omitted (they're in the detail view). If isSelected, applies
// reverse video or selection marker depending on color mode.
//
// Fragment-level coloring (the badge, the dim blob suffix) is only applied
// when the row is NOT selected: reverse-wrapping a line that already
// contains a Style.Render'd fragment would have that fragment's own trailing
// reset cancel the outer reverse partway through the line (see
// render.StyledReverse's doc comment) — reverse video alone is already a
// sufficient, stronger selection signal, so fragment color is dropped rather
// than fought with.
func formatEventLine(entry query.TimelineEntry, isSelected bool, color bool) string {
	e := entry.Event
	category := render.ClassifyEvent(e.EventType)
	fragmentColor := color && !isSelected
	badge := render.CategoryBadge(category, fragmentColor)
	timeStr := render.FormatLocal(e.Timestamp, "15:04:05")

	var payload map[string]any
	if e.Payload != nil {
		payload, _ = e.Payload.(map[string]any)
	}
	summary := eventSummary(e.EventType, payload)

	line := fmt.Sprintf("%s  %s  %s", timeStr, badge, summary)
	if e.BlobDigest != nil {
		line += render.StyledDim(" [blob]", fragmentColor)
	}

	if isSelected {
		if color {
			line = render.StyledReverse(line, color)
		} else {
			line = "> " + line
		}
	} else {
		// Monochrome: prepend spaces for non-selected rows so alignment is consistent.
		line = "  " + line
	}

	return line
}

// formatSessionLine renders one session summary: command and exit code.
func formatSessionLine(s query.Session, isSelected bool, color bool) string {
	exit := "—"
	if s.ExitCode != nil {
		exit = fmt.Sprintf("%d", *s.ExitCode)
	}

	fragmentColor := color && !isSelected
	timeStr := render.FormatLocal(s.StartedAt, "15:04:05")
	line := fmt.Sprintf("%s  Session: %s (exit %s)", timeStr, s.Command, exit)
	if s.PTYBlobDigest != nil {
		line += render.StyledDim(" [pty blob]", fragmentColor)
	}

	if isSelected {
		if color {
			line = render.StyledReverse(line, color)
		} else {
			line = "> " + line
		}
	} else {
		line = "  " + line
	}

	return line
}

// formatWorkspaceChangeLine renders one derived workspace-change observation.
func formatWorkspaceChangeLine(c query.WorkspaceChange, isSelected bool, color bool) string {
	fragmentColor := color && !isSelected
	timeStr := render.FormatLocal(c.CapturedAt, "15:04:05")
	line := fmt.Sprintf("%s  %s: %s", timeStr, c.ChangeType, c.Path)

	// Append attribution in dim if it's "unattributed" (session-associated is the common case).
	if c.Attribution != "session-associated" {
		line += render.StyledDim(fmt.Sprintf(" (%s)", c.Attribution), fragmentColor)
	}

	if isSelected {
		if color {
			line = render.StyledReverse(line, color)
		} else {
			line = "> " + line
		}
	} else {
		line = "  " + line
	}

	return line
}

// formatCommitLine renders one linked commit.
func formatCommitLine(c query.Commit, isSelected bool, color bool) string {
	sha := c.CommitSHA
	if len(sha) > 7 {
		sha = sha[:7]
	}
	line := fmt.Sprintf("%s  on %s", sha, c.Branch)

	if isSelected {
		if color {
			line = render.StyledReverse(line, color)
		} else {
			line = "> " + line
		}
	} else {
		line = "  " + line
	}

	return line
}

// formatLimitations renders the Limitations section.
func formatLimitations(limitations []query.Limitation, color bool) []string {
	lines := []string{render.StyledBold("Limitations", color)}
	if len(limitations) == 0 {
		return append(lines, "None.")
	}
	for _, l := range limitations {
		lines = append(lines, fmt.Sprintf("- %s: %s", l.Kind, l.Detail))
	}
	return lines
}

// eventSummary produces a human-readable summary of an event, based on its
// type and payload. For unrecognized types, returns the raw event_type.
func eventSummary(eventType string, payload map[string]any) string {
	switch eventType {
	case recorder.EventTaskStarted:
		return "Task started"
	case recorder.EventTaskStopped:
		return "Task stopped"
	case recorder.EventSessionStarted:
		return "Session started"
	case recorder.EventSessionEnded:
		return "Session ended"
	case recorder.EventCommandStarted:
		if cmd, ok := payload["command"].(string); ok && cmd != "" {
			return fmt.Sprintf("Command: %s", cmd)
		}
		return "Command started"
	case recorder.EventCommandFinished:
		exit := "?"
		if e, ok := payload["exit_code"].(float64); ok {
			exit = fmt.Sprintf("%.0f", e)
		}
		duration := ""
		if ms, ok := payload["duration_ms"].(float64); ok {
			duration = fmt.Sprintf(", %s", durationHuman(int64(ms)))
		}
		return fmt.Sprintf("Command finished (exit %s%s)", exit, duration)
	case recorder.EventPromptSubmitted:
		if prompt, ok := payload["text"].(string); ok && prompt != "" {
			return fmt.Sprintf("Prompt: %q", truncatePrompt(prompt, 50))
		}
		return "Prompt submitted"
	case recorder.EventToolPreUse:
		if tool, ok := payload["tool_name"].(string); ok && tool != "" {
			return fmt.Sprintf("%s starting", tool)
		}
		return "Tool pre-use"
	case recorder.EventToolPostUse:
		tool, path := toolAndPath(payload)
		if tool == "" {
			return "Tool post-use"
		}
		if path != "" {
			return fmt.Sprintf("%s → %s", tool, path)
		}
		return fmt.Sprintf("%s finished", tool)
	case recorder.EventHookFileChanged:
		tool, path := toolAndPath(payload)
		if tool == "" {
			return "File changed"
		}
		if path != "" {
			return fmt.Sprintf("%s → %s", tool, path)
		}
		return fmt.Sprintf("%s changed a file", tool)
	case recorder.EventToolFailure:
		if tool, ok := payload["tool_name"].(string); ok && tool != "" {
			exit := "?"
			if resp, ok := payload["tool_response"].(map[string]any); ok {
				if e, ok := resp["exit_code"].(float64); ok {
					exit = fmt.Sprintf("%.0f", e)
				}
			}
			return fmt.Sprintf("%s failed (exit %s)", tool, exit)
		}
		return "Tool failed"
	case recorder.EventFileChange:
		if ct, ok := payload["change_type"].(string); ok && ct != "" {
			return fmt.Sprintf("%s file", ct)
		}
		return "File changed"
	case recorder.EventWorkspaceSnapshot:
		return "Snapshot"
	case recorder.EventCommitCreated:
		return "Commit created"
	case recorder.EventPermissionDecision:
		if tool, ok := payload["tool_name"].(string); ok && tool != "" {
			return fmt.Sprintf("Permission: %s", tool)
		}
		return "Permission decision"
	case recorder.EventHookUnknown:
		return "Unknown hook event"
	default:
		return eventType
	}
}

// truncatePrompt truncates a prompt to maxLen characters, appending "…" if needed.
func truncatePrompt(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	// Truncate at maxLen-1 to leave room for the ellipsis.
	return s[:maxLen-1] + "…"
}

// toolAndPath extracts a hook payload's tool_name and, if present,
// tool_input.file_path — the shared shape between tool_post_use and
// hook_file_changed payloads (Normalize doesn't strip fields, so
// hook_file_changed carries the same tool_input as the PostToolUse hook it
// was derived from). Returns empty strings for either field that's absent.
func toolAndPath(payload map[string]any) (tool, path string) {
	tool, _ = payload["tool_name"].(string)
	if input, ok := payload["tool_input"].(map[string]any); ok {
		path, _ = input["file_path"].(string)
	}
	return tool, path
}
