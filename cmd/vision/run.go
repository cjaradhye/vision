package main

import (
	"fmt"
	"os"
	"time"

	"vision/internal/claudehooks"
	"vision/internal/config"
	"vision/internal/pty"
	"vision/internal/recorder"
	"vision/internal/render"
	"vision/internal/repository"
	"vision/internal/storage"
	"vision/internal/workspace"
)

// runRun implements `vision run -- <command> [args...]`: it runs command
// interactively through a real PTY, preserving the child's exact
// observable input/output/signals/exit status, while best-effort
// recording command lifecycle events and the raw terminal transcript.
//
// Per the constitution's Safe Failure principle and capabilities/03-pty-runner.md,
// every recording/persistence step below is wrapped in recorder.FailOpen
// (or is itself designed to fail open): a diagnostics or storage problem
// must never change what the wrapped command does or the exit code Vision
// returns. The only paths that can make runRun itself fail before the
// child ever starts are usage errors and real PTY launch failures (e.g.
// command not found), which are reported the same way a shell would.
func runRun(args []string, stdin, stdout, stderr *os.File) int {
	cmdName, cmdArgs, ok := parseRunArgs(args)
	if !ok {
		fmt.Fprintln(stderr, "vision: run: expected `vision run -- <command> [args...]`")
		return 1
	}

	db, repositoryID, repoRoot, err := openInitializedStore()
	if err != nil {
		fmt.Fprintf(stderr, "vision: run: %v\n", err)
		return 1
	}
	defer db.Close()

	cfg := config.Resolve(repoRoot)
	diag := recorder.NewDiagnostics(cfg.DiagnosticsPath)
	blobStore := storage.NewBlobStore(cfg.BlobRoot, db)

	// An active task, if any, correlates this session; its absence must
	// never block running the command (see data-model.md's now-nullable
	// Session.task_id and the Phase 4 task brief on generic PTY wrapping).
	var taskID *string
	if active, activeErr := repository.ActiveTask(db, repositoryID); activeErr == nil {
		taskID = &active.TaskID
	}

	sessionID := storage.NewID("sess")
	command := recorder.FormatCommand(cmdName, cmdArgs)
	sessionStartedAt := time.Now().UTC()

	recorder.FailOpen(diag, "run: insert_session", func() error {
		return recorder.InsertSession(db, sessionID, taskID, command, sessionStartedAt)
	})
	recorder.FailOpen(diag, "run: append_session_started", func() error {
		_, appendErr := recorder.Append(db, recorder.AppendParams{
			RepositoryID: repositoryID,
			TaskID:       taskID,
			SessionID:    &sessionID,
			Actor:        recorder.ActorVision,
			EventType:    recorder.EventSessionStarted,
			Status:       recorder.StatusStarted,
			Payload:      map[string]any{"command": command},
		})
		return appendErr
	})
	recorder.FailOpen(diag, "run: append_command_started", func() error {
		_, appendErr := recorder.Append(db, recorder.AppendParams{
			RepositoryID: repositoryID,
			TaskID:       taskID,
			SessionID:    &sessionID,
			Actor:        recorder.ActorVision,
			EventType:    recorder.EventCommandStarted,
			Status:       recorder.StatusStarted,
			Payload:      map[string]any{"command": cmdName, "args": cmdArgs},
		})
		return appendErr
	})

	// Baseline workspace snapshot for this run's command boundary,
	// correlated to both the active task (if any) and this new session,
	// so file changes observed between this snapshot and the "after" one
	// below are session-associated. Fail-open: a scan/diff/storage
	// failure here must never affect the command that is about to run.
	wsRec := workspace.Recorder{
		DB:           db,
		Blobs:        blobStore,
		Diag:         diag,
		RepoRoot:     repoRoot,
		RepositoryID: repositoryID,
	}
	wsRec.Capture(taskID, &sessionID)

	// Print the capture warning and let it fully flush to stderr before
	// the child ever produces a byte of output, so the two never
	// interleave mid-line on a shared terminal.
	render.PrintCaptureWarning(stderr)

	initialSize, _ := pty.GetSize(int(stdout.Fd()))
	handle, startErr := pty.Start(pty.Options{
		Command:     cmdName,
		Args:        cmdArgs,
		InitialSize: initialSize,
		Env:         hookCorrelationEnv(repositoryID, taskID, sessionID),
	})
	if startErr != nil {
		fmt.Fprintf(stderr, "vision: run: %v\n", startErr)
		recorder.FailOpen(diag, "run: append_command_finished_launch_failure", func() error {
			_, appendErr := recorder.Append(db, recorder.AppendParams{
				RepositoryID: repositoryID,
				TaskID:       taskID,
				SessionID:    &sessionID,
				Actor:        recorder.ActorVision,
				EventType:    recorder.EventCommandFinished,
				Status:       recorder.StatusFailed,
				Payload:      map[string]any{"command": cmdName, "args": cmdArgs, "error": startErr.Error()},
			})
			return appendErr
		})
		recorder.FailOpen(diag, "run: append_session_ended_launch_failure", func() error {
			_, appendErr := recorder.Append(db, recorder.AppendParams{
				RepositoryID: repositoryID,
				TaskID:       taskID,
				SessionID:    &sessionID,
				Actor:        recorder.ActorVision,
				EventType:    recorder.EventSessionEnded,
				Status:       recorder.StatusFailed,
			})
			return appendErr
		})
		return 127
	}

	stopSignals := handle.WatchSignals(int(stdin.Fd()))
	defer stopSignals()

	restoreTerminal, _ := pty.MakeRawIfTerminal(int(stdin.Fd()))
	defer restoreTerminal()

	transcript := recorder.NewTranscript()
	result := handle.Run(stdin, stdout, transcript)

	digest := recorder.FinalizeTranscriptFailOpen(diag, blobStore, transcript)

	// Closing workspace snapshot for this run's command boundary, same
	// task/session correlation as the baseline above: the diff between
	// the two is exactly the file evidence attributable to this command.
	wsRec.Capture(taskID, &sessionID)

	var finalSize *recorder.TerminalSize
	if size, sizeOK := pty.GetSize(int(stdout.Fd())); sizeOK {
		finalSize = &recorder.TerminalSize{Rows: size.Rows, Cols: size.Cols}
	}

	recorder.FailOpen(diag, "run: finalize_session", func() error {
		return recorder.FinalizeSession(db, sessionID, result.EndedAt, result.ExitCode, digest, finalSize)
	})
	recorder.FailOpen(diag, "run: append_command_finished", func() error {
		_, appendErr := recorder.Append(db, recorder.AppendParams{
			RepositoryID: repositoryID,
			TaskID:       taskID,
			SessionID:    &sessionID,
			Actor:        recorder.ActorVision,
			EventType:    recorder.EventCommandFinished,
			Status:       recorder.StatusCompleted,
			Payload: map[string]any{
				"command":     cmdName,
				"args":        cmdArgs,
				"exit_code":   result.ExitCode,
				"duration_ms": result.Duration.Milliseconds(),
			},
		})
		return appendErr
	})
	recorder.FailOpen(diag, "run: append_session_ended", func() error {
		_, appendErr := recorder.Append(db, recorder.AppendParams{
			RepositoryID: repositoryID,
			TaskID:       taskID,
			SessionID:    &sessionID,
			Actor:        recorder.ActorVision,
			EventType:    recorder.EventSessionEnded,
			Status:       recorder.StatusCompleted,
			Payload:      map[string]any{"exit_code": result.ExitCode},
		})
		return appendErr
	})

	return result.ExitCode
}

