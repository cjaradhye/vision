// Command vision is the entrypoint for the Vision local flight recorder CLI.
package main

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"vision/internal/claudehooks"
	"vision/internal/config"
	"vision/internal/git"
	"vision/internal/pty"
	"vision/internal/query"
	"vision/internal/recorder"
	"vision/internal/render"
	"vision/internal/repository"
	"vision/internal/storage"
	"vision/internal/tui"
	"vision/internal/workspace"
)

const usage = `Vision is a local flight recorder for Claude Code sessions.

Usage:
  vision <command> [arguments]

Commands:
  init         Initialize Vision storage for the current Git repository
  start "<t>"  Start a new active task named <t>
  status       Show the active task, if any
  stop         Stop the active task
  run -- <cmd> [args...]
               Run <cmd> interactively through a recorded pseudo-terminal
  timeline [--task <task-id>]
               Show recorded evidence in deterministic chronological order
  inspect <task-id|commit-sha|HEAD>
               Show a task's or commit's full recorded evidence
  history      List recorded tasks with lifecycle state and commit counts
  search <query>
               Search recorded evidence by text or exact identifier
  export --format json|markdown [--task <task-id>] [--output <path>]
               Export recorded evidence as JSON or Markdown
  tui          Browse recorded evidence in a read-only terminal explorer
  hook ingest  Internal documented-hook command; always exits 0
  help         Show this help message
  version      Print the Vision version

Run 'vision help' for usage.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes the CLI dispatch and returns the process exit code.
func run(args []string, stdout, stderr *os.File) int {
	if len(args) == 0 {
		fmt.Fprint(stdout, usage)
		return 0
	}

	switch args[0] {
	case "help", "--help", "-h":
		fmt.Fprint(stdout, usage)
		return 0
	case "version", "--version":
		fmt.Fprintf(stdout, "vision version %s\n", config.Version)
		return 0
	case "init":
		return runInit(stdout, stderr)
	case "start":
		return runStart(args[1:], stdout, stderr)
	case "status":
		return runStatus(stdout, stderr)
	case "stop":
		return runStop(stdout, stderr)
	case "run":
		return runRun(args[1:], os.Stdin, stdout, stderr)
	case "timeline":
		return runTimeline(args[1:], stdout, stderr)
	case "inspect":
		return runInspect(args[1:], stdout, stderr)
	case "history":
		return runHistory(args[1:], stdout, stderr)
	case "search":
		return runSearch(args[1:], stdout, stderr)
	case "export":
		return runExport(args[1:], stdout, stderr)
	case "tui":
		return runTUI(args[1:], stdout, stderr)
	case "hook":
		return runHook(args[1:], os.Stdin, stdout, stderr)
	case "internal":
		return runInternal(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "vision: unknown command %q\n\nRun 'vision help' for usage.\n", args[0])
		return 1
	}
}

// runInit implements `vision init`: it discovers the enclosing Git
// repository, initializes repository-local Vision storage, and reports the
// outcome. It fails visibly (non-zero exit, stderr diagnostic) on real
// setup problems, since a human is directly waiting on the result.
func runInit(stdout, stderr *os.File) int {
	wd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(stderr, "vision: init: %v\n", err)
		return 1
	}

	outcome, err := repository.Init(wd)
	if err != nil {
		if errors.Is(err, repository.ErrNotAGitRepository) {
			fmt.Fprintf(stderr, "vision: init: %v\n\nRun 'vision init' from inside a Git repository.\n", err)
			return 1
		}
		fmt.Fprintf(stderr, "vision: init: %v\n", err)
		return 1
	}

	installGitPostCommitHook(outcome.GitDir, stderr)
	installClaudeHooks(outcome.RepoRoot, stderr)

	if outcome.AlreadyInitialized {
		fmt.Fprintf(stdout, "Vision is already initialized for %s (repository %s).\n", outcome.RepoRoot, outcome.RepositoryID)
		return 0
	}

	fmt.Fprintf(stdout, "Initialized Vision storage for %s (repository %s).\n", outcome.RepoRoot, outcome.RepositoryID)
	return 0
}

// installGitPostCommitHook installs (or repairs, on repeat init) the local
// post-commit hook that links future commits to the active task. It never
// fails `vision init`: a hook-install problem is reported as a diagnostic to
// stderr, matching Safe Failure — Vision's own setup step must not block a
// developer from getting local storage initialized.
func installGitPostCommitHook(gitDir string, stderr *os.File) {
	visionBinary, err := os.Executable()
	if err != nil {
		fmt.Fprintf(stderr, "vision: init: warning: could not resolve vision binary path for Git hook install: %v\n", err)
		return
	}
	if err := git.InstallPostCommitHook(gitDir, visionBinary); err != nil {
		fmt.Fprintf(stderr, "vision: init: warning: could not install Git post-commit hook: %v\n", err)
	}
}

// installClaudeHooks merges Vision's documented-hook entries into the project's
// .claude/settings.json so Claude Code will invoke `vision hook ingest` during
// sessions. It never fails `vision init`: a hook-install problem is reported as
// a diagnostic to stderr, matching Safe Failure.
func installClaudeHooks(repoRoot string, stderr *os.File) {
	visionBinary, err := os.Executable()
	if err != nil {
		fmt.Fprintf(stderr, "vision: init: warning: could not resolve vision binary path for Claude hooks install: %v\n", err)
		return
	}
	settingsPath := filepath.Join(repoRoot, ".claude", "settings.json")
	if err := claudehooks.Install(settingsPath, visionBinary); err != nil {
		fmt.Fprintf(stderr, "vision: init: warning: could not install Claude hooks: %v\n", err)
	}
}

// openInitializedStore discovers the enclosing Git repository from the
// current working directory and opens its already-initialized Vision
// database. It returns a clear error (never creating anything) when the
// repository has not been initialized with `vision init` yet.
func openInitializedStore() (db *sql.DB, repositoryID string, repoRoot string, err error) {
	wd, err := os.Getwd()
	if err != nil {
		return nil, "", "", err
	}

	repo, err := repository.Discover(wd)
	if err != nil {
		if errors.Is(err, repository.ErrNotAGitRepository) {
			return nil, "", "", fmt.Errorf("%w\n\nRun this command from inside a Git repository.", err)
		}
		return nil, "", "", err
	}

	cfg := config.Resolve(repo.RootPath)
	if _, statErr := os.Stat(cfg.DBPath); statErr != nil {
		return nil, "", "", fmt.Errorf("vision is not initialized for %s; run 'vision init' first", repo.RootPath)
	}

	db, err = storage.Open(cfg.DBPath)
	if err != nil {
		return nil, "", "", err
	}

	repositoryID, err = lookupRepositoryID(db, repo.RootPath)
	if err != nil {
		db.Close()
		return nil, "", "", err
	}

	return db, repositoryID, repo.RootPath, nil
}

func lookupRepositoryID(db *sql.DB, rootPath string) (string, error) {
	var repositoryID string
	err := db.QueryRow(`SELECT repository_id FROM repositories WHERE root_path = ?`, rootPath).Scan(&repositoryID)
	if err != nil {
		return "", fmt.Errorf("vision: look up repository for %s: %w", rootPath, err)
	}
	return repositoryID, nil
}

// newWorkspaceRecorder wires a workspace.Recorder against an already-open
// store, reusing the same repository-local diagnostics log and blob store
// every other fail-open recording path uses (see internal/config.Resolve).
// Constructing one performs no I/O and cannot fail.
func newWorkspaceRecorder(db *sql.DB, repositoryID, repoRoot string) *workspace.Recorder {
	cfg := config.Resolve(repoRoot)
	return &workspace.Recorder{
		DB:           db,
		Blobs:        storage.NewBlobStore(cfg.BlobRoot, db),
		Diag:         recorder.NewDiagnostics(cfg.DiagnosticsPath),
		RepoRoot:     repoRoot,
		RepositoryID: repositoryID,
	}
}

// runHook implements `vision hook ingest`, the documented-hook entrypoint
// described in contracts/hook-contract.md and contracts/cli-contract.md.
// Per those contracts, this command "always fails open to its caller": no
// matter what happens inside claudehooks.Ingest (invalid JSON, an
// unresolvable repository, a SQLite error, a blob store error, or even a
// recovered panic), runHook returns exit code 0. Ingest itself has no
// return value, so there is nothing here that could turn an internal
// failure into a non-zero exit code — the only way runHook returns
// non-zero is a usage error before ingestion (an unrecognized `vision
// hook` subcommand), which is a normal CLI error, not a hook-ingestion
// failure.
func runHook(args []string, stdin *os.File, stdout, stderr *os.File) int {
	if len(args) != 1 || args[0] != "ingest" {
		fmt.Fprintln(stderr, "vision: hook: expected `vision hook ingest`")
		return 1
	}

	claudehooks.Ingest(stdin)
	return 0
}

