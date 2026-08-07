# Capability 3: Generic PTY Command Runner

## Behavior

`vision run -- <command> [args...]` runs an arbitrary command interactively, preserves terminal
behavior and child exit status, and records command lifecycle plus raw terminal input/output.

## Technical Design

The Go runner launches the child in a macOS pseudo-terminal, forwards bidirectional bytes,
signals, and terminal size, records arguments/times/duration/status, and stores raw PTY bytes
in a content-addressed blob. Recorder persistence is isolated from the child process. The
prototype displays a prominent warning that raw terminal input/output is stored locally
without automatic secret redaction.

## Acceptance Scenarios

- **Given** an active task, **when** a fixture interactive command runs through Vision, **then**
  input, output, terminal controls, and signals behave as in a direct run.
- **Given** a wrapped command with any exit status, **when** it finishes, **then** Vision
  returns that exact status and records it.
- **Given** persistence failure during execution, **when** the child continues, **then** the
  command's input, output, signals, and result are not materially changed.
- **Given** binary, long-line, or no-newline output, **when** capture completes, **then** raw
  bytes remain available without line rewriting.
