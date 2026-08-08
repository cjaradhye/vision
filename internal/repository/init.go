package repository

import (
	"errors"
	"fmt"

	"vision/internal/config"
	"vision/internal/storage"
)

// InitOutcome reports what `vision init` observed, so the CLI layer can
// print an accurate message without re-deriving state.
type InitOutcome struct {
	AlreadyInitialized bool
	RepositoryID       string
	RepoRoot           string
	GitDir             string
}

// Init discovers the Git repository containing startDir and initializes
// (or reuses) its repository-local Vision storage. It returns
// ErrNotAGitRepository, unwrapped, when startDir is not inside a Git
// working tree, so callers can print an actionable diagnostic; no
// .vision/ directory is created in that case.
func Init(startDir string) (*InitOutcome, error) {
	repo, err := Discover(startDir)
	if err != nil {
		if errors.Is(err, ErrNotAGitRepository) {
			return nil, err
		}
		return nil, fmt.Errorf("repository: discover repository: %w", err)
	}

	cfg := config.Resolve(repo.RootPath)
	store, result, err := storage.Initialize(cfg, repo.GitDir)
	if err != nil {
		return nil, fmt.Errorf("repository: initialize storage: %w", err)
	}
	defer store.Close()

	return &InitOutcome{
		AlreadyInitialized: result.AlreadyInitialized,
		RepositoryID:       result.RepositoryID,
		RepoRoot:           repo.RootPath,
		GitDir:             repo.GitDir,
	}, nil
}
