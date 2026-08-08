package render

import (
	"fmt"
	"io"
	"time"

	"vision/internal/query"
)

// RenderTimeline writes a human-readable chronological listing of entries
// (already ordered by the query layer), then an explicit Limitations
// section if any were reported. Each line names the event's evidence
// category (see classify.go) so raw evidence, structured enrichment,
// derived observation, and Vision's own lifecycle observations are never
// visually conflated. The colored parameter controls whether ANSI styling
// is emitted; all output is readable in plain text when colored=false.
func RenderTimeline(w io.Writer, entries []query.TimelineEntry, limitations []query.Limitation, colored bool) {
	if len(entries) == 0 {
		fmt.Fprintln(w, "No events recorded.")
	}
	for _, entry := range entries {
		writeTimelineEntry(w, entry, colored)
	}
	writeLimitations(w, limitations, colored)
}

// RenderSearch writes search results for queryText in the same format as
// RenderTimeline, with an explicit header naming the query and match count
// so an empty result is unambiguous rather than looking like a rendering
// failure.
func RenderSearch(w io.Writer, queryText string, entries []query.TimelineEntry, colored bool) {
	fmt.Fprintf(w, "Search results for %q: %d match(es)\n\n", queryText, len(entries))
	if len(entries) == 0 {
		return
	}
	for _, entry := range entries {
		writeTimelineEntry(w, entry, colored)
	}
}

// RenderHistory writes one line per task, in the order History already
// returned (started_at ASC, task_id ASC tie-break), naming its lifecycle
// state and linked-commit count.
func RenderHistory(w io.Writer, summaries []query.TaskSummary, colored bool) {
	if len(summaries) == 0 {
		fmt.Fprintln(w, "No tasks recorded.")
		return
	}
	for _, s := range summaries {
		stopped := "—"
		if s.Task.StoppedAt != nil {
			stopped = FormatLocal(*s.Task.StoppedAt, time.RFC3339)
		}
		fmt.Fprintf(w, "%s  %-8s  started=%s stopped=%s  commits=%d  %q\n",
			s.Task.TaskID, s.Task.State, FormatLocal(s.Task.StartedAt, time.RFC3339), stopped, s.CommitCount, s.Task.Title)
	}
}

// RenderInspect writes the full EvidenceSet for one task or commit: task
// metadata, the ordered timeline, session summaries, workspace change
// labels, commit links, and limitations. It is the CLI presentation of the
// exact same EvidenceSet the JSON and Markdown exporters consume.
func RenderInspect(w io.Writer, set *query.EvidenceSet, colored bool) {
	if set.Task != nil {
		t := set.Task
		fmt.Fprintf(w, "Task:       %s\n", t.Title)
		fmt.Fprintf(w, "ID:         %s\n", t.TaskID)
		fmt.Fprintf(w, "State:      %s\n", t.State)
		fmt.Fprintf(w, "Started at: %s\n", FormatLocal(t.StartedAt, time.RFC3339))
		if t.StoppedAt != nil {
			fmt.Fprintf(w, "Stopped at: %s\n", FormatLocal(*t.StoppedAt, time.RFC3339))
		}
	} else {
		fmt.Fprintln(w, "No task associated with this evidence.")
	}
	fmt.Fprintln(w)

	fmt.Fprintln(w, StyledBold("== Timeline ==", colored))
	if len(set.Events) == 0 {
		fmt.Fprintln(w, "No events recorded.")
	}
	for _, entry := range set.Events {
		writeTimelineEntry(w, entry, colored)
	}
	fmt.Fprintln(w)

	fmt.Fprintln(w, StyledBold("== Sessions ==", colored))
	if len(set.Sessions) == 0 {
		fmt.Fprintln(w, "No sessions recorded.")
	}
	for _, s := range set.Sessions {
		writeSession(w, s, colored)
	}
	fmt.Fprintln(w)

	fmt.Fprintln(w, StyledBold("== Workspace Changes (derived observation) ==", colored))
	if len(set.WorkspaceChanges) == 0 {
		fmt.Fprintln(w, "No workspace changes recorded.")
	}
	for _, c := range set.WorkspaceChanges {
		fmt.Fprintf(w, "%s  %-8s  %-18s  %s\n", FormatLocal(c.CapturedAt, time.RFC3339), c.ChangeType, c.Attribution, c.Path)
	}
	fmt.Fprintln(w)

	fmt.Fprintln(w, StyledBold("== Commits ==", colored))
	if len(set.Commits) == 0 {
		fmt.Fprintln(w, "No linked commits.")
	}
	for _, c := range set.Commits {
		fmt.Fprintf(w, "%s  branch=%s  committed=%s  linked=%s\n",
			c.CommitSHA, c.Branch, FormatLocal(c.CommittedAt, time.RFC3339), FormatLocal(c.LinkedAt, time.RFC3339))
	}
	fmt.Fprintln(w)

	writeLimitations(w, set.Limitations, colored)
}

