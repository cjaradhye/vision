package claudehooks

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// ManagedHookEventNames lists the documented Claude Code hook_event_name
// values (see hooks/settings.json's "hooks" key) that the installer
// registers Vision's own command under.
//
// Documented assumption about Claude Code's hook configuration schema:
// a project-level settings file (typically `.claude/settings.json`) has a
// top-level "hooks" object whose keys are these documented event names,
// each mapping to an array of {"matcher": "<tool matcher>", "hooks":
// [{"type": "command", "command": "<shell command>"}]} entries. "matcher"
// only applies to the two tool-scoped events (PreToolUse, PostToolUse);
// the other events' entries omit it, matching Claude Code's documented
// behavior of running unconditionally. If a real Claude Code installation
// uses different field names, this installer's non-destructive merge
// behavior (never deleting or rewriting anything it doesn't own) still
// holds — only the exact keys Vision itself writes would need updating.
var ManagedHookEventNames = []string{
	"PreToolUse",
	"PostToolUse",
	"UserPromptSubmit",
	"Notification",
	"SessionStart",
	"SessionEnd",
}

// matcherScopedEvents are the hook events whose entries carry a "matcher"
// field in Claude Code's documented schema.
var matcherScopedEvents = map[string]bool{
	"PreToolUse":  true,
	"PostToolUse": true,
}

// visionMatcher is the matcher Vision installs itself under for the two
// tool-scoped events: "*" means "every tool", since Vision ingests all
// documented tool hook traffic rather than one specific tool.
const visionMatcher = "*"

// HookCommand returns the shell command Vision installs into a documented
// hook entry for the given Vision binary path.
func HookCommand(binaryPath string) string {
	if binaryPath == "" {
		binaryPath = "vision"
	}
	return fmt.Sprintf("%s hook ingest", binaryPath)
}

// Install merges Vision's own hook command entries for every
// ManagedHookEventNames key into the Claude Code settings file at
// settingsPath, creating the file (and its parent directory) if it does
// not exist. The merge is non-destructive: any existing "hooks" entries
// for other tools, and any unrelated top-level settings keys, are read as
// generic JSON and written back byte-for-byte structurally unchanged,
// because Install parses into a generic map[string]any rather than a
// strict struct that would silently drop fields it doesn't know about.
//
// Install is idempotent: running it twice with the same binaryPath does
// not add a second Vision entry for any event.
func Install(settingsPath, binaryPath string) error {
	root, err := readSettings(settingsPath)
	if err != nil {
		return err
	}

	command := HookCommand(binaryPath)
	hooks := hooksObject(root)

	for _, eventName := range ManagedHookEventNames {
		entries, _ := hooks[eventName].([]any)
		if hasVisionCommand(entries, command) {
			continue
		}
		entry := map[string]any{
			"hooks": []any{
				map[string]any{"type": "command", "command": command},
			},
		}
		if matcherScopedEvents[eventName] {
			entry["matcher"] = visionMatcher
		}
		hooks[eventName] = append(entries, entry)
	}
	root["hooks"] = hooks

	return writeSettings(settingsPath, root)
}

// Uninstall removes only Vision's own hook command entries (matched by the
// exact command string HookCommand(binaryPath) produces) from the Claude
// Code settings file at settingsPath, leaving every other entry and every
// unrelated top-level key untouched. It is a no-op (not an error) if the
// file does not exist or has no matching entries; this is also the
// installer's "repair" path when re-run after a partial or stale install.
func Uninstall(settingsPath, binaryPath string) error {
	root, err := readSettings(settingsPath)
	if err != nil {
		return err
	}

	command := HookCommand(binaryPath)
	hooksRaw, ok := root["hooks"].(map[string]any)
	if !ok {
		return nil
	}

	changed := false
	for _, eventName := range ManagedHookEventNames {
		entries, ok := hooksRaw[eventName].([]any)
		if !ok {
			continue
		}
		filtered, removedAny := removeVisionCommand(entries, command)
		if removedAny {
			hooksRaw[eventName] = filtered
			changed = true
		}
	}
	if !changed {
		return nil
	}
	root["hooks"] = hooksRaw

	return writeSettings(settingsPath, root)
}

