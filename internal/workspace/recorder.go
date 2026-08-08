package workspace

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"vision/internal/recorder"
	"vision/internal/storage"
)

// FileContentMediaType is the BlobStore media type used for one observed
// file's raw content, persisted so file_changes.before_digest/after_digest
// (which reference the blobs table by foreign key) always resolve to
// actual stored bytes.
const FileContentMediaType = "workspace-file-content"

// Recorder wires one snapshot+diff+attribution cycle into Vision's
// append-only event log for a single repository.
type Recorder struct {
	DB           *sql.DB
	Blobs        *storage.BlobStore // may be nil; diff blobs are then skipped
	Diag         *recorder.Diagnostics
	RepoRoot     string
	RepositoryID string
}

// Capture takes a new workspace snapshot, diffs it against the most
// recently recorded snapshot for RepositoryID (if any), persists the new
// workspace_snapshot and file_change rows, and appends the corresponding
// workspace_snapshot and file_change events. taskID attaches the new
// snapshot to the current task boundary (required when a task is active,
// per data-model.md; nil otherwise). sessionID attaches it to the current
// `vision run` session boundary, if any, and also determines Attribution
// for every file_change recorded in this cycle: a non-nil sessionID means
// an observable session correlation (workspace.Label(true) ->
// session-associated); nil means workspace.Label(false) -> unattributed.
//
// Capture never returns an error and never panics: a snapshot/diff/store
// failure must never block the caller's actual task, session, or command
// boundary (Safe Failure). Failures are swallowed via recorder.FailOpen
// and recorded to Diag instead.
func (r *Recorder) Capture(taskID, sessionID *string) {
	recorder.FailOpen(r.Diag, "workspace_capture", func() error {
		return r.captureOnce(taskID, sessionID)
	})
}