// writeTimelineEntry writes one event's line, tagged with its evidence
// category, followed by an indented raw-evidence reference line whenever
// the event carries a blob_digest (the original raw payload or diff,
// preserved separately from this normalized row).
func writeTimelineEntry(w io.Writer, entry query.TimelineEntry, colored bool) {
	e := entry.Event
	category := ClassifyEvent(e.EventType)
	label := StyledCategoryLabel(category, fmt.Sprintf("[%s]", category), colored)

	fmt.Fprintf(w, "%s  %s %-22s actor=%-8s status=%-9s event_id=%s",
		FormatLocal(e.Timestamp, time.RFC3339Nano), label, e.EventType, e.Actor, e.Status, e.EventID)
	if e.TaskID != nil {
		fmt.Fprintf(w, " task_id=%s", *e.TaskID)
		if entry.TaskTitle != nil {
			fmt.Fprintf(w, " (%q)", *entry.TaskTitle)
		}
	}
	if e.SessionID != nil {
		fmt.Fprintf(w, " session_id=%s", *e.SessionID)
	}
	fmt.Fprintln(w)

	if e.BlobDigest != nil {
		rawLabel := StyledCategoryLabel(CategoryRawEvidence, string(CategoryRawEvidence), colored)
		fmt.Fprintf(w, "    %s: blob sha256:%s\n", rawLabel, *e.BlobDigest)
	}
}

// writeSession writes one session summary line, plus its raw PTY transcript
// reference (CategoryRawEvidence) when a transcript blob digest was
// persisted.
func writeSession(w io.Writer, s query.Session, colored bool) {
	exit := "—"
	if s.ExitCode != nil {
		exit = fmt.Sprintf("%d", *s.ExitCode)
	}
	ended := "—"
	if s.EndedAt != nil {
		ended = FormatLocal(*s.EndedAt, time.RFC3339)
	}
	fmt.Fprintf(w, "%s  command=%q started=%s ended=%s exit=%s\n",
		s.SessionID, s.Command, FormatLocal(s.StartedAt, time.RFC3339), ended, exit)
	if s.PTYBlobDigest != nil {
		rawLabel := StyledCategoryLabel(CategoryRawEvidence, string(CategoryRawEvidence), colored)
		fmt.Fprintf(w, "    %s: raw transcript blob sha256:%s\n", rawLabel, *s.PTYBlobDigest)
	}
}

// writeLimitations writes an explicit "Limitations" section. It always
// prints the section header, even when empty, so its absence in output
// never has to be interpreted as "limitations were not checked."
func writeLimitations(w io.Writer, limitations []query.Limitation, colored bool) {
	fmt.Fprintln(w, StyledBold("== Limitations ==", colored))
	if len(limitations) == 0 {
		fmt.Fprintln(w, "None.")
		return
	}
	for _, l := range limitations {
		fmt.Fprintf(w, "- [%s] %s\n", l.Kind, l.Detail)
	}
}
