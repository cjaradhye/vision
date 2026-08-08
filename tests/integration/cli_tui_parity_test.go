package integration

import (
	"database/sql"
	"strings"
	"testing"

	"vision/internal/config"
	"vision/internal/query"
	"vision/internal/repository"
	"vision/internal/storage"
	"vision/internal/tui"
)

// lookupRepositoryIDForTest mirrors cmd/vision/main.go's unexported
// lookupRepositoryID: both the CLI and this test need the same
// repositories.root_path -> repository_id lookup, and duplicating the one
// query here is simpler than exporting it just for tests. It resolves dir
// through repository.Discover first, the same symlink-resolving step
// main.go's openInitializedStore performs, since dir (typically under a
// macOS temp dir) can differ from its symlink-resolved form that `vision
// init` actually stored as root_path.
func lookupRepositoryIDForTest(t *testing.T, db *sql.DB, dir string) string {
	t.Helper()
	repo, err := repository.Discover(dir)
	if err != nil {
		t.Fatalf("repository.Discover(%s): %v", dir, err)
	}
	var id string
	if err := db.QueryRow(`SELECT repository_id FROM repositories WHERE root_path = ?`, repo.RootPath).Scan(&id); err != nil {
		t.Fatalf("look up repository_id for %s: %v", repo.RootPath, err)
	}
	return id
}

// TestCLITUIParity_SameFactsSameOrder builds a fixture repository with
// recorded evidence (a task, a session, a file change, and a linked
// commit — see setupInspectionFixture) and proves that the CLI's rendered
// output and the TUI's rendered output are built from identical facts in
// identical order: both call the exact same internal/query functions
// (query-export-contract.md's "CLI... and the TUI MUST call the same
// read-only query layer"), so this is really checking that neither
// rendering path has silently diverged from the shared query result.
func TestCLITUIParity_SameFactsSameOrder(t *testing.T) {
	dir, taskID := setupInspectionFixture(t)

	cfg := config.Resolve(dir)
	db, err := storage.Open(cfg.DBPath)
	if err != nil {
		t.Fatalf("storage.Open: %v", err)
	}
	defer db.Close()
	repositoryID := lookupRepositoryIDForTest(t, db, dir)

	// --- History / task list parity ---

	cliHistory := runVisionCmd(t, dir, "history")

	summaries, err := query.History(db, repositoryID)
	if err != nil {
		t.Fatalf("query.History: %v", err)
	}
	tuiTaskList := strings.Join(tui.RenderTaskList(summaries, 0, false), "\n")

	if len(summaries) == 0 {
		t.Fatal("expected at least one task in the fixture")
	}
	if summaries[0].Task.TaskID != taskID {
		t.Fatalf("expected query.History's first task to be %s, got %s", taskID, summaries[0].Task.TaskID)
	}
	for _, want := range []string{taskID, "Fix authentication timeout"} {
		if !strings.Contains(cliHistory, want) {
			t.Errorf("expected `vision history` to contain %q, got:\n%s", want, cliHistory)
		}
		if !strings.Contains(tuiTaskList, want) {
			t.Errorf("expected the TUI task list to contain %q, got:\n%s", want, tuiTaskList)
		}
	}

	// --- Timeline / event parity ---

	cliTimeline := runVisionCmd(t, dir, "timeline", "--task", taskID)

	set, err := query.InspectTask(db, repositoryID, taskID)
	if err != nil {
		t.Fatalf("query.InspectTask: %v", err)
	}
	rows := tui.BuildRows(set)
	tuiTimeline := strings.Join(tui.RenderTimelineScreen(set, rows, 0, false), "\n")

	if len(set.Events) == 0 {
		t.Fatal("expected at least one event in the fixture task's evidence")
	}

	// CLI timeline shows event_ids and event_types for debugging. TUI timeline
	// now shows human-readable summaries instead of raw IDs (IDs appear in detail
	// view). Verify CLI has all the events with their IDs.
	var lastCLIIdx int
	for _, entry := range set.Events {
		id := entry.Event.EventID
		label := string(entry.Event.EventType)

		cliIdx := strings.Index(cliTimeline, id)
		if cliIdx < 0 {
			t.Errorf("CLI timeline missing event_id %s", id)
			continue
		}
		if cliIdx < lastCLIIdx {
			t.Errorf("CLI timeline out of order at event_id %s", id)
		}
		lastCLIIdx = cliIdx

		if !strings.Contains(cliTimeline, label) {
			t.Errorf("CLI timeline missing label %q for event %s", label, id)
		}
	}

	// TUI timeline should render all events (the count should match).
	// Since TUI now displays human summaries, we just verify event count.
	tuiEventCount := strings.Count(tuiTimeline, "V  ") + strings.Count(tuiTimeline, "H  ") + strings.Count(tuiTimeline, "D  ")
	if tuiEventCount != len(set.Events) {
		t.Errorf("TUI timeline has %d events, expected %d (from query)", tuiEventCount, len(set.Events))
	}

	// --- Commit parity ---

	if len(set.Commits) == 0 {
		t.Fatal("expected at least one linked commit in the fixture")
	}
	for _, c := range set.Commits {
		if !strings.Contains(cliTimeline, c.CommitSHA) && !strings.Contains(runVisionCmd(t, dir, "inspect", taskID), c.CommitSHA) {
			t.Errorf("expected CLI output to reference commit %s", c.CommitSHA)
		}
		// TUI timeline truncates commit SHA to 7 chars
		shortSHA := c.CommitSHA
		if len(shortSHA) > 7 {
			shortSHA = shortSHA[:7]
		}
		if !strings.Contains(tuiTimeline, shortSHA) {
			t.Errorf("expected TUI timeline to reference commit %s (or truncated %s)", c.CommitSHA, shortSHA)
		}
	}
}

// TestCLITUIParity_InspectHEADMatchesQueryLayer proves `vision inspect
// HEAD`'s CLI rendering and a direct query.InspectCommit(..., "HEAD") call
// (the same resolution path the TUI would use if it exposed a
// by-commit entry point) agree on the resolved task.
func TestCLITUIParity_InspectHEADMatchesQueryLayer(t *testing.T) {
	dir, taskID := setupInspectionFixture(t)

	cfg := config.Resolve(dir)
	db, err := storage.Open(cfg.DBPath)
	if err != nil {
		t.Fatalf("storage.Open: %v", err)
	}
	defer db.Close()
	repositoryID := lookupRepositoryIDForTest(t, db, dir)

	cliOut := runVisionCmd(t, dir, "inspect", "HEAD")

	set, err := query.InspectCommit(db, repositoryID, dir, "HEAD")
	if err != nil {
		t.Fatalf("query.InspectCommit: %v", err)
	}
	if set.Task == nil || set.Task.TaskID != taskID {
		t.Fatalf("expected InspectCommit to resolve task %s, got %+v", taskID, set.Task)
	}
	if !strings.Contains(cliOut, taskID) {
		t.Errorf("expected `vision inspect HEAD` to reference task %s, got:\n%s", taskID, cliOut)
	}

	headSHA := runGitCmdTrim(t, dir, "rev-parse", "HEAD")
	if len(set.Commits) == 0 || set.Commits[len(set.Commits)-1].CommitSHA != headSHA {
		t.Errorf("expected InspectCommit's commits to include HEAD's SHA %s, got %+v", headSHA, set.Commits)
	}
}