func (r *Recorder) captureOnce(taskID, sessionID *string) error {
	snap, limitations, err := r.scan()
	if err != nil {
		return fmt.Errorf("workspace: scan: %w", err)
	}
	for _, l := range limitations {
		// Each limitation is itself just diagnostic evidence, never a
		// reason to abort the capture: the rest of the snapshot is still
		// valid and worth recording.
		r.Diag.Log("workspace_scan_limitation", errors.New(l))
	}

	prev, err := r.latestSnapshot()
	if err != nil {
		return fmt.Errorf("workspace: load previous snapshot: %w", err)
	}
	var prevSnap Snapshot
	if prev != nil {
		entries := make([]PathEntry, 0, len(prev.byPath))
		for path, digest := range prev.byPath {
			entries = append(entries, PathEntry{Path: path, Digest: digest})
		}
		prevSnap = NewSnapshot(entries)
	}

	diff := Compute(prevSnap, snap)

	var diffDigest *string
	if r.Blobs != nil {
		diffDigest, err = PersistDiff(r.Blobs, diff)
		if err != nil {
			return fmt.Errorf("workspace: persist diff: %w", err)
		}
	}

	tx, err := r.DB.Begin()
	if err != nil {
		return fmt.Errorf("workspace: begin transaction: %w", err)
	}
	defer tx.Rollback()

	snapshotID := storage.NewID("wsnap")
	capturedAt := time.Now().UTC()

	if _, err := tx.Exec(
		`INSERT INTO workspace_snapshots (snapshot_id, task_id, session_id, captured_at, tree_digest, diff_blob_digest)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		snapshotID, taskID, sessionID, capturedAt.Format(time.RFC3339Nano), snap.TreeDigest, diffDigest,
	); err != nil {
		return fmt.Errorf("workspace: insert workspace_snapshot: %w", err)
	}

	digestByPath := make(map[string]string, len(snap.Paths))
	for _, e := range snap.Paths {
		digestByPath[e.Path] = e.Digest
	}
	var prevByPath map[string]string
	if prev != nil {
		prevByPath = prev.byPath
	}

	attribution := Label(sessionID != nil)

	record := func(path, changeType string) error {
		// before_digest/after_digest reference the blobs table by foreign
		// key (data-model.md), so they are only populated when r.scan has
		// actually persisted the corresponding content as a blob (r.Blobs
		// non-nil); otherwise they are left null rather than pointing at a
		// digest with no stored bytes.
		var before, after *string
		if r.Blobs != nil {
			if d, ok := prevByPath[path]; ok {
				before = &d
			}
			if d, ok := digestByPath[path]; ok {
				after = &d
			}
		}

		changeID := storage.NewID("fchg")
		if _, err := tx.Exec(
			`INSERT INTO file_changes (change_id, snapshot_id, path, change_type, attribution, before_digest, after_digest)
			 VALUES (?, ?, ?, ?, ?, ?, ?)`,
			changeID, snapshotID, path, changeType, string(attribution), before, after,
		); err != nil {
			return fmt.Errorf("insert file_change (%s): %w", path, err)
		}

		if _, err := recorder.AppendTx(tx, recorder.AppendParams{
			RepositoryID: r.RepositoryID,
			TaskID:       taskID,
			SessionID:    sessionID,
			Actor:        recorder.ActorVision,
			EventType:    recorder.EventFileChange,
			Status:       recorder.StatusObserved,
			Payload: map[string]any{
				"path":        path,
				"change_type": changeType,
				"attribution": string(attribution),
			},
		}); err != nil {
			return fmt.Errorf("append file_change event (%s): %w", path, err)
		}
		return nil
	}

	for _, p := range diff.Created {
		if err := record(p, "created"); err != nil {
			return err
		}
	}
	for _, p := range diff.Modified {
		if err := record(p, "modified"); err != nil {
			return err
		}
	}
	for _, p := range diff.Deleted {
		if err := record(p, "deleted"); err != nil {
			return err
		}
	}
	for _, p := range diff.Unchanged {
		// Unchanged files are recorded too (change_type = 'unchanged' is a
		// valid value in the schema): this is what lets the NEXT capture
		// reconstruct this snapshot's full path/digest state purely from
		// file_changes, without needing a separate "full tree" table.
		if err := record(p, "unchanged"); err != nil {
			return err
		}
	}

	if _, err := recorder.AppendTx(tx, recorder.AppendParams{
		RepositoryID: r.RepositoryID,
		TaskID:       taskID,
		SessionID:    sessionID,
		Actor:        recorder.ActorVision,
		EventType:    recorder.EventWorkspaceSnapshot,
		Status:       recorder.StatusObserved,
		Payload: map[string]any{
			"snapshot_id": snapshotID,
			"tree_digest": snap.TreeDigest,
			"created":     len(diff.Created),
			"modified":    len(diff.Modified),
			"deleted":     len(diff.Deleted),
			"unchanged":   len(diff.Unchanged),
		},
		BlobDigest: diffDigest,
	}); err != nil {
		return fmt.Errorf("append workspace_snapshot event: %w", err)
	}

	return tx.Commit()
}

// scan enumerates the current workspace and, for every successfully read
// file, persists its content as a content-addressed blob (idempotent: an
// unchanged file's content is already stored under the same digest, so
// re-writing it is a cheap no-op). This guarantees that every digest
// recorded in file_changes.before_digest/after_digest below always
// resolves to real stored bytes in the blobs table, satisfying the
// foreign-key relationship data-model.md defines for File Change.
func (r *Recorder) scan() (Snapshot, []string, error) {
	var blobErr error
	entries, limitations, err := scanEntries(r.RepoRoot, func(path string, content []byte) {
		if r.Blobs == nil || blobErr != nil {
			return
		}
		if _, werr := r.Blobs.Write(content, FileContentMediaType); werr != nil {
			blobErr = fmt.Errorf("write content blob for %s: %w", path, werr)
		}
	})
	if err != nil {
		return Snapshot{}, nil, err
	}
	if blobErr != nil {
		return Snapshot{}, nil, blobErr
	}
	return NewSnapshot(entries), limitations, nil
}

// storedSnapshot is the reconstructed full path/digest state of the most
// recently recorded snapshot for a repository.
type storedSnapshot struct {
	snapshotID string
	byPath     map[string]string
}

// latestSnapshot finds the most recent workspace_snapshot event for
// RepositoryID (the events table is the canonical, repository-scoped
// record — workspace_snapshots itself carries only an optional task_id and
// session_id, neither of which is guaranteed to identify the repository
// when a snapshot is taken with no active task or session) and
// reconstructs that snapshot's full current path/digest state from its
// file_changes rows. It returns (nil, nil) if no prior snapshot exists.
func (r *Recorder) latestSnapshot() (*storedSnapshot, error) {
	var payloadJSON string
	err := r.DB.QueryRow(
		`SELECT payload_json FROM events
		 WHERE repository_id = ? AND event_type = ?
		 ORDER BY sequence DESC LIMIT 1`,
		r.RepositoryID, recorder.EventWorkspaceSnapshot,
	).Scan(&payloadJSON)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("query latest workspace_snapshot event: %w", err)
	}

	var payload struct {
		SnapshotID string `json:"snapshot_id"`
	}
	if err := json.Unmarshal([]byte(payloadJSON), &payload); err != nil {
		return nil, fmt.Errorf("unmarshal workspace_snapshot payload: %w", err)
	}
	if payload.SnapshotID == "" {
		return nil, nil
	}

	rows, err := r.DB.Query(
		`SELECT path, change_type, after_digest FROM file_changes WHERE snapshot_id = ?`,
		payload.SnapshotID,
	)
	if err != nil {
		return nil, fmt.Errorf("query previous file_changes: %w", err)
	}
	defer rows.Close()

	byPath := make(map[string]string)
	for rows.Next() {
		var path, changeType string
		var afterDigest sql.NullString
		if err := rows.Scan(&path, &changeType, &afterDigest); err != nil {
			return nil, fmt.Errorf("scan previous file_change: %w", err)
		}
		if changeType == "deleted" {
			continue
		}
		if afterDigest.Valid {
			byPath[path] = afterDigest.String
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &storedSnapshot{snapshotID: payload.SnapshotID, byPath: byPath}, nil
}
