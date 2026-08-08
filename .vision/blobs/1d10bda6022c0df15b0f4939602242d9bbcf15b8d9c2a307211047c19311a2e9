package claudehooks

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func readJSON(t *testing.T, path string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var v map[string]any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	return v
}

func TestInstall_CreatesSettingsFileWhenNonePresent(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, ".claude", "settings.json")

	if err := Install(settingsPath, "/usr/local/bin/vision"); err != nil {
		t.Fatalf("Install: %v", err)
	}

	root := readJSON(t, settingsPath)
	hooks, ok := root["hooks"].(map[string]any)
	if !ok {
		t.Fatalf("hooks key missing or wrong type: %#v", root["hooks"])
	}
	for _, eventName := range ManagedHookEventNames {
		if _, ok := hooks[eventName]; !ok {
			t.Errorf("missing hooks[%q]", eventName)
		}
	}
}

func TestInstall_PreservesExistingUnrelatedHooksAndKeys(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0o755); err != nil {
		t.Fatal(err)
	}

	existing := `{
		"otherTopLevelSetting": {"nested": true},
		"hooks": {
			"PreToolUse": [
				{"matcher": "Bash", "hooks": [{"type": "command", "command": "some-other-tool hook"}]}
			],
			"SessionStart": [
				{"hooks": [{"type": "command", "command": "some-other-tool session-start"}]}
			]
		}
	}`
	if err := os.WriteFile(settingsPath, []byte(existing), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := Install(settingsPath, "/usr/local/bin/vision"); err != nil {
		t.Fatalf("Install: %v", err)
	}

	root := readJSON(t, settingsPath)
	if root["otherTopLevelSetting"] == nil {
		t.Error("unrelated top-level key was dropped")
	}

	hooks := root["hooks"].(map[string]any)
	preToolUse := hooks["PreToolUse"].([]any)
	if len(preToolUse) != 2 {
		t.Fatalf("PreToolUse has %d entries, want 2 (existing + vision's)", len(preToolUse))
	}
	firstEntry := preToolUse[0].(map[string]any)
	if firstEntry["matcher"] != "Bash" {
		t.Errorf("existing PreToolUse entry was disturbed: %#v", firstEntry)
	}

	sessionStart := hooks["SessionStart"].([]any)
	if len(sessionStart) != 2 {
		t.Fatalf("SessionStart has %d entries, want 2 (existing + vision's)", len(sessionStart))
	}

	if !hasVisionCommand(preToolUse, HookCommand("/usr/local/bin/vision")) {
		t.Error("vision's PreToolUse entry was not installed")
	}
}

func TestInstall_IsIdempotent(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, ".claude", "settings.json")

	if err := Install(settingsPath, "/usr/local/bin/vision"); err != nil {
		t.Fatalf("first Install: %v", err)
	}
	if err := Install(settingsPath, "/usr/local/bin/vision"); err != nil {
		t.Fatalf("second Install: %v", err)
	}

	root := readJSON(t, settingsPath)
	hooks := root["hooks"].(map[string]any)
	for _, eventName := range ManagedHookEventNames {
		entries := hooks[eventName].([]any)
		if len(entries) != 1 {
			t.Errorf("hooks[%q] has %d entries after installing twice, want 1", eventName, len(entries))
		}
	}
}

func TestInstall_TwoDifferentBinaryPathsBothPresent(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, ".claude", "settings.json")

	if err := Install(settingsPath, "/opt/a/vision"); err != nil {
		t.Fatalf("Install a: %v", err)
	}
	if err := Install(settingsPath, "/opt/b/vision"); err != nil {
		t.Fatalf("Install b: %v", err)
	}

	root := readJSON(t, settingsPath)
	hooks := root["hooks"].(map[string]any)
	entries := hooks["SessionStart"].([]any)
	if len(entries) != 2 {
		t.Fatalf("SessionStart has %d entries, want 2 (one per binary path)", len(entries))
	}
}

func TestUninstall_RemovesOnlyVisionEntries(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0o755); err != nil {
		t.Fatal(err)
	}
	existing := `{
		"hooks": {
			"PreToolUse": [
				{"matcher": "Bash", "hooks": [{"type": "command", "command": "some-other-tool hook"}]}
			]
		}
	}`
	if err := os.WriteFile(settingsPath, []byte(existing), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := Install(settingsPath, "/usr/local/bin/vision"); err != nil {
		t.Fatalf("Install: %v", err)
	}
	if err := Uninstall(settingsPath, "/usr/local/bin/vision"); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}

	root := readJSON(t, settingsPath)
	hooks := root["hooks"].(map[string]any)
	preToolUse := hooks["PreToolUse"].([]any)
	if len(preToolUse) != 1 {
		t.Fatalf("PreToolUse has %d entries after uninstall, want 1 (only the pre-existing one)", len(preToolUse))
	}
	remaining := preToolUse[0].(map[string]any)
	if remaining["matcher"] != "Bash" {
		t.Errorf("pre-existing PreToolUse entry was disturbed: %#v", remaining)
	}

	for _, eventName := range ManagedHookEventNames {
		if eventName == "PreToolUse" {
			continue
		}
		entries, _ := hooks[eventName].([]any)
		if len(entries) != 0 {
			t.Errorf("hooks[%q] still has entries after uninstall: %#v", eventName, entries)
		}
	}
}

func TestUninstall_NoSettingsFile_IsNoop(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, ".claude", "settings.json")

	if err := Uninstall(settingsPath, "/usr/local/bin/vision"); err != nil {
		t.Fatalf("Uninstall on missing file: %v", err)
	}
	if _, err := os.Stat(settingsPath); !os.IsNotExist(err) {
		t.Errorf("Uninstall on a missing file must not create one, stat err = %v", err)
	}
}

func TestUninstall_IsIdempotent(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, ".claude", "settings.json")

	if err := Install(settingsPath, "/usr/local/bin/vision"); err != nil {
		t.Fatalf("Install: %v", err)
	}
	if err := Uninstall(settingsPath, "/usr/local/bin/vision"); err != nil {
		t.Fatalf("first Uninstall: %v", err)
	}
	if err := Uninstall(settingsPath, "/usr/local/bin/vision"); err != nil {
		t.Fatalf("second Uninstall: %v", err)
	}
}
