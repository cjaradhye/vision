package integration

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite" // registers the "sqlite" driver used to inspect vision.db directly
)

// hookFixturesDir returns the shared tests/fixtures/claude-hooks directory
// used by internal/claudehooks's own unit tests and by these integration
// tests, so both stay in sync against a single manifest.
func hookFixturesDir(t *testing.T) string {
	t.Helper()
	return filepath.Join(mustModuleRoot(), "..", "..", "tests", "fixtures", "claude-hooks")
}

type hookFixtureManifestEntry struct {
	File                 string   `json:"file"`
	ValidJSON            bool     `json:"valid_json"`
	Category             string   `json:"category"`
	ExpectEventType      string   `json:"expect_event_type"`
	ExpectActor          string   `json:"expect_actor"`
	ExpectStatus         string   `json:"expect_status"`
	ExpectOriginalType   string   `json:"expect_original_type"`
	ExpectRetainedFields []string `json:"expect_retained_fields"`
}

type hookFixtureManifest struct {
	Fixtures []hookFixtureManifestEntry `json:"fixtures"`
}

func loadHookFixtureManifest(t *testing.T) hookFixtureManifest {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(hookFixturesDir(t), "manifest.json"))
	if err != nil {
		t.Fatalf("read manifest.json: %v", err)
	}
	var m hookFixtureManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("parse manifest.json: %v", err)
	}
	return m
}

// runHookIngest pipes fixture bytes into `vision hook ingest` inside dir,
// with the given extra environment variables (on top of the current
// process's own environment, mirroring how a real child process inherits
// its parent's environment). It returns the exit code and captured
// stderr; per the hook contract, the exit code must always be 0.
func runHookIngest(t *testing.T, dir string, fixture []byte, env []string) (exitCode int, stderr string) {
	t.Helper()
	cmd := exec.Command(binPath, "hook", "ingest")
	cmd.Dir = dir
	cmd.Stdin = bytes.NewReader(fixture)
	cmd.Env = append(os.Environ(), env...)
	var errBuf bytes.Buffer
	cmd.Stderr = &errBuf

	err := cmd.Run()
	if err == nil {
		return 0, errBuf.String()
	}
	exitErr, ok := err.(*exec.ExitError)
	if !ok {
		t.Fatalf("vision hook ingest: failed to run at all: %v (stderr: %s)", err, errBuf.String())
	}
	return exitErr.ExitCode(), errBuf.String()
}

func digestOf(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

// latestEvent describes the row this test cares about from the events
// table, using the same column set recorder.Event exposes.
type latestEvent struct {
	RepositoryID string
	TaskID       sql.NullString
	SessionID    sql.NullString
	Actor        string
	EventType    string
	Status       string
	PayloadJSON  string
	BlobDigest   sql.NullString
}

func latestEventOrNil(t *testing.T, dir string) *latestEvent {
	t.Helper()
	db := openVisionDB(t, dir)
	defer db.Close()

	var e latestEvent
	err := db.QueryRow(
		`SELECT repository_id, task_id, session_id, actor, event_type, status, payload_json, blob_digest
		 FROM events ORDER BY sequence DESC LIMIT 1`,
	).Scan(&e.RepositoryID, &e.TaskID, &e.SessionID, &e.Actor, &e.EventType, &e.Status, &e.PayloadJSON, &e.BlobDigest)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		t.Fatalf("query latest event: %v", err)
	}
	return &e
}

// eventOfTypeOrNil returns the most recent event row matching eventType.
// Needed because a file-editing hook now also triggers an immediate
// workspace snapshot capture (workspace_snapshot/file_change events with a
// later sequence number), so "the latest event overall" is no longer always
// "the event this fixture directly produced" for file-change fixtures.
func eventOfTypeOrNil(t *testing.T, dir, eventType string) *latestEvent {
	t.Helper()
	db := openVisionDB(t, dir)
	defer db.Close()

	var e latestEvent
	err := db.QueryRow(
		`SELECT repository_id, task_id, session_id, actor, event_type, status, payload_json, blob_digest
		 FROM events WHERE event_type = ? ORDER BY sequence DESC LIMIT 1`, eventType,
	).Scan(&e.RepositoryID, &e.TaskID, &e.SessionID, &e.Actor, &e.EventType, &e.Status, &e.PayloadJSON, &e.BlobDigest)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		t.Fatalf("query event of type %q: %v", eventType, err)
	}
	return &e
}

