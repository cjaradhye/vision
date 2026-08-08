package render

import (
	"io"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

// Styling helpers shared by the CLI text renderers (cli.go) and the TUI
// (internal/tui). Every helper takes an explicit colored bool rather than
// relying on Lip Gloss's own automatic terminal detection (which assumes
// os.Stdout globally, and — crucially — silently strips all color whenever
// its output isn't a real TTY, e.g. under `go test` or when piped) —
// callers compute colored once from term.IsTerminal and NO_COLOR, so output
// stays deterministic when rendering into a buffer or pipe (as tests do),
// and callers keep full control of when styling is applied. styleRenderer is
// pinned to a fixed ANSI color profile via SetColorProfile — the
// constructor's termenv.WithProfile option alone isn't enough, since
// Renderer.ColorProfile re-detects from the environment unless
// SetColorProfile has explicitly marked the profile as fixed — precisely so
// that decision is never second-guessed by Lip Gloss's own ambient
// detection, and colored=true reliably produces ANSI output even when
// rendering into a buffer or pipe.
var styleRenderer = newStyleRenderer()

func newStyleRenderer() *lipgloss.Renderer {
	r := lipgloss.NewRenderer(io.Discard)
	r.SetColorProfile(termenv.ANSI)
	return r
}

var (
	styleBold    = styleRenderer.NewStyle().Bold(true)
	styleDim     = styleRenderer.NewStyle().Faint(true)
	styleReverse = styleRenderer.NewStyle().Reverse(true)

	categoryStyles = map[EvidenceCategory]lipgloss.Style{
		CategoryVisionObservation:  styleRenderer.NewStyle().Foreground(lipgloss.Color("4")), // blue
		CategoryDerivedObservation: styleRenderer.NewStyle().Foreground(lipgloss.Color("3")), // yellow
		CategoryStructuredEnrich:   styleRenderer.NewStyle().Foreground(lipgloss.Color("6")), // cyan
		CategoryRawEvidence:        styleRenderer.NewStyle().Foreground(lipgloss.Color("2")), // green
	}

	categoryLetters = map[EvidenceCategory]string{
		CategoryVisionObservation:  "V",
		CategoryDerivedObservation: "D",
		CategoryStructuredEnrich:   "H",
		CategoryRawEvidence:        "R",
	}
)

// CategoryBadge returns category's single-letter badge, styled with its
// color when colored is true. The letter is always the primary signal —
// legible with NO_COLOR or in monochrome; color is enhancement only.
func CategoryBadge(category EvidenceCategory, colored bool) string {
	letter, ok := categoryLetters[category]
	if !ok {
		letter = "?"
	}
	if !colored {
		return letter
	}
	style, ok := categoryStyles[category]
	if !ok {
		style = categoryStyles[CategoryRawEvidence]
	}
	return style.Render(letter)
}

// StyledCategoryLabel renders text (typically a category's full name or a
// bracketed label like "[vision observation]") in that category's color
// when colored is true, unchanged otherwise. Unlike CategoryBadge (a
// single-letter shorthand), this is for surfaces that print the full
// category name and just want it colored to match.
func StyledCategoryLabel(category EvidenceCategory, text string, colored bool) string {
	if !colored {
		return text
	}
	style, ok := categoryStyles[category]
	if !ok {
		style = categoryStyles[CategoryRawEvidence]
	}
	return style.Render(text)
}

// StyledBold renders text bold when colored is true, unchanged otherwise.
func StyledBold(text string, colored bool) string {
	if !colored {
		return text
	}
	return styleBold.Render(text)
}

// StyledDim renders text faint when colored is true, unchanged otherwise.
func StyledDim(text string, colored bool) string {
	if !colored {
		return text
	}
	return styleDim.Render(text)
}

// StyledReverse renders text in reverse video when colored is true,
// unchanged otherwise. Reverse video is the canonical, universally
// supported "current selection" signal.
//
// Do not wrap text that already contains another styled fragment (e.g. a
// CategoryBadge) in StyledReverse: each Style.Render call emits its own
// trailing reset, which would prematurely cancel the outer reverse-video
// attribute for everything after the embedded fragment. Build the line from
// plain (uncolored) fragments first when it will be selected, then apply
// StyledReverse to the whole line — reverse video alone is already a
// sufficient, stronger selection signal than the fragment-level color.
func StyledReverse(text string, colored bool) string {
	if !colored {
		return text
	}
	return styleReverse.Render(text)
}

// TruncateVisible truncates s to fit within maxCols display columns,
// appending ellipsis if truncated. It is ANSI-escape-aware (never splits a
// color code) and grapheme-width-aware (never splits a multi-byte rune or
// misjudges the width of a wide character), backed by Lip Gloss's own
// truncation primitive (github.com/charmbracelet/x/ansi.Truncate).
func TruncateVisible(s string, maxCols int, ellipsis string) string {
	if maxCols < 0 {
		maxCols = 0
	}
	return ansi.Truncate(s, maxCols, ellipsis)
}
