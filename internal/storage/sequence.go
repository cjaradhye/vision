package storage

import (
	"database/sql"
	"fmt"
)

// NextSequence returns the next repository-local monotonic sequence number
// for the given repository, for use inside the same transaction as the
// event insert that will consume it.
//
// It is computed as one more than the highest sequence already recorded for
// the repository. Because SQLite serializes writers (this package always
// opens a single connection, see Open) and callers allocate the sequence
// and insert the event inside one transaction (see
// internal/recorder/append.go), two concurrent callers can never observe
// and consume the same next value: the second caller's transaction blocks
// until the first commits, at which point it recomputes MAX(sequence) and
// sees the first caller's row.
func NextSequence(tx *sql.Tx, repositoryID string) (int64, error) {
	var max sql.NullInt64
	err := tx.QueryRow(
		`SELECT MAX(sequence) FROM events WHERE repository_id = ?`, repositoryID,
	).Scan(&max)
	if err != nil {
		return 0, fmt.Errorf("storage: read max sequence for repository %s: %w", repositoryID, err)
	}
	return max.Int64 + 1, nil
}
