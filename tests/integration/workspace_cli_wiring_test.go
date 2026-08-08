package integration

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"vision/internal/recorder"
	"vision/internal/repository"
	"vision/internal/storage"
)

// TestWorkspaceCLIWiring_StartRunStopProducesAttributedFileChanges proves
// that real `vision start` / `vision run` / `vision stop` usage — not just
// direct calls into internal/workspace from a test — produces file_change
// evidence with the correct attribution, closing the gap where Capture was
// fully tested in isolation but never wired into cmd/vision.
//
// Sequence:
//  1. vision init + vision start "<title>": takes a baseline snapshot for
//     the task boundary (session_id null).
//  2. vision run -- <fixture>, kept alive on stdin: while the wrapped
//     command is running, a file is created. Because the "before" and
//     "after" snapshots bracketing the run both correlate to the same new
//     session_id, this file's change is attributed session-associated.
//  3. After the run exits (but before `vision stop`), another file is
//     created directly, with no session correlating it.
//  4. vision stop: takes a final snapshot (session_id null) that picks up
//     the step-3 file as unattributed.
func TestWorkspaceCLIWiring_StartRunStopProducesAttributedFileChanges(t *testing.T) {
	dir := mustGitInitRepo(t)
	mustVisionInit(t, dir)

	if out, code := runVision(t, dir, "", "start", "wire workspace evidence"); code != 0 {
		t.Fatalf("vision start: exit %d, output: %s", code, out)
	}

	// Step 2: run the fixture interactively, writing a file while it is
	// still alive so the change falls strictly between the run's before
	// and after snapshots.
	cmd := exec.Command(binPath, "run", "--", fixtureBinPath)
	cmd.Dir = dir
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatalf("StdinPipe: %v", err)
	}
	var runOut []byte
	outPipe, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("StdoutPipe: %v", err)
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("start vision run: %v", err)
	}

	// Give the "before" snapshot (taken synchronously before the PTY
	// launches) time to complete.
	time.Sleep(200 * time.Millisecond)

	sessionFile := filepath.Join(dir, "session.txt")
	if err := os.WriteFile(sessionFile, []byte("written during vision run"), 0o644); err != nil {
		t.Fatalf("write session.txt: %v", err)
	}

	if _, err := stdin.Write([]byte("exit:0\n")); err != nil {
		t.Fatalf("write exit command: %v", err)
	}
	_ = stdin.Close()

	done := make(chan error, 1)
	go func() {
		buf := make([]byte, 4096)
		for {
			n, rerr := outPipe.Read(buf)
			if n > 0 {
				runOut = append(runOut, buf[:n]...)
			}
			if rerr != nil {
				break
			}
		}
		done <- cmd.Wait()
	}()

	select {
	case waitErr := <-done:
		if waitErr != nil {
			t.Fatalf("vision run: %v (output: %s)", waitErr, runOut)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("vision run did not complete within 15s")
	}

	// Step 3: a file created outside any run/session, after the run has
	// already finished but before the task is stopped.
	unattributedFile := filepath.Join(dir, "outside.txt")
	if err := os.WriteFile(unattributedFile, []byte("written outside any run"), 0o644); err != nil {
		t.Fatalf("write outside.txt: %v", err)
	}

	if out, code := runVision(t, dir, "", "stop"); code != 0 {
		t.Fatalf("vision stop: exit %d, output: %s", code, out)
	}

	// Inspect the append-only event log directly (not internal/workspace's
	// own API) to prove the CLI path itself produced the evidence.
	repo, err := repository.Discover(dir)
	if err != nil {
		t.Fatalf("repository.Discover: %v", err)
	}
	dbPath := filepath.Join(repo.RootPath, ".vision", "vision.db")
	db, err := storage.Open(dbPath)
	if err != nil {
		t.Fatalf("storage.Open: %v", err)
	}
	defer db.Close()

	var repositoryID string
	if err := db.QueryRow(`SELECT repository_id FROM repositories WHERE root_path = ?`, repo.RootPath).Scan(&repositoryID); err != nil {
		t.Fatalf("look up repository_id: %v", err)
	}

	events, err := recorder.ListByRepository(db, repositoryID)
	if err != nil {
		t.Fatalf("ListByRepository: %v", err)
	}

	attribution := map[string]string{}
	for _, e := range events {
		if e.EventType != recorder.EventFileChange {
			continue
		}
		payload, ok := e.Payload.(map[string]any)
		if !ok {
			t.Fatalf("file_change payload is not a map: %#v", e.Payload)
		}
		path, _ := payload["path"].(string)
		changeType, _ := payload["change_type"].(string)
		attr, _ := payload["attribution"].(string)
		if changeType == "created" {
			attribution[path] = attr
		}
	}

	if got, want := attribution["session.txt"], "session-associated"; got != want {
		t.Errorf("session.txt attribution = %q, want %q (all file_change attributions: %+v)", got, want, attribution)
	}
	if got, want := attribution["outside.txt"], "unattributed"; got != want {
		t.Errorf("outside.txt attribution = %q, want %q (all file_change attributions: %+v)", got, want, attribution)
	}

	var fileChangeCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM file_changes WHERE change_type = 'created'`).Scan(&fileChangeCount); err != nil {
		t.Fatalf("count file_changes: %v", err)
	}
	if fileChangeCount == 0 {
		t.Fatal("expected at least one created file_change row in the database")
	}
}