// hooksObject returns root's "hooks" value as a map[string]any, creating
// and attaching an empty one if it is absent or is not itself an object
// (the latter is treated as "nothing usable there yet" rather than an
// error, since Install must never fail just because of an unexpected
// shape in a file it doesn't own).
func hooksObject(root map[string]any) map[string]any {
	if hooks, ok := root["hooks"].(map[string]any); ok {
		return hooks
	}
	return map[string]any{}
}

// hasVisionCommand reports whether entries already contains a hook entry
// running exactly command.
func hasVisionCommand(entries []any, command string) bool {
	for _, entryRaw := range entries {
		entry, ok := entryRaw.(map[string]any)
		if !ok {
			continue
		}
		hooksList, ok := entry["hooks"].([]any)
		if !ok {
			continue
		}
		for _, hRaw := range hooksList {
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

// removeVisionCommand returns entries with command removed from every
// entry's "hooks" list, dropping any entry left with an empty "hooks" list
// as a result. Entries with unrelated commands (or additional commands
// alongside Vision's) are preserved with only the matching command
// removed.
func removeVisionCommand(entries []any, command string) (filtered []any, removedAny bool) {
	for _, entryRaw := range entries {
		entry, ok := entryRaw.(map[string]any)
		if !ok {
			filtered = append(filtered, entryRaw)
			continue
		}
		hooksList, ok := entry["hooks"].([]any)
		if !ok {
			filtered = append(filtered, entryRaw)
			continue
		}

		var remaining []any
		for _, hRaw := range hooksList {
			h, ok := hRaw.(map[string]any)
			if ok {
				if cmd, _ := h["command"].(string); cmd == command {
					removedAny = true
					continue
				}
			}
			remaining = append(remaining, hRaw)
		}

		if len(remaining) == 0 {
			// This entry existed only to run Vision's command; drop it
			// entirely rather than leaving a dangling empty "hooks" list.
			continue
		}
		entry["hooks"] = remaining
		filtered = append(filtered, entry)
	}
	return filtered, removedAny
}

// readSettings reads settingsPath and parses it as generic JSON. A missing
// file is not an error: it is treated as an empty settings object, since
// Install must be able to create the file from nothing.
func readSettings(settingsPath string) (map[string]any, error) {
	raw, err := os.ReadFile(settingsPath)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]any{}, nil
		}
		return nil, fmt.Errorf("claudehooks: read settings file %s: %w", settingsPath, err)
	}
	if len(raw) == 0 {
		return map[string]any{}, nil
	}

	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		return nil, fmt.Errorf("claudehooks: parse settings file %s: %w", settingsPath, err)
	}
	return root, nil
}

// writeSettings pretty-prints root and writes it to settingsPath,
// atomically (temp file + rename) and creating the parent directory if
// needed, so a crash mid-write never leaves a corrupt settings file.
func writeSettings(settingsPath string, root map[string]any) error {
	encoded, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return fmt.Errorf("claudehooks: encode settings file %s: %w", settingsPath, err)
	}
	encoded = append(encoded, '\n')

	dir := filepath.Dir(settingsPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("claudehooks: create settings directory %s: %w", dir, err)
	}

	tmp, err := os.CreateTemp(dir, ".tmp-settings-*")
	if err != nil {
		return fmt.Errorf("claudehooks: create temp settings file: %w", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath) // no-op once renamed

	if _, err := tmp.Write(encoded); err != nil {
		tmp.Close()
		return fmt.Errorf("claudehooks: write temp settings file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("claudehooks: close temp settings file: %w", err)
	}
	if err := os.Rename(tmpPath, settingsPath); err != nil {
		return fmt.Errorf("claudehooks: place settings file %s: %w", settingsPath, err)
	}
	return nil
}
