package git

import (
	"database/sql"
	"os"

	"vision/internal/config"
	"vision/internal/recorder"
	"vision/internal/repository"
	"vision/internal/storage"
)

// PostCommitHookEntrypoint implements the internal `vision internal
// git-post-commit` subcommand invoked by the hook script that
// InstallPostCommitHook installs. It ALWAYS returns exit code 0: Git's own
// commit result must never be affected by anything Vision does here — the
// same guarantee `vision hook ingest` provides in Phase 5 — so no internal
// failure (repository not found, Vision not initialized, an unreadable or
// unwritable database, a recovered panic) can ever surface as a non-zero
// exit from this function.
func PostCommitHookEntrypoint() (code int) {
	defer func() {
		if recover() != nil {
			code = 0
		}
	}()

	db, repositoryID, repoRoot, ok := openForPostCommit()
	if !ok {
		return 0
	}
	defer db.Close()

	cfg := config.Resolve(repoRoot)
	diag := recorder.NewDiagnostics(cfg.DiagnosticsPath)
	RunPostCommitFailOpen(diag, db, repositoryID, repoRoot)
	return 0
}

// openForPostCommit discovers the enclosing Git repository from the
// current working directory and opens its already-initialized Vision
// database. ok is false for anything that prevents this (not a Git
// repository, Vision not initialized, database unreadable) — every such
// case is itself just "nothing to record", never an error PostCommitHookEntrypoint
// escalates.
func openForPostCommit() (db *sql.DB, repositoryID, repoRoot string, ok bool) {
	wd, err := os.Getwd()
	if err != nil {
		return nil, "", "", false
	}

	repo, err := repository.Discover(wd)
	if err != nil {
		return nil, "", "", false
	}

	cfg := config.Resolve(repo.RootPath)
	if _, statErr := os.Stat(cfg.DBPath); statErr != nil {
		return nil, "", "", false
	}

	database, err := storage.Open(cfg.DBPath)
	if err != nil {
		return nil, "", "", false
	}

	var id string
	if err := database.QueryRow(`SELECT repository_id FROM repositories WHERE root_path = ?`, repo.RootPath).Scan(&id); err != nil {
		database.Close()
		return nil, "", "", false
	}

	return database, id, repo.RootPath, true
}
