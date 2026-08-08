package claudehooks

import (
	"io"
	"os"

	"vision/internal/config"
	"vision/internal/recorder"
	"vision/internal/repository"
	"vision/internal/storage"
	"vision/internal/workspace"
)

// Ingest implements the full `vision hook ingest` pipeline: read stdin,
// resolve the repository/task/session context, persist the raw payload as
// a blob, normalize it, and append a structured event — all best-effort.
//
// Ingest deliberately has no return value. That is the structural half of
// this package's fail-open guarantee required by
// contracts/hook-contract.md: there is nothing for a caller to inspect and
// no error for a caller to propagate into an exit code, so it is
// impossible for any step below (an unreadable stdin, a missing or
// uninitialized repository, invalid JSON, a SQLite error, or a blob store
// error) to change what `vision hook ingest` reports to Claude Code. The
// other half is main.go always calling os.Exit(0) after invoking Ingest,
// regardless of what Ingest did internally.
//
// Every step that can fail is either wrapped in FailOpen (which logs a
// diagnostic and continues) or, for the handful of steps with nothing left
// to do on failure (no working directory, no repository, no database),
// returns early having logged what it could. A deferred recover guards
// against any unexpected panic in this pipeline (e.g. a malformed database
// row) so even a programming error here cannot escape Ingest.
func Ingest(stdin io.Reader) {
	defer func() { _ = recover() }()

	raw, err := ReadPayload(stdin)
	if err != nil {
		// Stdin itself could not be read; there is nothing to persist or
		// correlate, and no repository has been resolved yet to log
		// against.
		return
	}

	wd, err := os.Getwd()
	if err != nil {
		return
	}

	repo, err := repository.Discover(wd)
	if err != nil {
		// Not inside a Git repository Vision knows about: there is no
		// repository-local diagnostics log to write to and nothing to
		// correlate against, so this hook invocation is silently a no-op.
		return
	}

	cfg := config.Resolve(repo.RootPath)
	diag := NewDiagnostics(cfg.DiagnosticsPath)

	db, err := storage.Open(cfg.DBPath)
	if err != nil {
		diag.Log(OpResolveContext, err)
		return
	}
	defer db.Close()

	var repositoryID string
	FailOpen(diag, OpResolveContext, func() error {
		return db.QueryRow(
			`SELECT repository_id FROM repositories WHERE root_path = ?`, repo.RootPath,
		).Scan(&repositoryID)
	})

	ctx := Resolve(repositoryID)

	blobStore := storage.NewBlobStore(cfg.BlobRoot, db)
	var digest string
	FailOpen(diag, OpPersistBlob, func() error {
		d, persistErr := PersistPayload(blobStore, raw)
		if persistErr != nil {
			return persistErr
		}
		digest = d
		return nil
	})

	normalized, err := Normalize(raw)
	if err != nil {
		// Malformed/invalid JSON: the raw blob (if persistence above
		// succeeded) is retained as evidence, but no normalized event is
		// synthesized from bytes Vision could not parse.
		diag.Log(OpParsePayload, err)
		return
	}

	FailOpen(diag, OpAppendEvent, func() error {
		var blobDigest *string
		if digest != "" {
			blobDigest = &digest
		}
		_, appendErr := recorder.Append(db, recorder.AppendParams{
			RepositoryID: ctx.RepositoryID,
			TaskID:       ctx.TaskID,
			SessionID:    ctx.SessionID,
			Actor:        normalized.Actor,
			EventType:    normalized.EventType,
			Status:       normalized.Status,
			Payload:      normalized.Payload,
			BlobDigest:   blobDigest,
		})
		return appendErr
	})

	// A file-editing tool just completed: capture a workspace snapshot right
	// now instead of waiting for the next session/task/command boundary, so
	// the file-change evidence appears immediately rather than only at the
	// end of the `vision run` session. Capture is already fully fail-open
	// internally (internal/workspace/recorder.go) and never panics.
	if normalized.Category == CategoryFileChange {
		(&workspace.Recorder{
			DB:           db,
			Blobs:        blobStore,
			Diag:         diag,
			RepoRoot:     repo.RootPath,
			RepositoryID: ctx.RepositoryID,
		}).Capture(ctx.TaskID, ctx.SessionID)
	}
}
