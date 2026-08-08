# Vision: Local Flight Recorder for Claude Code

Vision records the observable evidence behind code changes made with Claude Code. It captures the **what changed** (Git), **how it changed** (Claude sessions, tests, edits), and **why** (via a searchable timeline).

## What It Does

```bash
# In a Git repository:
vision init                              # One-time setup
vision start "Fix authentication bug"    # Start recording
vision run -- claude                    # Use Claude Code normally
# ... make changes, run tests, commit ...
vision stop                             # Stop recording
vision inspect HEAD                     # See full evidence chain
```

Vision automatically records:
- ✅ Raw terminal I/O from Claude Code sessions
- ✅ Structured Claude Code hook events (prompts, tool use, decisions)
- ✅ File changes (created, modified, deleted) with attribution
- ✅ Test and command results (exit codes, timing)
- ✅ Git commits (linked automatically, never rewritten)
- ✅ Timeline queryable by command, timestamp, or text search

All data stays local—no accounts, hosted services, or network required.

## Quick Start (5 minutes)

### Prerequisites

- macOS with Go (for building from source)
- A Git repository to record in
- Claude Code installed (optional—works with any CLI command)

### 1. Build and Initialize

```bash
# Clone and build Vision
git clone <vision-repo>
cd vision
go build -o ./bin/vision ./cmd/vision

# In your project repo:
cd ~/my-project
/path/to/bin/vision init
```

Output:
```
Initialized Vision storage for /Users/you/my-project (repository repo_01...).
```

### 2. Start a Task

```bash
/path/to/bin/vision start "Implement user authentication"
```

Output:
```
Started task "Implement user authentication" (task_01...).
```

### 3. Record a Session

```bash
/path/to/bin/vision run -- claude
```

This launches Claude Code through Vision's recorder. When you're done (exit Claude):

```bash
/path/to/bin/vision stop
```

Output:
```
Stopped task "Implement user authentication" (task_01...).
```

### 4. View the Evidence

```bash
# See the timeline of events
/path/to/bin/vision timeline
```

Output:
```
2026-08-08T10:15:30Z [vision observation] task_started "Implement user authentication"
2026-08-08T10:15:45Z [vision observation] session_started via claude
2026-08-08T10:16:12Z [structured enrichment] prompt_submitted "Build login form"
2026-08-08T10:17:05Z [derived observation] file_change auth.ts session-associated
2026-08-08T10:18:22Z [structured enrichment] tool_post_use code_execution exit_code=0
2026-08-08T10:22:10Z [vision observation] session_ended
2026-08-08T10:23:00Z [vision observation] task_stopped
```

Inspect a specific commit:

```bash
/path/to/bin/vision inspect HEAD
```

Output shows the full evidence chain: task metadata, session timeline, linked commit, file changes with attribution, and raw transcript reference.

---

## Common Workflows

### Debug a Failed Test

```bash
vision start "Debug authentication test"
vision run -- go test ./auth -v
# Test fails. Review the failure.
# Make a fix manually.
vision run -- go test ./auth -v
# Test passes now.
git add -A && git commit -m "Fix authentication test"
vision stop

# Review the evidence:
vision inspect HEAD
```

### Review a Claude Session

```bash
vision timeline --task <task-id>
# Shows all events in chronological order

vision inspect <task-id>
# Shows full timeline + file changes + linked commits
```

### Export for Review

```bash
# JSON export (machine-readable)
vision export --format json --output evidence.json

# Markdown export (human-readable)
vision export --format markdown --output evidence.md

# Search for specific events
vision search "authentication"
```

### Browse Interactively

```bash
vision tui
```

Opens a read-only terminal UI. Navigate with arrow keys, enter to drill down, `q` to quit.

---

## Commands Reference

| Command | Purpose |
|---------|---------|
| `vision init` | Initialize Vision in a Git repository (safe to repeat) |
| `vision start "<title>"` | Begin recording a new task |
| `vision stop` | Stop recording the active task |
| `vision status` | Show the active task (if any) |
| `vision run -- <cmd> [args...]` | Execute a command with full recording (PTY capture + hooks) |
| `vision timeline` | List all events in chronistic order |
| `vision inspect <task-id\|HEAD\|sha>` | View full evidence for a task or commit |
| `vision history` | List all tasks with metadata |
| `vision search <query>` | Search events by text or ID |
| `vision export --format json\|markdown` | Export evidence as JSON or Markdown |
| `vision tui` | Browse evidence interactively (read-only) |
| `vision help` | Show CLI usage |

