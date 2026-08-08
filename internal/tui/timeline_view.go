package tui

import (
	"fmt"
	"time"

	"vision/internal/query"
	"vision/internal/render"
)

// RenderTimelineScreen produces one task's timeline screen: task metadata,
// then the same four sections and ordering as `vision inspect`/RenderInspect
// (events, sessions, workspace changes, commits) and an explicit
// Limitations section, using internal/render.ClassifyEvent for the same
// evidence-category labels the CLI uses. The row at rows[selected] (if any)
// is marked with "> " so keyboard navigation is visible; every other row is
// marked with two leading spaces so columns stay aligned.
func RenderTimelineScreen(set *query.EvidenceSet, rows []Row, selected int) []string {
	if set == nil {
		return []string{"No task selected."}
	}

	var selRow Row
	hasSel := selected >= 0 && selected < len(rows)
	if hasSel {
		selRow = rows[selected]
	}

	var lines []string
	lines = append(lines, taskHeaderLine(set))
	lines = append(lines, "(up/down or j/k to move, enter for detail, esc back, q to quit)", "")

	lines = append(lines, "== Timeline ==")
	if len(set.Events) == 0 {
		lines = append(lines, "No events recorded.")
	}
	for i, e := range set.Events {
		lines = append(lines, rowMarker(hasSel, selRow, RowEvent, i)+formatEventLine(e))
	}
	lines = append(lines, "")

	lines = append(lines, "== Sessions ==")
	if len(set.Sessions) == 0 {
		lines = append(lines, "No sessions recorded.")
	}
	for i, s := range set.Sessions {
		lines = append(lines, rowMarker(hasSel, selRow, RowSession, i)+formatSessionLine(s))
	}
	lines = append(lines, "")

	lines = append(lines, "== Workspace Changes (derived observation) ==")
	if len(set.WorkspaceChanges) == 0 {
		lines = append(lines, "No workspace changes recorded.")
	}
	for i, c := range set.WorkspaceChanges {
		lines = append(lines, rowMarker(hasSel, selRow, RowWorkspaceChange, i)+formatWorkspaceChangeLine(c))
	}
	lines = append(lines, "")

	lines = append(lines, "== Commits ==")
	if len(set.Commits) == 0 {
		lines = append(lines, "No linked commits.")
	}
	for i, c := range set.Commits {
		lines = append(lines, rowMarker(hasSel, selRow, RowCommit, i)+formatCommitLine(c))
	}
	lines = append(lines, "")

	lines = append(lines, formatLimitations(set.Limitations)...)
	return lines
}

// taskHeaderLine renders the timeline screen's task-identity line, or an
// explicit statement that no task is associated (an unassociated-commit
// EvidenceSet), matching RenderInspect's same two cases.
func taskHeaderLine(set *query.EvidenceSet) string {
	if set.Task == nil {
		return "No task associated with this evidence."
	}
	t := set.Task
	return fmt.Sprintf("Task: %q  id=%s  state=%s  started=%s",
		t.Title, t.TaskID, t.State, t.StartedAt.UTC().Format(time.RFC3339))
}

// rowMarker returns "> " when (kind, index) is the currently selected row,
// or two spaces otherwise, so every row line stays aligned regardless of
// selection.
func rowMarker(hasSel bool, selRow Row, kind RowKind, index int) string {
	if hasSel && selRow.Kind == kind && selRow.Index == index {
		return "> "
	}
	return "  "
}

// formatEventLine renders one timeline event exactly like the CLI's
// writeTimelineEntry (internal/render/cli.go), collapsed onto a single line
// so it can be one selectable TUI row, including the raw-evidence blob
// reference inline when the event carries one.
func formatEventLine(entry query.TimelineEntry) string {
	e := entry.Event
	category := render.ClassifyEvent(e.EventType)

	line := fmt.Sprintf("%s  [%s] %-22s actor=%-8s status=%-9s event_id=%s",
		e.Timestamp.UTC().Format(time.RFC3339Nano), category, e.EventType, e.Actor, e.Status, e.EventID)
	if e.TaskID != nil {
		line += fmt.Sprintf(" task_id=%s", *e.TaskID)
		if entry.TaskTitle != nil {
			line += fmt.Sprintf(" (%q)", *entry.TaskTitle)
		}
	}
	if e.SessionID != nil {
		line += fmt.Sprintf(" session_id=%s", *e.SessionID)
	}
	if e.BlobDigest != nil {
		line += fmt.Sprintf("  [%s: blob sha256:%s]", render.CategoryRawEvidence, *e.BlobDigest)
	}
	return line
}

// formatSessionLine renders one session summary line, including its raw
// PTY transcript reference when a transcript blob digest was persisted,
// matching the CLI's writeSession.
func formatSessionLine(s query.Session) string {
	exit := "—"
	if s.ExitCode != nil {
		exit = fmt.Sprintf("%d", *s.ExitCode)
	}
	ended := "—"
	if s.EndedAt != nil {
		ended = s.EndedAt.UTC().Format(time.RFC3339)
	}
	line := fmt.Sprintf("%s  command=%q started=%s ended=%s exit=%s",
		s.SessionID, s.Command, s.StartedAt.UTC().Format(time.RFC3339), ended, exit)
	if s.PTYBlobDigest != nil {
		line += fmt.Sprintf("  [%s: raw transcript blob sha256:%s]", render.CategoryRawEvidence, *s.PTYBlobDigest)
	}
	return line
}

// formatWorkspaceChangeLine renders one derived workspace-change
// observation, matching the CLI's RenderInspect workspace-change line.
func formatWorkspaceChangeLine(c query.WorkspaceChange) string {
	return fmt.Sprintf("%s  %-8s  %-18s  %s",
		c.CapturedAt.UTC().Format(time.RFC3339), c.ChangeType, c.Attribution, c.Path)
}

// formatCommitLine renders one linked commit, matching the CLI's
// RenderInspect commit line.
func formatCommitLine(c query.Commit) string {
	return fmt.Sprintf("%s  branch=%s  committed=%s  linked=%s",
		c.CommitSHA, c.Branch, c.CommittedAt.UTC().Format(time.RFC3339), c.LinkedAt.UTC().Format(time.RFC3339))
}

// formatLimitations renders the same explicit, always-present Limitations
// section the CLI writes (writeLimitations), so its absence is never
// ambiguous with "limitations were not checked".
func formatLimitations(limitations []query.Limitation) []string {
	lines := []string{"== Limitations =="}
	if len(limitations) == 0 {
		return append(lines, "None.")
	}
	for _, l := range limitations {
		lines = append(lines, fmt.Sprintf("- [%s] %s", l.Kind, l.Detail))
	}
	return lines
}
