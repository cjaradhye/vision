package query

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"vision/internal/recorder"
)

// Timeline returns every event for repositoryID, optionally narrowed by
// filter.TaskID, ordered deterministically by
// (timestamp ASC, sequence ASC, event_id ASC), plus any explicit
// limitations encountered while building the result (a corrupt payload row
// is skipped rather than aborting the whole query; a missing blob is
// reported, not silently dropped).
func Timeline(db *sql.DB, repositoryID string, filter Filter) ([]TimelineEntry, []Limitation, error) {
	query := `SELECT event_id, repository_id, task_id, session_id, timestamp, sequence,
			actor, event_type, status, payload_json, blob_digest
		FROM events
		WHERE repository_id = ?`
	args := []any{repositoryID}

	if filter.TaskID != nil {
		query += ` AND task_id = ?`
		args = append(args, *filter.TaskID)
	}

	query += ` ORDER BY timestamp ASC, sequence ASC, event_id ASC`

	return loadEvents(db, query, args...)
}

// loadEvents runs query (expected to select the events columns in the same
// order scanEventRow reads them), resolves each row into a TimelineEntry
// with its task/session context, and collects explicit Limitations for
// rows that can't be fully resolved. It never returns an error for a
// per-row problem: only a query-level failure (bad SQL, closed DB) is
// returned as an error.
func loadEvents(db *sql.DB, query string, args ...any) ([]TimelineEntry, []Limitation, error) {
	// Fully drain and close the row cursor before issuing any nested
	// lookups below (task title, session command, blob existence): the
	// store's single-connection pool (see storage.Open's SetMaxOpenConns(1))
	// means a second query issued while this cursor is still open would
	// block forever waiting for a connection the first query is still
	// holding, deadlocking the whole process rather than returning an
	// error.
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, nil, fmt.Errorf("query: load events: %w", err)
	}

	type rawRow struct {
		event     *recorder.Event
		payloadOK bool
	}
	var raw []rawRow
	for rows.Next() {
		event, payloadOK, scanErr := scanEventRow(rows)
		if scanErr != nil {
			rows.Close()
			return nil, nil, scanErr
		}
		raw = append(raw, rawRow{event: event, payloadOK: payloadOK})
	}
	rowsErr := rows.Err()
	rows.Close()
	if rowsErr != nil {
		return nil, nil, fmt.Errorf("query: load events: %w", rowsErr)
	}

	taskTitles := map[string]*string{}
	sessionCommands := map[string]*string{}

	var entries []TimelineEntry
	var limitations []Limitation

	for _, r := range raw {
		event := r.event
		if !r.payloadOK {
			eventID := event.EventID
			limitations = append(limitations, Limitation{
				Kind:    LimitationCorruptPayload,
				Detail:  fmt.Sprintf("event %s: payload_json could not be parsed and was skipped", event.EventID),
				EventID: &eventID,
			})
			continue
		}

		entry := TimelineEntry{Event: *event}

		if event.TaskID != nil {
			entry.TaskTitle = lookupTaskTitle(db, taskTitles, *event.TaskID)
		}
		if event.SessionID != nil {
			entry.SessionCommand = lookupSessionCommand(db, sessionCommands, *event.SessionID)
		}

		if event.BlobDigest != nil {
			if ok, checkErr := blobExists(db, *event.BlobDigest); checkErr == nil && !ok {
				eventID := event.EventID
				digest := *event.BlobDigest
				limitations = append(limitations, Limitation{
					Kind:    LimitationMissingBlob,
					Detail:  fmt.Sprintf("event %s: no blob persisted for digest %s", event.EventID, digest),
					EventID: &eventID,
					Digest:  &digest,
				})
			}
		}

		entries = append(entries, entry)
	}

	return entries, limitations, nil
}

// scanEventRow reads one events row into a recorder.Event. payloadOK is
// false when the row's payload_json could not be parsed; in that case
// event still carries every other field so callers can report a
// Limitation that identifies the specific event_id, rather than treating a
// single corrupt payload as a reason to abort the whole query
// (constitution's Safe Failure principle applied to read paths).
func scanEventRow(rows *sql.Rows) (event *recorder.Event, payloadOK bool, err error) {
	var (
		e            recorder.Event
		timestampStr string
		actor        string
		status       string
		payloadJSON  string
	)
	if err := rows.Scan(
		&e.EventID, &e.RepositoryID, &e.TaskID, &e.SessionID, &timestampStr, &e.Sequence,
		&actor, &e.EventType, &status, &payloadJSON, &e.BlobDigest,
	); err != nil {
		return nil, false, fmt.Errorf("query: scan event: %w", err)
	}

	ts, err := time.Parse(time.RFC3339Nano, timestampStr)
	if err != nil {
		return nil, false, fmt.Errorf("query: parse event timestamp %q: %w", timestampStr, err)
	}
	e.Timestamp = ts
	e.Actor = recorder.Actor(actor)
	e.Status = recorder.Status(status)

	var payload any
	if jsonErr := json.Unmarshal([]byte(payloadJSON), &payload); jsonErr != nil {
		// The row itself is otherwise valid (IDs, timestamp, ordering keys);
		// only its payload is unreadable. Return it with payloadOK=false so
		// the caller can record a Limitation and keep every other row.
		return &e, false, nil
	}
	e.Payload = payload

	return &e, true, nil
}

// blobExists reports whether digest has a persisted blobs row.
func blobExists(db *sql.DB, digest string) (bool, error) {
	var found string
	err := db.QueryRow(`SELECT digest FROM blobs WHERE digest = ?`, digest).Scan(&found)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// lookupTaskTitle resolves and caches a task's title for rendering
// convenience. A lookup failure (unknown task, closed DB) simply leaves the
// title unresolved (nil) rather than failing the whole query: task_id on
// the event remains the authoritative reference either way.
func lookupTaskTitle(db *sql.DB, cache map[string]*string, taskID string) *string {
	if title, ok := cache[taskID]; ok {
		return title
	}
	var title string
	err := db.QueryRow(`SELECT title FROM tasks WHERE task_id = ?`, taskID).Scan(&title)
	var result *string
	if err == nil {
		result = &title
	}
	cache[taskID] = result
	return result
}

// lookupSessionCommand resolves and caches a session's command for
// rendering convenience, with the same best-effort semantics as
// lookupTaskTitle.
func lookupSessionCommand(db *sql.DB, cache map[string]*string, sessionID string) *string {
	if command, ok := cache[sessionID]; ok {
		return command
	}
	var command string
	err := db.QueryRow(`SELECT command FROM sessions WHERE session_id = ?`, sessionID).Scan(&command)
	var result *string
	if err == nil {
		result = &command
	}
	cache[sessionID] = result
	return result
}
