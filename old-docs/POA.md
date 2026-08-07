# Vision Hackathon Plan of Action

## Summary

Build Vision as a macOS-first, hackathon-only local flight recorder for Claude Code sessions.

Vision will use a generic command-wrapper architecture, but Claude Code is the only polished integration. The end-to-end demo must capture a real Claude session, filesystem changes, failed and passing tests, a human edit, a Git commit, and then expose the resulting timeline through both CLI inspection and a read-only TUI.

Development will follow GitHub Spec Kit’s `Specify → Plan → Tasks → Implement` workflow. Claude Code will be the implementation harness and the first-class dogfooding target.

## Architecture

- Implement in Go as a pure-Go single binary.
- Store structured metadata in SQLite.
- Store large raw PTY transcripts and other payloads as local blobs under `.vision/`.
- Use an append-only event model with stable event types and JSON payloads.
- Launch Claude Code through a pseudo-terminal:
  - `vision run -- claude`
  - Preserve interactive behavior.
  - Capture raw bidirectional PTY bytes as the authoritative session record.
  - Record process lifecycle, exit code, duration, and command arguments.
- Install Claude Code hooks for structured lifecycle events where available:
  - Prompt submission
  - Tool pre-use and post-use
  - Tool failures
  - File changes
  - Session start and end
  - Permission decisions
- Correlate hook events with the PTY session, while keeping PTY capture as the raw observable fallback.
- Use hybrid workspace tracking:
  - Filesystem notifications trigger debounced rescans.
  - Snapshots calculate created, modified, deleted, and changed files.
  - Record meaningful snapshots at task, session, and command boundaries.
- Install a local `post-commit` hook:
  - Associate commit SHA, branch, timestamp, and active task.
  - Leave commits unchanged.
  - Leave commits unassociated when no task is active.

## CLI and TUI

Required commands:

```text
vision init
vision start "<task>"
vision stop
vision status
vision run -- <command> [args...]
vision timeline
vision inspect <commit-or-task>
vision history
vision export --format json
vision export --format markdown
```

Task boundaries are explicit. A task may contain multiple Claude sessions, test runs, human edits, and commits.

The read-only TUI will provide:

- Task list
- Chronological event timeline
- Session and raw transcript view
- File-change summary
- Test and command results
- Commit details
- Keyboard navigation and quit

The TUI will not execute commands, edit files, or stream live activity.

## Event model

Use append-only events with:

- Event ID
- Task ID
- Session ID where applicable
- Timestamp
- Actor
- Event type
- Status
- Optional blob reference
- Typed JSON payload

Initial event types:

- `task_started`
- `task_stopped`
- `session_started`
- `session_ended`
- `pty_input`
- `pty_output`
- `prompt_submitted`
- `tool_pre_use`
- `tool_post_use`
- `tool_failure`
- `hook_file_changed`
- `permission_decision`
- `command_started`
- `command_finished`
- `workspace_snapshot`
- `file_change`
- `test_result`
- `commit_created`

File changes use evidence-based labels:

- `session-associated`
- `unattributed`

Vision must not claim definitive AI-versus-human authorship.

## Capture policy

Because this is a hackathon-only prototype:

- Full raw PTY input/output capture is enabled by default.
- No automatic secret redaction is required.
- Display a prominent startup warning that terminal input/output is stored locally without redaction.
- Do not claim production safety or privacy guarantees.
- Do not depend on Claude Code’s undocumented internals or local logs. Use documented hooks only.
- Do not claim semantic prompt parsing; the raw PTY transcript is the source of truth.
- Treat hook payloads as structured enrichments, not a replacement for the raw PTY record.

## Implementation sequence

1. Initialize the repository with GitHub Spec Kit and create the first feature specifications from `PRD.md` and `POA.md`.
2. Scaffold the Go CLI and `.vision/` initialization.
3. Add SQLite connection, schema creation, migrations, and append-only event insertion.
4. Implement task lifecycle commands and active-task state.
5. Implement PTY process execution and raw transcript blob storage.
6. Implement Claude Code hook installation, payload ingestion, and PTY/hook correlation.
7. Add filesystem notification, debounced snapshots, and diff generation.
8. Add command lifecycle and exit-status events.
9. Add the post-commit hook and commit association.
10. Implement timeline, inspect, history, and export queries.
11. Build the read-only TUI over the same query layer.
12. Run the full Claude/test/edit/commit demo and fix capture or timeline gaps.

## Testing and acceptance

### Unit tests

- Task creation, stop, and status behavior.
- Event append ordering and task/session relationships.
- SQLite schema initialization and repeat initialization.
- Blob creation and retrieval.
- Workspace snapshot diffing for created, modified, deleted, and unchanged files.
- Debounced filesystem event handling.
- Command exit-code and duration recording.
- Claude hook payload parsing and event normalization.
- Correlation of hook events with the correct PTY session.
- Commit association with and without an active task.
- JSON and Markdown export.

### Integration tests

- Launch a fake interactive CLI through the PTY wrapper.
- Verify bidirectional bytes are persisted.
- Replay fake Claude hook payloads without Claude Code installed.
- Verify hook events and PTY events are correlated into one session.
- Verify child-process exit status is preserved.
- Modify files during a wrapped session and verify associated events.
- Run failing and passing test fixtures and verify timeline ordering.
- Create a commit and verify the post-commit hook links it to the active task.
- Confirm the TUI can open a recorded fixture without mutating the repository.

### Definition of done

1. `vision init` works in a Git repository.
2. `vision start` creates an active task.
3. `vision run -- claude` launches Claude interactively and captures the raw PTY transcript.
4. Claude Code hooks produce structured events during a real session.
5. Hook events and PTY events correlate to one Vision session.
6. Claude-created file changes appear in the task timeline.
7. A failing test and later passing test appear in chronological order.
8. A subsequent unattributed human edit is visible.
9. A Git commit is linked automatically.
10. `vision inspect HEAD` shows the complete forensic record.
11. The same record is navigable in the read-only TUI.
12. The full workflow works on macOS from a clean build.

## Assumptions

- The repository starts with documentation only; implementation begins from a new Go module.
- macOS is the only required platform for the hackathon.
- Claude Code is installed and available on the demo machine.
- Generic wrapping is the architectural foundation, but Claude Code is the only supported AI workflow.
- GitHub Spec Kit is the specification workflow for the project.
- Claude Code is the implementation harness and first-class integration.
- OpenCode is deferred as a future compatibility target.
- Raw capture, no redaction, and no privacy controls are intentional prototype-only decisions.
- Deterministic replay, GUI capture, semantic prompt parsing, AI/human percentages, hosted storage, and team features are out of scope.
