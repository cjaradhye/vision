package tui

import (
	"encoding/json"
	"fmt"
	"time"

	"vision/internal/query"
	"vision/internal/render"
	"vision/internal/repository"
)

// RenderDetail produces the full detail screen for one selected timeline
// row: an event's raw transcript/hook-JSON blob reference and full payload,
// a session's command/exit/raw-transcript reference, a workspace change's
// file attribution, or a commit's SHA/branch/task association — reusing the
// exact same EvidenceSet query.InspectTask/InspectCommit already loaded, so
// no additional query is performed just to show detail. The color parameter
// controls ANSI styling; all detail is readable without it.
func RenderDetail(set *query.EvidenceSet, row Row, color bool) []string {
	header := []string{"(esc to go back, q to quit)", ""}

	if set == nil {
		return append(header, "Nothing selected.")
	}

	switch row.Kind {
	case RowEvent:
		if row.Index < 0 || row.Index >= len(set.Events) {
			return append(header, "No event at this position.")
		}
		return append(header, renderEventDetail(set.Events[row.Index], color)...)
	case RowSession:
		if row.Index < 0 || row.Index >= len(set.Sessions) {
			return append(header, "No session at this position.")
		}
		return append(header, renderSessionDetail(set.Sessions[row.Index], color)...)
	case RowWorkspaceChange:
		if row.Index < 0 || row.Index >= len(set.WorkspaceChanges) {
			return append(header, "No workspace change at this position.")
		}
		return append(header, renderWorkspaceChangeDetail(set.WorkspaceChanges[row.Index], color)...)
	case RowCommit:
		if row.Index < 0 || row.Index >= len(set.Commits) {
			return append(header, "No commit at this position.")
		}
		return append(header, renderCommitDetail(set.Commits[row.Index], set.Task, color)...)
	default:
		return append(header, "Nothing selected.")
	}
}

func renderEventDetail(entry query.TimelineEntry, color bool) []string {
	e := entry.Event
	category := render.ClassifyEvent(e.EventType)

	lines := []string{
		"== Event ==",
		fmt.Sprintf("event_id:   %s", e.EventID),
		fmt.Sprintf("category:   %s", category),
		fmt.Sprintf("event_type: %s", e.EventType),
		fmt.Sprintf("actor:      %s", e.Actor),
		fmt.Sprintf("status:     %s", e.Status),
		fmt.Sprintf("timestamp:  %s", render.FormatLocal(e.Timestamp, time.RFC3339Nano)),
	}
	if e.TaskID != nil {
		line := fmt.Sprintf("task_id:    %s", *e.TaskID)
		if entry.TaskTitle != nil {
			line += fmt.Sprintf(" (%q)", *entry.TaskTitle)
		}
		lines = append(lines, line)
	}
	if e.SessionID != nil {
		line := fmt.Sprintf("session_id: %s", *e.SessionID)
		if entry.SessionCommand != nil {
			line += fmt.Sprintf(" (%q)", *entry.SessionCommand)
		}
		lines = append(lines, line)
	}
	if e.BlobDigest != nil {
		lines = append(lines, fmt.Sprintf("%s: raw blob sha256:%s", render.CategoryRawEvidence, *e.BlobDigest))
	}

	lines = append(lines, "", "payload:")
	if e.Payload == nil {
		lines = append(lines, "  (none)")
	} else if encoded, err := json.MarshalIndent(e.Payload, "  ", "  "); err == nil {
		lines = append(lines, "  "+string(encoded))
	} else {
		lines = append(lines, fmt.Sprintf("  (unrenderable payload: %v)", err))
	}
	return lines
}

func renderSessionDetail(s query.Session, color bool) []string {
	exit := "—"
	if s.ExitCode != nil {
		exit = fmt.Sprintf("%d", *s.ExitCode)
	}
	ended := "—"
	if s.EndedAt != nil {
		ended = render.FormatLocal(*s.EndedAt, time.RFC3339)
	}
	lines := []string{
		"== Session ==",
		fmt.Sprintf("session_id: %s", s.SessionID),
		fmt.Sprintf("command:    %q", s.Command),
		fmt.Sprintf("started_at: %s", render.FormatLocal(s.StartedAt, time.RFC3339)),
		fmt.Sprintf("ended_at:   %s", ended),
		fmt.Sprintf("exit_code:  %s", exit),
	}
	if s.TaskID != nil {
		lines = append(lines, fmt.Sprintf("task_id:    %s", *s.TaskID))
	}
	if s.TerminalSize != nil {
		lines = append(lines, fmt.Sprintf("terminal:   %dx%d", s.TerminalSize.Cols, s.TerminalSize.Rows))
	}
	if s.PTYBlobDigest != nil {
		lines = append(lines, fmt.Sprintf("%s: raw transcript blob sha256:%s", render.CategoryRawEvidence, *s.PTYBlobDigest))
	} else {
		lines = append(lines, "(no raw transcript blob persisted for this session)")
	}
	return lines
}

func renderWorkspaceChangeDetail(c query.WorkspaceChange, color bool) []string {
	lines := []string{
		"== Workspace Change (derived observation) ==",
		fmt.Sprintf("snapshot_id: %s", c.SnapshotID),
		fmt.Sprintf("path:        %s", c.Path),
		fmt.Sprintf("change_type: %s", c.ChangeType),
		fmt.Sprintf("attribution: %s", c.Attribution),
		fmt.Sprintf("captured_at: %s", render.FormatLocal(c.CapturedAt, time.RFC3339)),
	}
	if c.TaskID != nil {
		lines = append(lines, fmt.Sprintf("task_id:     %s", *c.TaskID))
	}
	if c.SessionID != nil {
		lines = append(lines, fmt.Sprintf("session_id:  %s", *c.SessionID))
	}
	if c.BeforeDigest != nil {
		lines = append(lines, fmt.Sprintf("%s: before blob sha256:%s", render.CategoryRawEvidence, *c.BeforeDigest))
	}
	if c.AfterDigest != nil {
		lines = append(lines, fmt.Sprintf("%s: after blob sha256:%s", render.CategoryRawEvidence, *c.AfterDigest))
	}
	return lines
}

func renderCommitDetail(c query.Commit, task *repository.Task, color bool) []string {
	lines := []string{
		"== Commit ==",
		fmt.Sprintf("commit_sha:  %s", c.CommitSHA),
		fmt.Sprintf("branch:      %s", c.Branch),
		fmt.Sprintf("committed:   %s", render.FormatLocal(c.CommittedAt, time.RFC3339)),
		fmt.Sprintf("linked_at:   %s", render.FormatLocal(c.LinkedAt, time.RFC3339)),
	}
	if c.TaskID != nil {
		line := fmt.Sprintf("task_id:     %s", *c.TaskID)
		if task != nil && task.Title != "" {
			line += fmt.Sprintf(" (%q)", task.Title)
		}
		lines = append(lines, line)
	} else {
		lines = append(lines, "task_id:     (unassociated: no task was active when this commit was linked)")
	}
	return lines
}
