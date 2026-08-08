// Package storage manages the SQLite metadata store and content-addressed blobs.
package storage

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite" // registers the "sqlite" driver
)

// Open opens (creating if necessary) the SQLite database at path and
// configures it for Vision's single-writer, append-only access pattern:
// foreign keys enforced and WAL journaling so readers are never blocked by
// an in-flight writer.
//
// Callers must call Close on the returned *sql.DB when finished.
func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("storage: open database: %w", err)
	}

	// modernc.org/sqlite has no real connection pool benefit and concurrent
	// writers would conflict; keep this predictable for an append-only
	// single-process recorder.
	db.SetMaxOpenConns(1)

	for _, pragma := range []string{
		"PRAGMA foreign_keys = ON;",
		"PRAGMA journal_mode = WAL;",
		"PRAGMA busy_timeout = 5000;",
	} {
		if _, err := db.Exec(pragma); err != nil {
			db.Close()
			return nil, fmt.Errorf("storage: apply pragma %q: %w", pragma, err)
		}
	}

	return db, nil
}