func countEvents(t *testing.T, dir string) int {
	t.Helper()
	db := openVisionDB(t, dir)
	defer db.Close()

	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM events`).Scan(&n); err != nil {
		t.Fatalf("count events: %v", err)
	}
	return n
}

func countEventsOfType(t *testing.T, dir, eventType string) int {
	t.Helper()
	db := openVisionDB(t, dir)
	defer db.Close()

	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM events WHERE event_type = ?`, eventType).Scan(&n); err != nil {
		t.Fatalf("count events of type %q: %v", eventType, err)
	}
	return n
}

// TestClaudeHooksIngest_ExitCodeIsAlwaysZero pipes every fixture from the
// manifest into `vision hook ingest`, with and without correlation
// environment variables, and asserts the exit code is always 0 — the
// single most important guarantee of contracts/hook-contract.md's
// fail-open rules.
func TestClaudeHooksIngest_ExitCodeIsAlwaysZero(t *testing.T) {
	manifest := loadHookFixtureManifest(t)
	dir := mustGitInitRepo(t)
	cmd := exec.Command(binPath, "init")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("vision init: %v (%s)", err, out)
	}

	for _, entry := range manifest.Fixtures {
		fixture, err := os.ReadFile(filepath.Join(hookFixturesDir(t), entry.File))
		if err != nil {
			t.Fatalf("read fixture %s: %v", entry.File, err)
		}

		t.Run(entry.File+"/no_env", func(t *testing.T) {
			exitCode, stderr := runHookIngest(t, dir, fixture, nil)
			if exitCode != 0 {
				t.Errorf("exit code = %d, want 0 (stderr: %s)", exitCode, stderr)
			}
		})
		t.Run(entry.File+"/with_env", func(t *testing.T) {
			exitCode, stderr := runHookIngest(t, dir, fixture, []string{
				"VISION_HOOK_INGEST=1",
			})
			if exitCode != 0 {
				t.Errorf("exit code = %d, want 0 (stderr: %s)", exitCode, stderr)
			}
		})
	}
}

// TestClaudeHooksIngest_OriginalBytesAreRetrievableByteExact proves the
// exact input JSON bytes are preserved as a hook-json blob addressed by
// their own SHA-256 digest, for a known-good fixture.
func TestClaudeHooksIngest_OriginalBytesAreRetrievableByteExact(t *testing.T) {
	dir := mustGitInitRepo(t)
	cmd := exec.Command(binPath, "init")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("vision init: %v (%s)", err, out)
	}

	fixture, err := os.ReadFile(filepath.Join(hookFixturesDir(t), "tool_post_use.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	exitCode, stderr := runHookIngest(t, dir, fixture, nil)
	if exitCode != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", exitCode, stderr)
	}

	event := latestEventOrNil(t, dir)
	if event == nil {
		t.Fatal("expected an event to have been recorded")
	}
	if !event.BlobDigest.Valid || event.BlobDigest.String == "" {
		t.Fatal("expected the event to reference a blob digest")
	}

	wantDigest := digestOf(fixture)
	if event.BlobDigest.String != wantDigest {
		t.Errorf("blob digest = %s, want %s", event.BlobDigest.String, wantDigest)
	}

	blobContent := readBlob(t, dir, event.BlobDigest.String)
	if blobContent != string(fixture) {
		t.Errorf("blob content does not match original fixture bytes exactly")
	}
}

