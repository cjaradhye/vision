package render

import (
	"database/sql"
	"fmt"
	"io"

	"vision/internal/query"
)

// RunTimeline resolves the shared query layer's Timeline for repositoryID
// (optionally narrowed to taskID) and writes its CLI rendering to w. It
// performs no mutation: it only reads and renders already-recorded
// evidence, per contracts/cli-contract.md's read-command boundary rule.
// colored controls whether ANSI styling is emitted.
func RunTimeline(w io.Writer, db *sql.DB, repositoryID string, taskID *string, colored bool) error {
	entries, limitations, err := query.Timeline(db, repositoryID, query.Filter{TaskID: taskID})
	if err != nil {
		return fmt.Errorf("timeline: %w", err)
	}
	RenderTimeline(w, entries, limitations, colored)
	return nil
}

// RunInspect resolves target as either a task_id or a commit SHA/HEAD
// (task IDs are tried first, since they are unambiguous and never
// collide with a Git SHA's hex-digit shape) and writes the resulting
// EvidenceSet's CLI rendering to w. colored controls whether ANSI styling
// is emitted.
func RunInspect(w io.Writer, db *sql.DB, repositoryID, repoRoot, target string, colored bool) error {
	if set, err := query.InspectTask(db, repositoryID, target); err == nil {
		RenderInspect(w, set, colored)
		return nil
	}

	set, err := query.InspectCommit(db, repositoryID, repoRoot, target)
	if err != nil {
		return fmt.Errorf("inspect: %q is neither a known task_id nor a resolvable commit: %w", target, err)
	}
	RenderInspect(w, set, colored)
	return nil
}

// RunHistory resolves History for repositoryID and writes its CLI
// rendering to w. colored controls whether ANSI styling is emitted.
func RunHistory(w io.Writer, db *sql.DB, repositoryID string, colored bool) error {
	summaries, err := query.History(db, repositoryID)
	if err != nil {
		return fmt.Errorf("history: %w", err)
	}
	RenderHistory(w, summaries, colored)
	return nil
}

// RunSearch resolves Search for repositoryID and queryText and writes its
// CLI rendering to w. colored controls whether ANSI styling is emitted.
func RunSearch(w io.Writer, db *sql.DB, repositoryID, queryText string, colored bool) error {
	entries, err := query.Search(db, repositoryID, queryText)
	if err != nil {
		return fmt.Errorf("search: %w", err)
	}
	RenderSearch(w, queryText, entries, colored)
	return nil
}

// ExportFormat is one of the two export formats vision export accepts.
type ExportFormat string

const (
	ExportFormatJSON     ExportFormat = "json"
	ExportFormatMarkdown ExportFormat = "markdown"
)

// ErrUnknownExportFormat is returned by RunExport for any format other
// than "json" or "markdown".
var ErrUnknownExportFormat = fmt.Errorf("unknown export format (expected %q or %q)", ExportFormatJSON, ExportFormatMarkdown)

// RunExport builds the EvidenceSet for repositoryID (optionally scoped to
// taskID; the whole repository's evidence otherwise) and writes it to w in
// the requested format. It never mutates recorded evidence: a write
// failure on w (e.g. an unwritable --output path, surfaced by the caller
// before ever calling this) is the only way export can fail after the
// EvidenceSet is built.
func RunExport(w io.Writer, db *sql.DB, repositoryID string, taskID *string, format ExportFormat) error {
	set, err := buildExportEvidenceSet(db, repositoryID, taskID)
	if err != nil {
		return fmt.Errorf("export: %w", err)
	}

	switch format {
	case ExportFormatJSON:
		return ExportJSON(w, set)
	case ExportFormatMarkdown:
		return ExportMarkdown(w, set)
	default:
		return fmt.Errorf("export: %w: got %q", ErrUnknownExportFormat, format)
	}
}

// buildExportEvidenceSet resolves the EvidenceSet to export: InspectTask
// when scoped to one task, or a repository-wide EvidenceSet (every event,
// session, workspace change, and commit for repositoryID, with no Task
// set) otherwise.
func buildExportEvidenceSet(db *sql.DB, repositoryID string, taskID *string) (*query.EvidenceSet, error) {
	if taskID != nil {
		return query.InspectTask(db, repositoryID, *taskID)
	}
	return query.RepositoryEvidence(db, repositoryID)
}