---

## Evidence Types

Vision records multiple classes of observable evidence. All are queryable and exportable:

| Evidence | Source | Details |
|----------|--------|---------|
| **Task boundary** | `vision start`/`vision stop` | Explicit task lifecycle |
| **Session** | `vision run` or Claude Code | PTY session with full transcript (authoritative record) |
| **Claude hook** | Claude Code hooks | Structured events: prompts, tool use, decisions |
| **File change** | Workspace snapshots | Created/modified/deleted files with attribution (`session-associated` or `unattributed`) |
| **Command result** | `vision run` exit status | Success/failure, timing, arguments |
| **Git commit** | Post-commit hook | SHA, message, tree (unchanged by Vision) |

---

## FAQ

**Q: Does Vision require network or accounts?**  
A: No. Everything is local. No hosted service, authentication, or internet required.

**Q: Will Vision interfere with my Git workflow?**  
A: No. Commits are never rewritten or modified. The post-commit hook is non-destructive and can be safely uninstalled.

**Q: Can I use Vision with other CLI tools (not just Claude Code)?**  
A: Yes. `vision run -- <any-command>` records any command with full PTY capture. Claude Code hooks are optional enrichment.

**Q: What if recording fails?**  
A: Vision failures never block your command or Git operations. Recorder errors are logged locally to `.vision/diagnostics.log` and reported in `vision inspect`.

**Q: Can I export and share evidence?**  
A: Yes. `vision export --format json` or `--format markdown` creates portable files. All raw data (transcripts, hook payloads) is included.

---

## Architecture & Design

For technical details on how Vision works internally, see:

- [Specification](specs/001-local-flight-recorder/spec.md) — Feature definition, scope, design decisions
- [Data Model](specs/001-local-flight-recorder/data-model.md) — Event schema, storage layout, relationships
- [Contracts](specs/001-local-flight-recorder/contracts/) — CLI, event, hook, and export contracts
- [Capabilities](specs/001-local-flight-recorder/capabilities/) — Eight capability specs (one per major feature area)

## Testing

Run the full test suite:

```bash
go test ./... -count=1
```

This includes:
- ✅ Storage contract tests (SQLite, blobs, event ordering)
- ✅ PTY capture tests (byte fidelity, signals, exit codes)
- ✅ Hook ingestion tests (all documented event types, failure isolation)
- ✅ Workspace tracking tests (snapshots, diffs, attribution)
- ✅ Git linking tests (commit association, non-destructive)
- ✅ Query and export tests (deterministic ordering, parity)
- ✅ End-to-end tests (full workflows, CLI/TUI/export agreement)

## Principles

Vision is built on five core principles:

1. **Local-First Evidence**: All data stays in `.vision/` under your project. No cloud, no accounts.
2. **Evidence Over Inference**: Vision records only observable facts. It never claims AI vs. human authorship, intent, or causality.
3. **Capture Fidelity**: Raw PTY bytes and original hook JSON are preserved byte-exact. Structured events are enrichments, not replacements.
4. **Safe Failure**: Recording failures never block your command, Git operation, or file system change. Observability is secondary to your work.
5. **Minimal Design**: One binary, one database, one blob store. No framework dependencies beyond Go's standard library, sqlite, and Lip Gloss (terminal styling only — no UI framework).

---

## Limitations & Known Gaps

- **macOS only** (MVP): No Windows/Linux support yet.
- **Single-developer only**: Not multi-user or team-aware.
- **No test-output parsing**: Test pass/fail is observed via exit codes, not parsed from test output.
- **No automatic redaction**: Raw transcripts can contain sensitive data (keys, passwords). Redaction is a future feature.
- **No deterministic replay**: Sessions cannot be replayed or resumed.
- **No semantic search**: Search is text-based, not semantic.

---

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for development setup and guidelines.

---

## License

[License details here]
