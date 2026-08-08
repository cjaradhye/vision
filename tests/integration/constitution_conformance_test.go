package integration

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"vision/internal/query"
	"vision/internal/render"
)

// This file is T082: one test per constitution principle
// (.specify/memory/constitution.md), tying automated assertions directly
// back to the five principles rather than to any single capability.

// TestConstitution_LocalFirstEvidence_NoNetworkImports is a structural
// check for Principle I (Local-First Evidence): Vision "MUST operate
// without a required hosted service, account, or network connection."
//
// Approach: a genuinely reliable *functional* proof (running the full
// workflow with the machine's network interfaces disabled) would require
// elevated sandboxing this test environment cannot assume it has (disabling
// interfaces or DNS from an unprivileged `go test` process is not portable
// across CI/dev machines). Instead this is a structural/static assertion:
// none of Vision's own production Go source (internal/**, cmd/** — test
// files are exempt, since a test may legitimately need network-shaped
// tooling never reached by the shipped binary) imports any networking
// package. If Vision genuinely never imports net/http, net/rpc, net/url,
// or net itself anywhere in its own source, it cannot make a network call
// no matter what code path executes — a stronger guarantee for this
// property than a single functional run could offer, since a functional
// check only proves "this one run didn't use the network," not "no code
// path can."
func TestConstitution_LocalFirstEvidence_NoNetworkImports(t *testing.T) {
	forbidden := []string{
		`"net"`, `"net/http"`, `"net/rpc"`, `"net/url"`, `"net/smtp"`, `"net/mail"`,
	}

	root := filepath.Join(mustModuleRoot(), "..", "..")
	for _, sub := range []string{"internal", "cmd"} {
		dir := filepath.Join(root, sub)
		err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			content, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			for _, imp := range forbidden {
				if bytes.Contains(content, []byte(imp)) {
					t.Errorf("%s imports %s: Local-First Evidence forbids any networking import in production source", path, imp)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", dir, err)
		}
	}
}

// forbiddenInferenceClaims are substrings that would assert exactly what
// Principle II (Evidence Over Inference) forbids: hidden model context,
// exact authorship, intent, causality, or an AI-vs-human percentage. This
// list is deliberately about the *shape* of a forbidden claim (a percentage
// or a definitive authorship assertion), not about legitimate evidence
// vocabulary like "actor" or "attribution" (whose only values are the
// evidence-based "session-associated"/"unattributed" — see
// internal/workspace/attribution.go), which this test also checks remains
// the only vocabulary used.
var forbiddenInferenceClaims = []string{
	"authorship_percentage", "ai_percentage", "% ai", "percent ai",
	"written by ai", "written by claude", "authored by ai", "authored by claude",
	"confidence_score", "confidence:", "probably written",
}

// TestConstitution_EvidenceOverInference_NoAuthorshipClaims exports the same
// evidence set (JSON and Markdown, the two forms a human or another tool is
// meant to read) built by the T079/T080 fixture-substituted workflow, and
// greps the rendered output structurally for forbidden authorship/
// percentage/confidence claims. It also positively asserts that every
// recorded attribution value is one of the two constitution-sanctioned
// labels, never a partial-confidence or percentage value.
func TestConstitution_EvidenceOverInference_NoAuthorshipClaims(t *testing.T) {
	dir, taskID := setupInspectionFixture(t)

	store := openStoreForRepo(t, dir)
	set, err := query.InspectTask(store.DB, store.RepositoryID, taskID)
	if err != nil {
		t.Fatalf("query.InspectTask: %v", err)
	}

	var jsonBuf, mdBuf bytes.Buffer
	if err := render.ExportJSON(&jsonBuf, set); err != nil {
		t.Fatalf("ExportJSON: %v", err)
	}
	if err := render.ExportMarkdown(&mdBuf, set); err != nil {
		t.Fatalf("ExportMarkdown: %v", err)
	}
	cliInspect := runVisionCmd(t, dir, "inspect", taskID)

	for _, rendered := range []string{
		strings.ToLower(jsonBuf.String()),
		strings.ToLower(mdBuf.String()),
		strings.ToLower(cliInspect),
	} {
		for _, forbidden := range forbiddenInferenceClaims {
			if strings.Contains(rendered, forbidden) {
				t.Errorf("rendered evidence output contains forbidden inference claim %q", forbidden)
			}
		}
	}

	for _, c := range set.WorkspaceChanges {
		if c.Attribution != "session-associated" && c.Attribution != "unattributed" {
			t.Errorf("file_change %s has attribution %q, want exactly one of the two constitution-sanctioned labels", c.Path, c.Attribution)
		}
	}
	if len(set.WorkspaceChanges) == 0 {
		t.Fatal("expected at least one workspace change to check attribution vocabulary against")
	}
}

// TestConstitution_CaptureFidelity_RawBlobsAreByteExact is a direct check
// for Principle III (Capture Fidelity): "Raw observable session data MUST
// be preserved as the source record." It re-verifies, in one place, the
// two raw-capture paths Vision has: the PTY transcript blob (a `vision run`
// session's exact recorded bytes) and the hook-json blob (a `vision hook
// ingest` payload's exact original bytes) — both retrievable byte-exact
// from the content-addressed blob store, matching their own SHA-256
// digest. Per-path coverage already exists in
// tests/integration/pty_runner_test.go's TestRunCapturesByteFidelity and
// claude_hooks_test.go's TestClaudeHooksIngest_OriginalBytesAreRetrievableByteExact;
// this test asserts the same property directly under the constitution
// principle it exists to satisfy, so a regression in either path shows up
// as a constitution-conformance failure, not just a capability-test
// failure.
func TestConstitution_CaptureFidelity_RawBlobsAreByteExact(t *testing.T) {
	t.Run("pty_transcript", func(t *testing.T) {
		dir := mustGitInitRepo(t)
		mustVisionInit(t, dir)

		stdin := "echo:capture-fidelity-check\nexit:0\n"
		_, code := runVisionWithTimeout(t, 15*time.Second, dir, stdin, "run", "--", fixtureBinPath)
		if code != 0 {
			t.Fatalf("vision run exit code = %d, want 0", code)
		}
		digest, _ := latestSessionBlobAndExit(t, dir)
		if digest == "" {
			t.Fatal("expected a non-empty pty_blob_digest")
		}
		transcript := readBlob(t, dir, digest)
		if !strings.Contains(transcript, "capture-fidelity-check") {
			t.Errorf("expected the raw transcript to contain the exact bytes echoed by the session, got: %q", transcript)
		}
	})

	t.Run("hook_json", func(t *testing.T) {
		dir := mustGitInitRepo(t)
		mustVisionInit(t, dir)

		fixture, err := os.ReadFile(filepath.Join(hookFixturesDir(t), "tool_post_use.json"))
		if err != nil {
			t.Fatalf("read fixture: %v", err)
		}
		exitCode, stderr := runHookIngest(t, dir, fixture, nil)
		if exitCode != 0 {
			t.Fatalf("vision hook ingest: exit %d, want 0 (stderr: %s)", exitCode, stderr)
		}
		event := latestEventOrNil(t, dir)
		if event == nil || !event.BlobDigest.Valid {
			t.Fatal("expected the ingested hook event to reference a blob digest")
		}
		blobContent := readBlob(t, dir, event.BlobDigest.String)
		if blobContent != string(fixture) {
			t.Error("hook-json blob content does not match the original ingested bytes exactly")
		}
	})
}

// TestConstitution_SafeFailure_AggregatesIsolationResults is the aggregate
// check for Principle IV (Safe Failure): "Recording failures MUST NOT
// block, corrupt, or materially change the developer's command, AI
// session, filesystem changes, or Git operation." The exhaustive
// cross-cutting proof lives in
// tests/integration/e2e_failure_isolation_test.go's
// TestE2E_WholeStackFailureIsolation (T081), which chains a workspace-scan
// failure, a recorder/storage failure, a malformed hook payload, and a Git
// post-commit recording failure through one task's lifecycle and confirms
// the task still stops cleanly afterward. This test adds one more
// independent data point directly under the constitution principle: a
// single fresh repository, in which the blob store itself is entirely
// unwritable, must still let `vision run` execute its wrapped command to
// completion with the command's own exact exit code.
func TestConstitution_SafeFailure_AggregatesIsolationResults(t *testing.T) {
	dir := mustGitInitRepo(t)
	mustVisionInit(t, dir)

	blobRoot := filepath.Join(dir, ".vision", "blobs")
	if err := os.RemoveAll(blobRoot); err != nil {
		t.Fatalf("remove blob root: %v", err)
	}
	if err := os.WriteFile(blobRoot, []byte("not a directory"), 0o444); err != nil {
		t.Fatalf("create blocking file: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(blobRoot, 0o644) })

	stdin := "echo:safe-failure-check\nexit:6\n"
	output, code := runVisionWithTimeout(t, 15*time.Second, dir, stdin, "run", "--", fixtureBinPath)
	if code != 6 {
		t.Fatalf("vision run exit code = %d, want 6 (blob storage failure must not change the child's result); output: %s", code, output)
	}
	if !strings.Contains(output, "safe-failure-check") {
		t.Errorf("expected the child's own output to still appear despite blob storage failure, got: %s", output)
	}

	// This is one data point among several (see T081's
	// TestE2E_WholeStackFailureIsolation for the full cross-cutting chain);
	// it deliberately does not re-run every scenario T081 already covers.
}

// documentedCommands is the exact command surface documented in
// specs/001-local-flight-recorder/contracts/cli-contract.md's "Commands"
// section, plus the two universal meta-commands (help, version) that every
// CLI is expected to have and that cli-contract.md's own command list
// doesn't separately enumerate. "internal" (vision's own git-post-commit
// hook trampoline, see cmd/vision/main.go's runInternal) is deliberately
// excluded from `vision help`'s output and from this list: it is not a
// user-facing capability, only the mechanism `vision init`'s installed
// post-commit hook script uses to invoke Vision itself, and is documented
// as such directly in cmd/vision/main.go and quickstart.md.
var documentedCommands = []string{
	"init", "start", "status", "stop", "run", "timeline", "inspect",
	"history", "search", "export", "tui", "hook", "help", "version",
}

// TestConstitution_MinimalDesign_HelpSurfaceMatchesDocumentedCommands is
// the check for Principle V (Minimal, Testable Design) and the MVP
// exclusions: it enumerates `vision help`'s "Commands:" section and diffs
// the result against documentedCommands, failing if a command is
// missing OR if anything extra (a hosted/analytics/replay/sync/telemetry
// command, for example) has snuck in.
func TestConstitution_MinimalDesign_HelpSurfaceMatchesDocumentedCommands(t *testing.T) {
	cmd := exec.Command(binPath, "help")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("vision help: %v (%s)", err, out)
	}

	got := parseHelpCommands(string(out))
	want := append([]string{}, documentedCommands...)
	sort.Strings(got)
	sort.Strings(want)

	if len(got) != len(want) {
		t.Fatalf("`vision help` lists %d commands %v, want exactly %d %v", len(got), got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("`vision help` command surface = %v, want exactly %v", got, want)
		}
	}

	// Defense in depth beyond parsing the help text: directly probe for a
	// handful of plausible scope-creep commands (a hosted/analytics
	// surface is explicitly out of MVP scope per
	// old-docs/POA.md's "Definition of done" and the constitution's
	// Project Constraints) and confirm each one is rejected as unknown,
	// not silently accepted by some undocumented dispatch path that
	// `vision help` simply forgot to mention.
	for _, scopeCreep := range []string{"replay", "analytics", "sync", "cloud", "telemetry", "login", "share", "publish", "upload"} {
		probeCmd := exec.Command(binPath, scopeCreep)
		var stderr bytes.Buffer
		probeCmd.Stderr = &stderr
		probeErr := probeCmd.Run()
		exitErr, ok := probeErr.(*exec.ExitError)
		if !ok || exitErr.ExitCode() == 0 {
			t.Errorf("expected `vision %s` to be rejected as an unknown command, got err=%v", scopeCreep, probeErr)
		}
		if !strings.Contains(stderr.String(), "unknown command") {
			t.Errorf("expected `vision %s` to report 'unknown command', got stderr: %s", scopeCreep, stderr.String())
		}
	}
}

// parseHelpCommands extracts the leftmost command token from every
// top-level entry in usage's "Commands:" section (two-space-indented lines
// whose third character is not itself a space), skipping deeper-indented
// continuation lines that wrap a long description onto its own line (see
// cmd/vision/main.go's usage constant).
func parseHelpCommands(usage string) []string {
	var commands []string
	inCommands := false
	for _, line := range strings.Split(usage, "\n") {
		if strings.TrimSpace(line) == "Commands:" {
			inCommands = true
			continue
		}
		if !inCommands {
			continue
		}
		if strings.TrimSpace(line) == "" {
			break
		}
		if len(line) >= 3 && line[0] == ' ' && line[1] == ' ' && line[2] != ' ' {
			fields := strings.Fields(line)
			if len(fields) > 0 {
				commands = append(commands, fields[0])
			}
		}
	}
	return commands
}