// TestClaudeHooksIngest_NormalizesEveryKnownCategory drives every fixture
// through the real binary and checks the resulting event's event_type,
// actor, and status against the manifest's expectations.
func TestClaudeHooksIngest_NormalizesEveryKnownCategory(t *testing.T) {
	manifest := loadHookFixtureManifest(t)

	for _, entry := range manifest.Fixtures {
		if !entry.ValidJSON {
			continue // covered by TestClaudeHooksIngest_MalformedJSONProducesNoEvent
		}

		entry := entry
		t.Run(entry.File, func(t *testing.T) {
			dir := mustGitInitRepo(t)
			cmd := exec.Command(binPath, "init")
			cmd.Dir = dir
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("vision init: %v (%s)", err, out)
			}

			fixture, err := os.ReadFile(filepath.Join(hookFixturesDir(t), entry.File))
			if err != nil {
				t.Fatalf("read fixture: %v", err)
			}

			exitCode, stderr := runHookIngest(t, dir, fixture, nil)
			if exitCode != 0 {
				t.Fatalf("exit code = %d, want 0 (stderr: %s)", exitCode, stderr)
			}

			event := eventOfTypeOrNil(t, dir, entry.ExpectEventType)
			if event == nil {
				t.Fatalf("expected an event to have been recorded for %s", entry.File)
			}
			if event.EventType != entry.ExpectEventType {
				t.Errorf("event_type = %q, want %q", event.EventType, entry.ExpectEventType)
			}
			if event.Actor != entry.ExpectActor {
				t.Errorf("actor = %q, want %q", event.Actor, entry.ExpectActor)
			}
			if event.Status != entry.ExpectStatus {
				t.Errorf("status = %q, want %q", event.Status, entry.ExpectStatus)
			}

			var payload map[string]any
			if err := json.Unmarshal([]byte(event.PayloadJSON), &payload); err != nil {
				t.Fatalf("unmarshal stored payload: %v", err)
			}
			if entry.ExpectOriginalType != "" {
				if got, _ := payload["hook_event_name"].(string); got != entry.ExpectOriginalType {
					t.Errorf("payload[hook_event_name] = %q, want %q retained", got, entry.ExpectOriginalType)
				}
			}
			for _, field := range entry.ExpectRetainedFields {
				if _, ok := payload[field]; !ok {
					t.Errorf("payload missing retained field %q", field)
				}
			}
		})
	}
}

// TestClaudeHooksIngest_MalformedJSONProducesNoEventButStillExitsZero
// proves a malformed payload never blocks Claude Code (exit 0) and, per
// this implementation's documented choice, does not synthesize a
// normalized event from bytes it could not parse.
func TestClaudeHooksIngest_MalformedJSONProducesNoEventButStillExitsZero(t *testing.T) {
	dir := mustGitInitRepo(t)
	cmd := exec.Command(binPath, "init")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("vision init: %v (%s)", err, out)
	}

	fixture, err := os.ReadFile(filepath.Join(hookFixturesDir(t), "malformed.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	before := countEvents(t, dir)
	exitCode, stderr := runHookIngest(t, dir, fixture, nil)
	if exitCode != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", exitCode, stderr)
	}
	after := countEvents(t, dir)
	if after != before {
		t.Errorf("event count changed from %d to %d for malformed JSON; expected no new event", before, after)
	}

	diagPath := filepath.Join(dir, ".vision", "diagnostics.log")
	diag, err := os.ReadFile(diagPath)
	if err != nil {
		t.Fatalf("read diagnostics.log: %v", err)
	}
	if !strings.Contains(string(diag), "parse_payload") {
		t.Errorf("expected a parse_payload diagnostic, got: %s", diag)
	}
}

// TestClaudeHooksIngest_UnknownEventTypeBecomesHookUnknown proves an
// unrecognized (but valid) hook_event_name is retained as hook_unknown
// with the original type string still present in the stored payload, and
// that ingestion continues normally (exit 0, event recorded).
func TestClaudeHooksIngest_UnknownEventTypeBecomesHookUnknown(t *testing.T) {
	dir := mustGitInitRepo(t)
	cmd := exec.Command(binPath, "init")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("vision init: %v (%s)", err, out)
	}

	fixture, err := os.ReadFile(filepath.Join(hookFixturesDir(t), "unknown_event.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	exitCode, stderr := runHookIngest(t, dir, fixture, nil)
	if exitCode != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", exitCode, stderr)
	}

	event := latestEventOrNil(t, dir)
	if event == nil {
		t.Fatal("expected an event to have been recorded for an unknown hook_event_name")
	}
	if event.EventType != "hook_unknown" {
		t.Errorf("event_type = %q, want hook_unknown", event.EventType)
	}

	var payload map[string]any
	if err := json.Unmarshal([]byte(event.PayloadJSON), &payload); err != nil {
		t.Fatalf("unmarshal stored payload: %v", err)
	}
	if got, _ := payload["hook_event_name"].(string); got != "PreCompact" {
		t.Errorf("payload[hook_event_name] = %q, want PreCompact retained", got)
	}
}

