package tui

import (
	"bufio"
	"bytes"
	"io"
	"testing"
)

func TestReadAction_LetterAndControlBindings(t *testing.T) {
	cases := []struct {
		input []byte
		want  Action
	}{
		{[]byte("k"), ActionUp},
		{[]byte("j"), ActionDown},
		{[]byte("\r"), ActionEnter},
		{[]byte("\n"), ActionEnter},
		{[]byte("q"), ActionQuit},
		{[]byte{0x03}, ActionQuit},
		{[]byte("x"), ActionNone},
	}
	for _, c := range cases {
		r := bufio.NewReader(bytes.NewReader(c.input))
		got, err := ReadAction(r)
		if err != nil {
			t.Fatalf("input %q: unexpected error: %v", c.input, err)
		}
		if got != c.want {
			t.Errorf("input %q: got %v, want %v", c.input, got, c.want)
		}
	}
}

func TestReadAction_ArrowEscapeSequences(t *testing.T) {
	cases := []struct {
		input []byte
		want  Action
	}{
		{[]byte{0x1b, '[', 'A'}, ActionUp},
		{[]byte{0x1b, '[', 'B'}, ActionDown},
		{[]byte{0x1b, '[', 'C'}, ActionNone}, // right arrow: unbound
		{[]byte{0x1b}, ActionBack},           // lone Esc, immediate EOF
		{[]byte{0x1b, 'x'}, ActionBack},      // Esc not followed by '['
	}
	for _, c := range cases {
		r := bufio.NewReader(bytes.NewReader(c.input))
		got, err := ReadAction(r)
		if err != nil {
			t.Fatalf("input %v: unexpected error: %v", c.input, err)
		}
		if got != c.want {
			t.Errorf("input %v: got %v, want %v", c.input, got, c.want)
		}
	}
}

func TestReadAction_SequentialCallsConsumeInOrder(t *testing.T) {
	// A single shared *bufio.Reader across calls must not drop or
	// re-deliver bytes between key presses (down, down, enter, q).
	r := bufio.NewReader(bytes.NewReader([]byte("jj\rq")))
	want := []Action{ActionDown, ActionDown, ActionEnter, ActionQuit}
	for i, w := range want {
		got, err := ReadAction(r)
		if err != nil {
			t.Fatalf("call %d: unexpected error: %v", i, err)
		}
		if got != w {
			t.Fatalf("call %d: got %v, want %v", i, got, w)
		}
	}
	if _, err := ReadAction(r); err != io.EOF {
		t.Fatalf("expected io.EOF after exhausting input, got %v", err)
	}
}

func TestReadAction_EOFOnEmptyInput(t *testing.T) {
	r := bufio.NewReader(bytes.NewReader(nil))
	if _, err := ReadAction(r); err != io.EOF {
		t.Fatalf("expected io.EOF, got %v", err)
	}
}
