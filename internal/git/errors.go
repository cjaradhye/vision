package git

import (
	"database/sql"

	"vision/internal/recorder"
)

// RunPostCommitFailOpen runs LinkCommit and swallows any error, logging it
// to diag instead of returning it. This is what lets the installed
// post-commit hook (see post_commit.go) guarantee that a Vision recording
// failure — a locked database, an unreadable repository, a storage error —
// can never turn into a non-zero exit from the hook, and therefore can
// never affect Git's own commit result (Safe Failure), the same guarantee
// `vision hook ingest` provides for Claude Code hooks in Phase 5.
func RunPostCommitFailOpen(diag *recorder.Diagnostics, db *sql.DB, repositoryID, repoRoot string) {
	recorder.FailOpen(diag, "git_post_commit", func() error {
		return LinkCommit(db, repositoryID, repoRoot)
	})
}
