package recorder

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// InsertSession creates the sessions row for a new `vision run` session at
// session_started time, per data-model.md's Session entity. taskID is nil
// when there is no active task at launch: per cli-contract.md, PTY
// execution must remain useful as a generic wrapper even without an
// active task boundary, so the session is still recorded, just left
// uncorrelated with any task rather than blocking the command.
func InsertSession(db *sql.DB, sessionID string, taskID *string, command string, startedAt time.Time) error {
	_, err := db.Exec(
		`INSERT INTO sessions (session_id, task_id, command, started_at, ended_at, exit_code, terminal_size, pty_blob_digest)
		 VALUES (?, ?, ?, ?, NULL, NULL, NULL, NULL)`,
		sessionID, taskID, command, startedAt.Format(time.RFC3339Nano),
	)
	if err != nil {
		return fmt.Errorf("recorder: insert session: %w", err)
	}
	return nil
}

// TerminalSize is the last-observed PTY size for a session, stored as the
// JSON-encoded sessions.terminal_size column per data-model.md.
type TerminalSize struct {
	Rows uint16 `json:"rows"`
	Cols uint16 `json:"cols"`
}

// FinalizeSession records the completed outcome of a session: end time,
// exit code, last observed terminal size, and the transcript blob digest.
// digest and size may be nil: digest is nil when transcript persistence
// failed (Safe Failure; see transcript.go), and size is nil when no
// terminal size was ever observed (e.g. a non-TTY invocation).
func FinalizeSession(db *sql.DB, sessionID string, endedAt time.Time, exitCode int, digest *string, size *TerminalSize) error {
	var sizeJSON any
	if size != nil {
		b, err := json.Marshal(size)
		if err != nil {
			return fmt.Errorf("recorder: finalize session: marshal terminal size: %w", err)
		}
		sizeJSON = string(b)
	}

	_, err := db.Exec(
		`UPDATE sessions SET ended_at = ?, exit_code = ?, terminal_size = ?, pty_blob_digest = ? WHERE session_id = ?`,
		endedAt.Format(time.RFC3339Nano), exitCode, sizeJSON, digest, sessionID,
	)
	if err != nil {
		return fmt.Errorf("recorder: finalize session: %w", err)
	}
	return nil
}

// FormatCommand renders the executable and its arguments as observed, for
// the Session.command field and command lifecycle event payloads.
func FormatCommand(name string, args []string) string {
	parts := make([]string, 0, len(args)+1)
	parts = append(parts, name)
	parts = append(parts, args...)
	return strings.Join(parts, " ")
}