// hookCorrelationEnv builds the Vision-owned environment variables passed
// to the wrapped child process, per contracts/hook-contract.md's
// "Vision-Owned Correlation Context": VISION_REPOSITORY_ID,
// VISION_SESSION_ID, VISION_HOOK_INGEST=1, and (when an active task exists)
// VISION_TASK_ID. pty.Start appends these to the child's environment
// (see internal/pty.Start), and the child (e.g. `claude`) propagates its
// own environment to any process it spawns — including a documented hook
// command it invokes — via normal OS process inheritance, which is what
// lets `vision hook ingest` observe them without Vision doing anything
// beyond setting them here.
func hookCorrelationEnv(repositoryID string, taskID *string, sessionID string) []string {
	env := []string{
		claudehooks.EnvRepositoryID + "=" + repositoryID,
		claudehooks.EnvSessionID + "=" + sessionID,
		claudehooks.EnvHookIngest + "=1",
	}
	if taskID != nil {
		env = append(env, claudehooks.EnvTaskID+"="+*taskID)
	}
	return env
}

// parseRunArgs splits `vision run` arguments at the required `--`
// separator into the wrapped command name and its arguments. It reports
// ok=false for any usage that doesn't unambiguously name a command to run.
func parseRunArgs(args []string) (command string, cmdArgs []string, ok bool) {
	for i, a := range args {
		if a == "--" {
			if i+1 >= len(args) {
				return "", nil, false
			}
			return args[i+1], args[i+2:], true
		}
	}
	return "", nil, false
}