// TestClaudeHooksIngest_CorrelatesWhenEnvVarsPresent proves that setting
// VISION_REPOSITORY_ID/VISION_TASK_ID/VISION_SESSION_ID (as `vision run --
// claude` would for its child process, and as that child would propagate
// to its own documented hook command) correlates the resulting event to
// the given task and session. It exercises the real end-to-end wiring:
// `vision start` creates a real task, `vision run` creates a real
// session and passes Vision's own environment variables to its child
// (see cmd/vision/run.go's hookCorrelationEnv), and this test captures
// those exact values from the child's own environment before feeding them
// to a separate `vision hook ingest` invocation, exactly as Claude Code's
// own hook command would inherit them from its parent process.
func TestClaudeHooksIngest_CorrelatesWhenEnvVarsPresent(t *testing.T) {
	dir := mustGitInitRepo(t)
	cmd := exec.Command(binPath, "init")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("vision init: %v (%s)", err, out)
	}

	startCmd := exec.Command(binPath, "start", "correlation fixture task")
	startCmd.Dir = dir
	if out, err := startCmd.CombinedOutput(); err != nil {
		t.Fatalf("vision start: %v (%s)", err, out)
	}

	repositoryID, taskID, sessionID := captureHookCorrelationEnvFromRealRun(t, dir)

	fixture, err := os.ReadFile(filepath.Join(hookFixturesDir(t), "prompt_submitted.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	env := []string{
		"VISION_REPOSITORY_ID=" + repositoryID,
		"VISION_TASK_ID=" + taskID,
		"VISION_SESSION_ID=" + sessionID,
		"VISION_HOOK_INGEST=1",
	}
	exitCode, stderr := runHookIngest(t, dir, fixture, env)
	if exitCode != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", exitCode, stderr)
	}

	event := latestEventOrNil(t, dir)
	if event == nil {
		t.Fatal("expected an event to have been recorded")
	}
	if !event.TaskID.Valid || event.TaskID.String != taskID {
		t.Errorf("task_id = %v, want %s", event.TaskID, taskID)
	}
	if !event.SessionID.Valid || event.SessionID.String != sessionID {
		t.Errorf("session_id = %v, want %s", event.SessionID, sessionID)
	}
}

// captureHookCorrelationEnvFromRealRun runs a trivial command through
// `vision run` (which creates a real session, correlated to whatever task
// is active) and has that command print the Vision-owned environment
// variables Vision passed to it, proving they are actually set on the
// child process rather than merely asserted by this package's own
// correlation unit tests.
func captureHookCorrelationEnvFromRealRun(t *testing.T, dir string) (repositoryID, taskID, sessionID string) {
	t.Helper()

	const marker = "VISION_ENV_CAPTURE:"
	cmd := exec.Command(binPath, "run", "--", "sh", "-c",
		"printf '"+marker+"%s|%s|%s\\n' \"$VISION_REPOSITORY_ID\" \"$VISION_TASK_ID\" \"$VISION_SESSION_ID\"")
	cmd.Dir = dir
	// `vision run` writes a capture warning banner to stderr before the
	// child ever runs; CombinedOutput interleaves that with the child's own
	// stdout, so the captured line is found by its marker prefix rather
	// than assumed to be the whole (or the last) line of output.
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("vision run: %v (%s)", err, out)
	}

	var captured string
	for _, line := range strings.Split(string(out), "\n") {
		if strings.Contains(line, marker) {
			captured = strings.TrimSpace(line[strings.Index(line, marker)+len(marker):])
			break
		}
	}
	if captured == "" {
		t.Fatalf("did not find %q line in vision run output: %q", marker, out)
	}

	parts := strings.Split(captured, "|")
	if len(parts) != 3 {
		t.Fatalf("expected repository|task|session in run output, got: %q", captured)
	}
	if parts[0] == "" || parts[1] == "" || parts[2] == "" {
		t.Fatalf("expected all three Vision-owned env vars to be set on the run child, got: %q", captured)
	}
	return parts[0], parts[1], parts[2]
}

// TestClaudeHooksIngest_UncorrelatedWhenEnvVarsAbsent proves that with no
// Vision-owned environment variables set, the event is still recorded
// (repository resolved from cwd) but with task_id/session_id explicitly
// null rather than guessed.
func TestClaudeHooksIngest_UncorrelatedWhenEnvVarsAbsent(t *testing.T) {
	dir := mustGitInitRepo(t)
	cmd := exec.Command(binPath, "init")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("vision init: %v (%s)", err, out)
	}

	fixture, err := os.ReadFile(filepath.Join(hookFixturesDir(t), "prompt_submitted.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	exitCode, stderr := runHookIngest(t, dir, fixture, nil)
	if exitCode != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", exitCode, stderr)
	}

	event := latestEventOrNil(t, dir)
	if event == nil {
		t.Fatal("expected an event to have been recorded")
	}
	if event.RepositoryID == "" {
		t.Error("repository_id should still resolve from cwd even without env vars")
	}
	if event.TaskID.Valid {
		t.Errorf("task_id = %v, want null/absent", event.TaskID)
	}
	if event.SessionID.Valid {
		t.Errorf("session_id = %v, want null/absent", event.SessionID)
	}
}