// runInternal dispatches Vision's own internal-only subcommands: entry
// points invoked by artifacts Vision installs for itself (like the
// post-commit hook script InstallPostCommitHook writes), never intended
// for direct interactive use and not part of the documented CLI surface
// in contracts/cli-contract.md.
func runInternal(args []string, stdout, stderr *os.File) int {
	if len(args) != 1 || args[0] != "git-post-commit" {
		fmt.Fprintln(stderr, "vision: internal: expected `vision internal git-post-commit`")
		return 1
	}
	return git.PostCommitHookEntrypoint()
}

// runStart implements `vision start "<task title>"`.
func runStart(args []string, stdout, stderr *os.File) int {
	if len(args) != 1 || args[0] == "" {
		fmt.Fprintln(stderr, "vision: start: expected exactly one argument, the task title\n\nUsage: vision start \"<task title>\"")
		return 1
	}
	title := args[0]

	db, repositoryID, repoRoot, err := openInitializedStore()
	if err != nil {
		fmt.Fprintf(stderr, "vision: start: %v\n", err)
		return 1
	}
	defer db.Close()

	task, err := repository.StartTask(db, repositoryID, title)
	if err != nil {
		if errors.Is(err, repository.ErrTaskAlreadyActive) {
			active, activeErr := repository.ActiveTask(db, repositoryID)
			if activeErr == nil {
				fmt.Fprintf(stderr, "vision: start: a task is already active: %q (%s)\n\nRun 'vision stop' before starting a new task.\n", active.Title, active.TaskID)
			} else {
				fmt.Fprintf(stderr, "vision: start: %v\n", err)
			}
			return 1
		}
		fmt.Fprintf(stderr, "vision: start: %v\n", err)
		return 1
	}

	// Baseline workspace snapshot for the new task boundary (session_id
	// null: no PTY session exists yet). Fail-open per Capture's contract:
	// a scan/diff/storage failure here must never affect the successful
	// `vision start` result already computed above.
	newWorkspaceRecorder(db, repositoryID, repoRoot).Capture(&task.TaskID, nil)

	fmt.Fprintf(stdout, "Started task %q (%s).\n", task.Title, task.TaskID)
	return 0
}

