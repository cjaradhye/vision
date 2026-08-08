package render

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
)

// TestTruncateVisible_NeverSplitsAMultiByteRune proves that truncating a
// string containing a multi-byte UTF-8 character (the "→" arrow used in tool
// summaries, e.g. "Edit → path/to/file.go") at any width produces valid
// UTF-8 with the arrow either fully present or fully replaced by the
// ellipsis — never mangled into stray bytes (a bug observed in the wild, in
// an earlier hand-rolled truncation implementation, as "Read â
// /path/to/README.md" instead of "Read → /path/to/README.md"). Backed by
// Lip Gloss's own ANSI/grapheme-aware truncation primitive.
func TestTruncateVisible_NeverSplitsAMultiByteRune(t *testing.T) {
	s := "Edit → path/to/some/very/long/file/name.go"

	for width := 0; width <= len(s); width++ {
		got := TruncateVisible(s, width, "…")
		if !utf8.ValidString(got) {
			t.Fatalf("TruncateVisible(%q, %d, ...) produced invalid UTF-8: %q", s, width, got)
		}
		if strings.ContainsRune(got, utf8.RuneError) {
			t.Fatalf("TruncateVisible(%q, %d, ...) produced a replacement character: %q", s, width, got)
		}
	}
}

// TestTruncateVisible_PreservesFullStringWhenItFits proves short strings
// pass through unchanged.
func TestTruncateVisible_PreservesFullStringWhenItFits(t *testing.T) {
	s := "short"
	got := TruncateVisible(s, 80, "…")
	if got != s {
		t.Errorf("expected %q to be preserved, got %q", s, got)
	}
}

// TestTruncateVisible_SkipsANSIEscapesWhenCountingWidth proves that ANSI
// color codes don't count toward the visible column budget, so a colored
// line isn't truncated earlier than an equivalent plain line.
func TestTruncateVisible_SkipsANSIEscapesWhenCountingWidth(t *testing.T) {
	plain := "hello world"
	colored := StyledBold("hello world", true)

	// Width 5 reserves 1 cell for the ellipsis, so 4 visible chars survive.
	gotPlain := TruncateVisible(plain, 5, "…")
	gotColored := TruncateVisible(colored, 5, "…")

	if !strings.Contains(gotColored, "hell") {
		t.Errorf("expected colored truncation to preserve 4 visible chars before the ellipsis, got %q", gotColored)
	}
	if !strings.Contains(gotPlain, "hell") {
		t.Errorf("expected plain truncation to preserve 4 visible chars before the ellipsis, got %q", gotPlain)
	}
	if got := lipgloss.Width(gotColored); got > 5 {
		t.Errorf("colored truncation visible width = %d, want <= 5", got)
	}
}

// TestCategoryBadge_LetterIsPrimarySignal proves every evidence category has
// a distinct single-letter badge in both colored and monochrome modes, and
// that color is additive (only present when colored=true).
func TestCategoryBadge_LetterIsPrimarySignal(t *testing.T) {
	categories := []EvidenceCategory{
		CategoryVisionObservation,
		CategoryDerivedObservation,
		CategoryStructuredEnrich,
		CategoryRawEvidence,
	}
	seen := map[string]bool{}
	for _, c := range categories {
		plain := CategoryBadge(c, false)
		if strings.ContainsRune(plain, '\x1b') {
			t.Errorf("CategoryBadge(%s, false) contains an ANSI escape: %q", c, plain)
		}
		if seen[plain] {
			t.Errorf("CategoryBadge(%s, false) badge %q collides with another category", c, plain)
		}
		seen[plain] = true

		colored := CategoryBadge(c, true)
		if !strings.Contains(colored, plain) {
			t.Errorf("CategoryBadge(%s, true) = %q, want it to still contain the plain letter %q", c, colored, plain)
		}
		if !strings.ContainsRune(colored, '\x1b') {
			t.Errorf("CategoryBadge(%s, true) = %q, want an ANSI escape sequence", c, colored)
		}
	}
}

// TestStyledHelpers_OnlyEmitANSIWhenColored proves StyledBold/StyledDim/
// StyledReverse are no-ops when colored=false, and do emit ANSI when true.
func TestStyledHelpers_OnlyEmitANSIWhenColored(t *testing.T) {
	for name, fn := range map[string]func(string, bool) string{
		"Bold":    StyledBold,
		"Dim":     StyledDim,
		"Reverse": StyledReverse,
	} {
		if got := fn("text", false); got != "text" {
			t.Errorf("%s(text, false) = %q, want unchanged %q", name, got, "text")
		}
		if got := fn("text", true); !strings.Contains(got, "\x1b") {
			t.Errorf("%s(text, true) = %q, want an ANSI escape sequence", name, got)
		}
	}
}
