package recorder

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"vision/internal/storage"
)

// AppendParams describes one event to append. RepositoryID, Actor,
// EventType, and Status are required. TaskID, SessionID, and BlobDigest are
// optional and remain null when the relationship was not observed. Payload
// is any JSON-serializable Go value; it is marshaled and stored as the
// payload_json column.
type AppendParams struct {
	RepositoryID string
	TaskID       *string
	SessionID    *string
	Actor        Actor
	EventType    string
	Status       Status
	Payload      any
	BlobDigest   *string
}

// Append atomically allocates the next repository-local sequence number and
// inserts one new event row, inside a single transaction. It never updates
// an existing event; corrections or enrichments must be appended as new
// events. The returned Event reflects exactly what was persisted.
func Append(db *sql.DB, params AppendParams) (*Event, error) {
	tx, err := db.Begin()
	if err != nil {
		return nil, fmt.Errorf("recorder: append: begin transaction: %w", err)
	}
	defer tx.Rollback()

	event, err := AppendTx(tx, params)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("recorder: append: commit: %w", err)
	}

	return event, nil
}

// AppendTx performs the same insert as Append, but inside a transaction the
// caller already began and controls. This lets callers couple an event
// append with other row changes (for example, a task state transition) in
// one atomic unit: either both happen or neither does. The caller is
// responsible for calling tx.Commit or tx.Rollback.
func AppendTx(tx *sql.Tx, params AppendParams) (*Event, error) {
	if params.RepositoryID == "" {
		return nil, fmt.Errorf("recorder: append: RepositoryID is required")
	}
	if params.Actor == "" {
		return nil, fmt.Errorf("recorder: append: Actor is required")
	}
	if params.EventType == "" {
		return nil, fmt.Errorf("recorder: append: EventType is required")
	}
	if params.Status == "" {
		return nil, fmt.Errorf("recorder: append: Status is required")
	}

	payload := params.Payload
	if payload == nil {
		payload = map[string]any{}
	}
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("recorder: append: marshal payload: %w", err)
	}

	sequence, err := storage.NextSequence(tx, params.RepositoryID)
	if err != nil {
		return nil, fmt.Errorf("recorder: append: allocate sequence: %w", err)
	}

	eventID := storage.NewID("evt")
	timestamp := time.Now().UTC()

	_, err = tx.Exec(
		`INSERT INTO events (
			event_id, repository_id, task_id, session_id,
			timestamp, sequence, actor, event_type, status, payload_json, blob_digest
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		eventID, params.RepositoryID, params.TaskID, params.SessionID,
		timestamp.Format(time.RFC3339Nano), sequence, string(params.Actor), params.EventType,
		string(params.Status), string(payloadJSON), params.BlobDigest,
	)
	if err != nil {
		return nil, fmt.Errorf("recorder: append: insert event: %w", err)
	}

	return &Event{
		EventID:      eventID,
		RepositoryID: params.RepositoryID,
		TaskID:       params.TaskID,
		SessionID:    params.SessionID,
		Timestamp:    timestamp,
		Sequence:     sequence,
		Actor:        params.Actor,
		EventType:    params.EventType,
		Status:       params.Status,
		Payload:      payload,
		BlobDigest:   params.BlobDigest,
	}, nil
}

// ListByRepository returns every event for repositoryID ordered
// deterministically by (timestamp ASC, sequence ASC, event_id ASC), per the
// event contract's query ordering rule.
func ListByRepository(db *sql.DB, repositoryID string) ([]*Event, error) {
	rows, err := db.Query(
		`SELECT event_id, repository_id, task_id, session_id, timestamp, sequence,
			actor, event_type, status, payload_json, blob_digest
		 FROM events
		 WHERE repository_id = ?
		 ORDER BY timestamp ASC, sequence ASC, event_id ASC`,
		repositoryID,
	)
	if err != nil {
		return nil, fmt.Errorf("recorder: list events: %w", err)
	}
	defer rows.Close()

	var events []*Event
	for rows.Next() {
		e, err := scanEvent(rows)
		if err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanEvent(row rowScanner) (*Event, error) {
	var (
		e            Event
		timestampStr string
		actor        string
		status       string
		payloadJSON  string
	)
	if err := row.Scan(
		&e.EventID, &e.RepositoryID, &e.TaskID, &e.SessionID, &timestampStr, &e.Sequence,
		&actor, &e.EventType, &status, &payloadJSON, &e.BlobDigest,
	); err != nil {
		return nil, fmt.Errorf("recorder: scan event: %w", err)
	}

	ts, err := time.Parse(time.RFC3339Nano, timestampStr)
	if err != nil {
		return nil, fmt.Errorf("recorder: parse event timestamp %q: %w", timestampStr, err)
	}
	e.Timestamp = ts
	e.Actor = Actor(actor)
	e.Status = Status(status)

	var payload any
	if err := json.Unmarshal([]byte(payloadJSON), &payload); err != nil {
		return nil, fmt.Errorf("recorder: unmarshal event payload: %w", err)
	}
	e.Payload = payload

	return &e, nil
}