// runStatus implements `vision status`.
func runStatus(stdout, stderr *os.File) int {
	db, repositoryID, _, err := openInitializedStore()
	if err != nil {
		fmt.Fprintf(stderr, "vision: status: %v\n", err)
		return 1
	}
	defer db.Close()

	task, err := repository.ActiveTask(db, repositoryID)
	if err != nil {
		if errors.Is(err, repository.ErrNoActiveTask) {
			fmt.Fprintln(stdout, "No active task.")
			return 0
		}
		fmt.Fprintf(stderr, "vision: status: %v\n", err)
		return 1
	}

	fmt.Fprintf(stdout, "Task:       %s\n", task.Title)
	fmt.Fprintf(stdout, "ID:         %s\n", task.TaskID)
	fmt.Fprintf(stdout, "State:      %s\n", task.State)
	fmt.Fprintf(stdout, "Started at: %s\n", render.FormatLocal(task.StartedAt, time.RFC3339))
	return 0
}

// runStop implements `vision stop`.
func runStop(stdout, stderr *os.File) int {
	db, repositoryID, repoRoot, err := openInitializedStore()
	if err != nil {
		fmt.Fprintf(stderr, "vision: stop: %v\n", err)
		return 1
	}
	defer db.Close()

	task, err := repository.StopTask(db, repositoryID)
	if err != nil {
		if errors.Is(err, repository.ErrNoActiveTask) {
			fmt.Fprintln(stderr, "vision: stop: no task to stop; there is no active task")
			return 1
		}
		fmt.Fprintf(stderr, "vision: stop: %v\n", err)
		return 1
	}

	// Final workspace snapshot for the task boundary (session_id null), so
	// edits made outside any `vision run` session during the task are
	// still captured as unattributed file changes relative to the
	// previous snapshot. Fail-open: never affects the already-determined
	// stop result.
	newWorkspaceRecorder(db, repositoryID, repoRoot).Capture(&task.TaskID, nil)

	fmt.Fprintf(stdout, "Stopped task %q (%s).\n", task.Title, task.TaskID)
	return 0
}

// runTUI implements `vision tui`: it opens the initialized store, loads the
// task list via the same read-only query layer the CLI and exporters use
// (query.History), and runs the read-only TUI app loop
// (internal/tui.Run). Per query-export-contract.md's TUI section and
// capabilities/08-read-only-tui.md, no key binding in the TUI can execute a
// command, write a file, change Git state, start/stop a task, or append
// evidence — the only database access the app loop performs is
// query.InspectTask (also read-only), when the developer drills into a
// task.
func runTUI(args []string, stdout, stderr *os.File) int {
	if len(args) != 0 {
		fmt.Fprintln(stderr, "vision: tui: usage: vision tui")
		return 1
	}

	db, repositoryID, _, err := openInitializedStore()
	if err != nil {
		fmt.Fprintf(stderr, "vision: tui: %v\n", err)
		return 1
	}
	defer db.Close()

	tasks, err := query.History(db, repositoryID)
	if err != nil {
		fmt.Fprintf(stderr, "vision: tui: %v\n", err)
		return 1
	}

	opts := tui.RunOptions{
		In:  os.Stdin,
		Out: stdout,
		Size: func() (rows, cols int) {
			if size, ok := pty.GetSize(int(stdout.Fd())); ok {
				return int(size.Rows), int(size.Cols)
			}
			return 24, 80
		},
	}

	if err := tui.Run(tui.Deps{DB: db, RepositoryID: repositoryID}, tasks, opts); err != nil {
		fmt.Fprintf(stderr, "vision: tui: %v\n", err)
		return 1
	}
	return 0
}
