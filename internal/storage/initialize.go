package storage

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"time"

	"vision/internal/config"
)

// Store bundles the open database connection and blob store for an
// initialized repository, along with the resolved repository identity.
type Store struct {
	DB           *sql.DB
	Blobs        *BlobStore
	RepositoryID string
	Config       *config.Config
}

// Close releases the underlying database connection.
func (s *Store) Close() error {
	return s.DB.Close()
}

// InitResult reports what Initialize observed, so callers (like `vision
// init`) can print an accurate message without re-deriving state.
type InitResult struct {
	AlreadyInitialized bool
	RepositoryID       string
}

// Initialize creates (or reuses) repository-local Vision storage: the
// .vision/ directory, the blob root, the SQLite database and its schema,
// and a repositories row identifying this root path.
//
// It is safe to call repeatedly against the same cfg: it never deletes or
// duplicates existing evidence. The second and later calls report
// AlreadyInitialized = true once the repositories row already exists.
//
// gitDir is the resolved Git directory for cfg.RepoRoot (see
// internal/repository.Discover); it is only used the first time a
// repositories row is inserted.
func Initialize(cfg *config.Config, gitDir string) (*Store, *InitResult, error) {
	if err := os.MkdirAll(cfg.VisionDir, 0o755); err != nil {
		return nil, nil, fmt.Errorf("storage: create %s: %w", cfg.VisionDir, err)
	}
	if err := os.MkdirAll(cfg.BlobRoot, 0o755); err != nil {
		return nil, nil, fmt.Errorf("storage: create %s: %w", cfg.BlobRoot, err)
	}

	db, err := Open(cfg.DBPath)
	if err != nil {
		return nil, nil, err
	}

	if err := Migrate(db); err != nil {
		db.Close()
		return nil, nil, err
	}

	repositoryID, alreadyInitialized, err := ensureRepositoryRow(db, cfg.RepoRoot, gitDir)
	if err != nil {
		db.Close()
		return nil, nil, err
	}

	store := &Store{
		DB:           db,
		Blobs:        NewBlobStore(cfg.BlobRoot, db),
		RepositoryID: repositoryID,
		Config:       cfg,
	}
	return store, &InitResult{AlreadyInitialized: alreadyInitialized, RepositoryID: repositoryID}, nil
}

// ensureRepositoryRow returns the repository_id for rootPath, inserting a
// new repositories row on first initialization and reusing the existing one
// otherwise. gitDir is only used when inserting a new row.
func ensureRepositoryRow(db *sql.DB, rootPath, gitDir string) (repositoryID string, alreadyInitialized bool, err error) {
	err = db.QueryRow(
		`SELECT repository_id FROM repositories WHERE root_path = ?`, rootPath,
	).Scan(&repositoryID)
	switch {
	case err == nil:
		return repositoryID, true, nil
	case errors.Is(err, sql.ErrNoRows):
		// fall through to insert below
	default:
		return "", false, fmt.Errorf("storage: look up repository for %s: %w", rootPath, err)
	}

	repositoryID = NewID("repo")
	version, verErr := SchemaVersion(db)
	if verErr != nil {
		return "", false, verErr
	}
	_, err = db.Exec(
		`INSERT INTO repositories (repository_id, root_path, git_dir, created_at, schema_version)
		 VALUES (?, ?, ?, ?, ?)`,
		repositoryID, rootPath, gitDir, time.Now().UTC().Format(time.RFC3339Nano), version,
	)
	if err != nil {
		return "", false, fmt.Errorf("storage: insert repository for %s: %w", rootPath, err)
	}
	return repositoryID, false, nil
}
