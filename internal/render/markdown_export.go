package render

import (
	"fmt"
	"io"
	"time"

	"vision/internal/query"
)

// ExportMarkdown writes set as a readable Markdown report: task metadata,
// an ordered timeline, session/command summaries, workspace change labels
// (with attribution), commit links, raw blob references, and a
// limitations section. It is a presentation of the same query result
// ExportJSON serializes, not a rewritten forensic record, and performs no
// mutation.
func ExportMarkdown(w io.Writer, set *query.EvidenceSet) error {
	writeMarkdownHeader(w, set)
	writeMarkdownTimeline(w, set.Events)
	writeMarkdownSessions(w, set.Sessions)
	writeMarkdownWorkspaceChanges(w, set.WorkspaceChanges)
	writeMarkdownCommits(w, set.Commits)
	writeMarkdownLimitations(w, set.Limitations)
	return nil
}

func writeMarkdownHeader(w io.Writer, set *query.EvidenceSet) {
	if set.Task == nil {
		fmt.Fprintf(w, "# Vision Evidence Export\n\n")
		fmt.Fprintf(w, "- Repository: `%s`\n\n", set.RepositoryID)
		return
	}
	t := set.Task
	fmt.Fprintf(w, "# Task: %s\n\n", t.Title)
	fmt.Fprintf(w, "- Repository: `%s`\n", set.RepositoryID)
	fmt.Fprintf(w, "- Task ID: `%s`\n", t.TaskID)
	fmt.Fprintf(w, "- State: `%s`\n", t.State)
	fmt.Fprintf(w, "- Started at: %s\n", FormatLocal(t.StartedAt, time.RFC3339))
	if t.StoppedAt != nil {
		fmt.Fprintf(w, "- Stopped at: %s\n", FormatLocal(*t.StoppedAt, time.RFC3339))
	}
	fmt.Fprintln(w)
}

func writeMarkdownTimeline(w io.Writer, entries []query.TimelineEntry) {
	fmt.Fprintln(w, "## Timeline")
	fmt.Fprintln(w)
	if len(entries) == 0 {
		fmt.Fprintln(w, "No events recorded.")
		fmt.Fprintln(w)
		return
	}
	for _, entry := range entries {
		e := entry.Event
		category := ClassifyEvent(e.EventType)
		fmt.Fprintf(w, "- `%s` **%s** _[%s]_ actor=%s status=%s (`%s`)",
			FormatLocal(e.Timestamp, time.RFC3339Nano), e.EventType, category, e.Actor, e.Status, e.EventID)
		if e.TaskID != nil {
			fmt.Fprintf(w, " task=`%s`", *e.TaskID)
		}
		if e.SessionID != nil {
			fmt.Fprintf(w, " session=`%s`", *e.SessionID)
		}
		fmt.Fprintln(w)
		if e.BlobDigest != nil {
			fmt.Fprintf(w, "  - %s: raw blob `sha256:%s`\n", CategoryRawEvidence, *e.BlobDigest)
		}
	}
	fmt.Fprintln(w)
}

func writeMarkdownSessions(w io.Writer, sessions []query.Session) {
	fmt.Fprintln(w, "## Sessions")
	fmt.Fprintln(w)
	if len(sessions) == 0 {
		fmt.Fprintln(w, "No sessions recorded.")
		fmt.Fprintln(w)
		return
	}
	for _, s := range sessions {
		exit := "—"
		if s.ExitCode != nil {
			exit = fmt.Sprintf("%d", *s.ExitCode)
		}
		ended := "—"
		if s.EndedAt != nil {
			ended = FormatLocal(*s.EndedAt, time.RFC3339)
		}
		fmt.Fprintf(w, "- `%s` command=`%s` started=%s ended=%s exit=%s\n",
			s.SessionID, s.Command, FormatLocal(s.StartedAt, time.RFC3339), ended, exit)
		if s.PTYBlobDigest != nil {
			fmt.Fprintf(w, "  - %s: raw transcript `sha256:%s`\n", CategoryRawEvidence, *s.PTYBlobDigest)
		}
	}
	fmt.Fprintln(w)
}

func writeMarkdownWorkspaceChanges(w io.Writer, changes []query.WorkspaceChange) {
	fmt.Fprintln(w, "## Workspace Changes (derived observation)")
	fmt.Fprintln(w)
	if len(changes) == 0 {
		fmt.Fprintln(w, "No workspace changes recorded.")
		fmt.Fprintln(w)
		return
	}
	for _, c := range changes {
		fmt.Fprintf(w, "- `%s` **%s** _(%s)_ `%s`\n",
			FormatLocal(c.CapturedAt, time.RFC3339), c.ChangeType, c.Attribution, c.Path)
	}
	fmt.Fprintln(w)
}

func writeMarkdownCommits(w io.Writer, commits []query.Commit) {
	fmt.Fprintln(w, "## Commits")
	fmt.Fprintln(w)
	if len(commits) == 0 {
		fmt.Fprintln(w, "No linked commits.")
		fmt.Fprintln(w)
		return
	}
	for _, c := range commits {
		fmt.Fprintf(w, "- `%s` branch=`%s` committed=%s linked=%s\n",
			c.CommitSHA, c.Branch, FormatLocal(c.CommittedAt, time.RFC3339), FormatLocal(c.LinkedAt, time.RFC3339))
	}
	fmt.Fprintln(w)
}

func writeMarkdownLimitations(w io.Writer, limitations []query.Limitation) {
	fmt.Fprintln(w, "## Limitations")
	fmt.Fprintln(w)
	if len(limitations) == 0 {
		fmt.Fprintln(w, "None.")
		return
	}
	for _, l := range limitations {
		fmt.Fprintf(w, "- **%s**: %s\n", l.Kind, l.Detail)
	}
}
