package tui

import (
	"fmt"
	"io"
	"strings"

	"vision/internal/render"
)

// Frame computes the exact lines to display for the model's current
// screen, deliberately separated from any real terminal I/O
// (WriteFrame/Run) so it can be tested by rendering into a plain []string
// and comparing, with no real terminal or fd involved (T073's design note).
// The color parameter controls whether ANSI styling is emitted; all frames
// are readable without it.
func Frame(m *Model, color bool) []string {
	switch m.Screen {
	case ScreenTaskList:
		return RenderTaskList(m.Tasks, m.TaskIndex, color)
	case ScreenTimeline:
		return RenderTimelineScreen(m.Set, m.Rows, m.RowIndex, color)
	case ScreenDetail:
		row, ok := m.SelectedRow()
		if !ok {
			return []string{"Nothing selected."}
		}
		return RenderDetail(m.Set, row, color)
	case ScreenQuit:
		return []string{"Goodbye."}
	default:
		return nil
	}
}

// WriteFrame draws lines to w as one full-screen redraw: clear screen, move
// the cursor home, then write each line (truncated to cols accounting for ANSI
// codes, and capped to rows-1 lines so the terminal's last row never forces an
// extra scroll). rows/cols of 0 or less fall back to a conservative 24x80
// default so a non-terminal or not-yet-known size still renders something usable.
func WriteFrame(w io.Writer, lines []string, rows, cols int) {
	if rows <= 0 {
		rows = 24
	}
	if cols <= 0 {
		cols = 80
	}

	maxLines := rows - 1
	if maxLines < 1 {
		maxLines = 1
	}

	var b strings.Builder
	b.WriteString("\x1b[2J\x1b[H") // clear screen, cursor to (1,1)
	for i, line := range lines {
		if i >= maxLines {
			break
		}
		line = render.TruncateVisible(line, cols, "…")
		b.WriteString(line)
		b.WriteString("\r\n")
	}
	fmt.Fprint(w, b.String())
}