// TestClaudeHooksIngest_DelayedFixtureIsRecordedOnItsOwnSequence simulates
// a late/out-of-order hook delivery: the fixture is a SessionEnd payload
// piped in without any prior SessionStart for the same session_id in this
// test run. Vision must still record it using its own append sequence,
// never blocking on or assuming any particular delivery order.
func TestClaudeHooksIngest_DelayedFixtureIsRecordedOnItsOwnSequence(t *testing.T) {
	dir := mustGitInitRepo(t)
	cmd := exec.Command(binPath, "init")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("vision init: %v (%s)", err, out)
	}

	fixture, err := os.ReadFile(filepath.Join(hookFixturesDir(t), "delayed_session_ended.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	exitCode, stderr := runHookIngest(t, dir, fixture, nil)
	if exitCode != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", exitCode, stderr)
	}

	event := latestEventOrNil(t, dir)
	if event == nil {
		t.Fatal("expected the delayed SessionEnd to still be recorded")
	}
	if event.EventType != "session_ended" {
		t.Errorf("event_type = %q, want session_ended", event.EventType)
	}
}

// TestClaudeHooksIngest_FileChangeHookTriggersImmediateSnapshot proves the
// evidence-latency fix: ingesting a PostToolUse hook naming a file-editing
// tool (the "file_change" category) now captures a workspace snapshot
// immediately, in the same `vision hook ingest` invocation — not only at the
// next `vision start`/`vision stop`/`vision run` boundary. Before this fix,
// a file edited via a Claude tool call wouldn't show up as a file_change
// with real before/after evidence until the enclosing `vision run` session
// ended, which could be minutes after the edit actually happened.
func TestClaudeHooksIngest_FileChangeHookTriggersImmediateSnapshot(t *testing.T) {
	dir := mustGitInitRepo(t)
	cmd := exec.Command(binPath, "init")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("vision init: %v (%s)", err, out)
	}

	// No `vision start`/`vision run` boundary has happened yet, so there is
	// no workspace_snapshot event at all before ingestion.
	if got := countEventsOfType(t, dir, "workspace_snapshot"); got != 0 {
		t.Fatalf("expected no workspace_snapshot events before ingestion, got %d", got)
	}

	// Simulate the file edit actually having happened on disk, the same way
	// a real Edit/Write tool call would leave a new file behind.
	if err := os.WriteFile(filepath.Join(dir, "edited.go"), []byte("package example\n"), 0o644); err != nil {
		t.Fatalf("write simulated edit: %v", err)
	}

	fixture, err := os.ReadFile(filepath.Join(hookFixturesDir(t), "hook_file_changed.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	exitCode, stderr := runHookIngest(t, dir, fixture, nil)
	if exitCode != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", exitCode, stderr)
	}

	// The hook event itself was recorded, same as before this fix.
	if event := eventOfTypeOrNil(t, dir, "hook_file_changed"); event == nil {
		t.Fatal("expected the hook_file_changed event to still be recorded")
	}

	// The new behavior: a workspace snapshot was captured in the same
	// ingestion, with no `vision run`/`vision stop` boundary involved.
	if got := countEventsOfType(t, dir, "workspace_snapshot"); got == 0 {
		t.Fatal("expected an immediate workspace_snapshot event after a file_change hook, got none")
	}
	fileChange := eventOfTypeOrNil(t, dir, "file_change")
	if fileChange == nil {
		t.Fatal("expected an immediate file_change event for the newly created file")
	}

	var payload map[string]any
	if err := json.Unmarshal([]byte(fileChange.PayloadJSON), &payload); err != nil {
		t.Fatalf("unmarshal file_change payload: %v", err)
	}
	if path, _ := payload["path"].(string); path != "edited.go" {
		t.Errorf("file_change path = %q, want %q", path, "edited.go")
	}
	if changeType, _ := payload["change_type"].(string); changeType != "created" {
		t.Errorf("file_change change_type = %q, want %q", changeType, "created")
	}
}
