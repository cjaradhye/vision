package query

import (
	"database/sql"
	"strings"
)

// Search returns every event for repositoryID whose metadata or retained
// payload text matches queryText, plus every event directly identified by
// an exact task_id, session_id, event_id, or commit_sha match. Matching is
// case-insensitive substring search over event_type, actor, status, and
// payload_json (LIKE-based; no FTS5 dependency for this MVP). Results are
// ordered the same way Timeline orders them, so search results are stable
// and comparable across runs.
func Search(db *sql.DB, repositoryID, queryText string) ([]TimelineEntry, error) {
	needle := "%" + strings.ToLower(queryText) + "%"

	query := `SELECT event_id, repository_id, task_id, session_id, timestamp, sequence,
			actor, event_type, status, payload_json, blob_digest
		FROM events
		WHERE repository_id = ?
		AND (
			event_id = ?
			OR task_id = ?
			OR session_id = ?
			OR LOWER(event_type) LIKE ?
			OR LOWER(actor) LIKE ?
			OR LOWER(status) LIKE ?
			OR LOWER(payload_json) LIKE ?
			OR task_id IN (
				SELECT task_id FROM commit_links
				WHERE repository_id = ? AND commit_sha = ? AND task_id IS NOT NULL
			)
		)
		ORDER BY timestamp ASC, sequence ASC, event_id ASC`

	args := []any{
		repositoryID,
		queryText, queryText, queryText,
		needle, needle, needle, needle,
		repositoryID, queryText,
	}

	entries, _, err := loadEvents(db, query, args...)
	return entries, err
}
