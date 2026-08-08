package tui

import (
	"bufio"
	"io"
)

// Action is one navigation input recognized by the TUI. There is
// deliberately no action that executes a command, writes a file, changes
// Git state, or mutates evidence: input handling is limited to navigation,
// selection, scrolling, and quitting (query-export-contract.md's TUI
// section).
type Action int

const (
	// ActionNone is returned for a keypress the TUI does not bind to
	// anything (it is simply ignored by the caller).
	ActionNone Action = iota
	ActionUp
	ActionDown
	ActionEnter
	// ActionBack goes up one screen (timeline -> task list, detail ->
	// timeline). On the task list it has no effect (Model.Handle is a
	// no-op there); only ActionQuit exits the app from the top level.
	ActionBack
	ActionQuit
)

// ReadAction reads exactly one key press from r (a stateful byte source,
// typically a *bufio.Reader wrapping raw-mode stdin, reused across calls so
// bytes are never dropped between key presses) and maps it to an Action.
//
// Recognized bindings: arrow keys or j/k for up/down, Enter for select,
// q/Esc/Ctrl-C to go back or quit (handled by Model.Handle: Esc means back,
// q and Ctrl-C mean quit outright). An arrow key arrives as a 3-byte ANSI
// escape sequence (ESC '[' 'A'|'B'); a lone Esc (not followed by '[') is
// reported as ActionBack. Any other byte maps to ActionNone rather than
// erroring, since an unrecognized keypress must never abort the TUI.
func ReadAction(r *bufio.Reader) (Action, error) {
	b, err := r.ReadByte()
	if err != nil {
		return ActionNone, err
	}

	switch b {
	case 'k', 'K':
		return ActionUp, nil
	case 'j', 'J':
		return ActionDown, nil
	case '\r', '\n':
		return ActionEnter, nil
	case 'q', 'Q', 0x03: // 0x03 = Ctrl-C
		return ActionQuit, nil
	case 0x1b: // Esc, possibly the start of an ANSI arrow-key sequence
		return readEscapeSequence(r)
	default:
		return ActionNone, nil
	}
}

// readEscapeSequence resolves what follows a lone 0x1b byte. A terminal
// sends ESC '[' 'A' for Up and ESC '[' 'B' for Down; anything else
// (including EOF immediately after the Esc, which happens when a test feeds
// a bare Esc byte, or when the user actually presses the Escape key) is
// treated as ActionBack.
func readEscapeSequence(r *bufio.Reader) (Action, error) {
	b2, err := r.ReadByte()
	if err != nil {
		if err == io.EOF {
			return ActionBack, nil
		}
		return ActionNone, err
	}
	if b2 != '[' {
		return ActionBack, nil
	}

	b3, err := r.ReadByte()
	if err != nil {
		if err == io.EOF {
			return ActionBack, nil
		}
		return ActionNone, err
	}
	switch b3 {
	case 'A':
		return ActionUp, nil
	case 'B':
		return ActionDown, nil
	default:
		return ActionNone, nil
	}
}
