package integration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"vision/internal/claudehooks"
)

// TestClaudeHookInstaller_NonDestructiveAgainstExistingFixture proves the
// installer adds Vision's own documented-hook entries to a Claude Code
// settings fixture that already has an unrelated tool's hooks configured,
// without disturbing anything already there, and that installing twice is
// idempotent (no duplicate Vision entries).
//
// This test exercises internal/claudehooks.Install/Uninstall directly
// (rather than through a CLI subcommand) because installation is a
// one-time setup operation, not something `vision hook ingest` itself
// performs on every invocation; contracts/cli-contract.md and
// specs/001-local-flight-recorder/tasks.md scope T039's installer as a
// library the eventual `vision init`/setup flow calls, with its own
// dedicated tests here and in internal/claudehooks/installer_test.go.
func TestClaudeHookInstaller_NonDestructiveAgainstExistingFixture(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	preExisting := `{
		"permissions": {
			"allow": ["Bash(ls:*)"]
		},
		"hooks": {
			"PreToolUse": [
				{
					"matcher": "Bash",
					"hooks": [{"type": "command", "command": "some-other-tool pre-bash-hook"}]
				}
			],
			"PostToolUse": [
				{
					"matcher": "Edit",
					"hooks": [{"type": "command", "command": "some-other-tool post-edit-hook"}]
				}
			],
			"Notification": [
				{"hooks": [{"type": "command", "command": "some-other-tool notify"}]}
			]
		}
	}`
	if err := os.WriteFile(settingsPath, []byte(preExisting), 0o644); err != nil {
		t.Fatalf("write fixture settings file: %v", err)
	}

	binaryPath := "/usr/local/bin/vision"

	if err := claudehooks.Install(settingsPath, binaryPath); err != nil {
		t.Fatalf("Install: %v", err)
	}

	root := readSettingsFixture(t, settingsPath)

	if perms, ok := root["permissions"].(map[string]any); !ok || perms["allow"] == nil {
		t.Errorf("unrelated top-level 'permissions' key was disturbed: %#v", root["permissions"])
	}

	hooks := root["hooks"].(map[string]any)

	preToolUse := hooks["PreToolUse"].([]any)
	if len(preToolUse) != 2 {
		t.Fatalf("PreToolUse has %d entries after install, want 2 (existing + vision's)", len(preToolUse))
	}
	existingPreToolUse := preToolUse[0].(map[string]any)
	if existingPreToolUse["matcher"] != "Bash" {
		t.Errorf("pre-existing PreToolUse entry was disturbed: %#v", existingPreToolUse)
	}
	existingPreToolUseHooks := existingPreToolUse["hooks"].([]any)[0].(map[string]any)
	if existingPreToolUseHooks["command"] != "some-other-tool pre-bash-hook" {
		t.Errorf("pre-existing PreToolUse command was disturbed: %#v", existingPreToolUseHooks)
	}

	postToolUse := hooks["PostToolUse"].([]any)
	if len(postToolUse) != 2 {
		t.Fatalf("PostToolUse has %d entries after install, want 2 (existing + vision's)", len(postToolUse))
	}

	notification := hooks["Notification"].([]any)
	if len(notification) != 2 {
		t.Fatalf("Notification has %d entries after install, want 2 (existing + vision's)", len(notification))
	}

	// Events Vision manages but the fixture never mentioned must still be
	// created fresh (creating the "hooks" object must not have clobbered
	// unrelated event keys, and Vision must still register itself for
	// events with no pre-existing entries at all).
	for _, eventName := range []string{"UserPromptSubmit", "SessionStart", "SessionEnd"} {
		entries, ok := hooks[eventName].([]any)
		if !ok || len(entries) != 1 {
			t.Errorf("hooks[%q] = %#v, want exactly 1 (vision's own) entry", eventName, hooks[eventName])
		}
	}

	expectedCommand := claudehooks.HookCommand(binaryPath)
	if !hookEntriesContainCommand(t, hooks, "Notification", expectedCommand) {
		t.Errorf("Notification does not contain vision's command %q after install", expectedCommand)
	}

	// Install again: still non-destructive, and idempotent.
	if err := claudehooks.Install(settingsPath, binaryPath); err != nil {
		t.Fatalf("second Install: %v", err)
	}
	root = readSettingsFixture(t, settingsPath)
	hooks = root["hooks"].(map[string]any)
	if got := len(hooks["PreToolUse"].([]any)); got != 2 {
		t.Errorf("PreToolUse has %d entries after installing twice, want 2 (no duplicate vision entry)", got)
	}
	if got := len(hooks["Notification"].([]any)); got != 2 {
		t.Errorf("Notification has %d entries after installing twice, want 2 (no duplicate vision entry)", got)
	}

	// Uninstall removes only Vision's own entries.
	if err := claudehooks.Uninstall(settingsPath, binaryPath); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}
	root = readSettingsFixture(t, settingsPath)
	hooks = root["hooks"].(map[string]any)
	if got := len(hooks["PreToolUse"].([]any)); got != 1 {
		t.Errorf("PreToolUse has %d entries after uninstall, want 1 (only the pre-existing one)", got)
	}
	if got := len(hooks["Notification"].([]any)); got != 1 {
		t.Errorf("Notification has %d entries after uninstall, want 1 (only the pre-existing one)", got)
	}
	remainingPreToolUse := hooks["PreToolUse"].([]any)[0].(map[string]any)
	if remainingPreToolUse["matcher"] != "Bash" {
		t.Errorf("pre-existing PreToolUse entry was disturbed by uninstall: %#v", remainingPreToolUse)
	}
	if entries, ok := hooks["UserPromptSubmit"].([]any); ok && len(entries) != 0 {
		t.Errorf("UserPromptSubmit still has entries after uninstall: %#v", entries)
	}
}

// TestClaudeHookInstaller_CreatesFileWhenNoneExists proves Install can
// bootstrap a brand-new settings file (the common case for a fresh
// project with no `.claude/settings.json` at all).
func TestClaudeHookInstaller_CreatesFileWhenNoneExists(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, ".claude", "settings.json")

	if _, err := os.Stat(settingsPath); !os.IsNotExist(err) {
		t.Fatalf("expected no settings file yet, stat err = %v", err)
	}

	if err := claudehooks.Install(settingsPath, "vision"); err != nil {
		t.Fatalf("Install: %v", err)
	}

	root := readSettingsFixture(t, settingsPath)
	hooks, ok := root["hooks"].(map[string]any)
	if !ok {
		t.Fatalf("hooks key missing: %#v", root)
	}
	for _, eventName := range claudehooks.ManagedHookEventNames {
		if entries, ok := hooks[eventName].([]any); !ok || len(entries) != 1 {
			t.Errorf("hooks[%q] = %#v, want exactly 1 entry", eventName, hooks[eventName])
		}
	}
}

func readSettingsFixture(t *testing.T, path string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read settings file %s: %v", path, err)
	}
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		t.Fatalf("parse settings file %s: %v", path, err)
	}
	return root
}

func hookEntriesContainCommand(t *testing.T, hooks map[string]any, eventName, command string) bool {
	t.Helper()
	entries, ok := hooks[eventName].([]any)
	if !ok {
		return false
	}
	for _, entryRaw := range entries {
		entry, ok := entryRaw.(map[string]any)
		if !ok {
			continue
		}
		hookList, ok := entry["hooks"].([]any)
		if !ok {
			continue
		}
		for _, hRaw := range hookList {
			h, ok := hRaw.(map[string]any)
			if !ok {
				continue
			}
			if cmd, _ := h["command"].(string); cmd == command {
				return true
			}
		}
	}
	return false
}
