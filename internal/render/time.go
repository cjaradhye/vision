package render

import "time"

// DisplayLocation is the timezone human-facing renderers (CLI, Markdown
// export, TUI) convert persisted UTC timestamps into before formatting.
// Persisted timestamps in the database remain UTC always (data-model.md);
// this only changes what's shown to a person. Defaults to the machine's
// configured local timezone. Tests that need deterministic output
// regardless of the machine running them override this package variable.
var DisplayLocation = time.Local

// FormatLocal formats t in DisplayLocation using layout.
func FormatLocal(t time.Time, layout string) string {
	return t.In(DisplayLocation).Format(layout)
}
