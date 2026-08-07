# Vision v1 Features

Vision v1 is a local debugging flight recorder for AI-assisted development. Features should help a developer answer: **what happened before this code existed?**

## Core workflow

### 1. `vision init`

Initializes Vision in a Git repository and creates a local `.vision/` directory containing the database and configuration.

### 2. `vision start "<task>"`

Starts a task associated with the current repository and branch.

### 3. `vision stop`

Ends the active task and records its final status.

### 4. `vision status`

Shows the active task, current branch, and running sessions.

## Command and AI session capture

### 5. Generic wrapper

```text
vision run -- <command> [args...]
```

Records the command lifecycle, arguments, duration, exit status, output according to the capture policy, and related file changes.

### 6. Convenience AI wrappers

Provide thin aliases where useful:

```text
vision codex
vision claude
vision aider
```

The generic wrapper remains the primary integration surface. Vision can reliably capture CLI tools launched through it; independently launched GUI sessions are outside v1 guarantees.

### 7. Structured session evidence

For wrapped AI sessions, capture where available:

- Prompt or input
- Tool calls and tool arguments
- Commands executed by the tool
- Errors and relevant output
- Session start, end, duration, and exit status
- Model/tool metadata exposed by the integration

## Local capture and privacy

### 8. Structured-first storage

Always retain high-value debugging events:

- Task and session lifecycle
- Commands and exit codes
- Files created, modified, or deleted
- Diffs
- Test, build, and lint results
- Failures, retries, and commits

Full model prose is captured only when explicitly enabled or when a session fails, unless the user chooses full transcript capture.

### 9. Redaction and exclusions

Support configurable secret redaction and excluded paths for files such as `.env`, credentials, private keys, and other user-defined sensitive locations.

### 10. Retention and deletion

Allow users to delete a session or task and configure retention for large transcript/output payloads. Export must use the same redaction policy as local inspection.

## Timeline and provenance

### 11. Task timeline

```text
Task started
  ↓
AI prompt and session
  ↓
Files changed
  ↓
Tests failed
  ↓
Human edit
  ↓
Tests passed
  ↓
Commit created
```

### 12. `vision timeline`

Shows the chronological events for the active or selected task.

### 13. `vision inspect <commit-or-task>`

Shows the evidence associated with a commit or task:

- AI and human sessions
- Prompts and tool calls captured under policy
- Commands and outputs
- Files and diffs
- Tests, builds, and linters
- Failures and retries
- Duration and commit metadata

### 14. File timeline

Shows the recorded sequence of AI sessions, human edits, tests, and commits affecting a file.

### 15. Task history

```text
vision history
```

Lists previous tasks with status, branch, duration, and associated commits.

### 16. Search

```text
vision search "cache"
```

Searches task names, commits, branches, files, commands, and retained captured content.

## Git integration

### 17. Commit linking

Associate commits with the active task through Git hooks and local task state.

### 18. Branch tracking

Record the branch associated with each task and commit.

### 19. Commit inspection

Make commit-to-task inspection available without changing commit contents. Git Notes may be considered later for optional portable metadata.

## Validation evidence

### 20. Test, build, and lint runs

Record commands and outcomes for validation tools such as pytest, npm test, ESLint, or project-specific commands.

### 21. Test evolution

Show the progression of recorded outcomes:

```text
4 failures
  ↓
1 failure
  ↓
passing
```

Vision reports command outcomes; it does not need framework-specific parsers for v1.

### 22. Untested-change warnings

Flag a task or commit when no recorded validation command ran after its latest changes.

## Terminal evidence

### 23. Command history

Show commands executed through Vision, their durations, exit codes, and relevant output.

### 24. Environment snapshot

Optionally record sanitized context such as operating system, branch, runtime versions, and dependency lockfile changes. Secrets and unrestricted environment dumps are excluded by default.

## Export

### 25. Timeline export

```text
vision export --format json
vision export --format markdown
```

Exports a task timeline while respecting redaction and retention settings.

## Explicitly deferred

The following are not v1 requirements:

- Deterministic replay of arbitrary AI sessions or shell commands
- Guaranteed capture from GUI tools not launched through Vision
- Precise AI-versus-human contribution percentages
- Time-saved estimates or productivity scoring
- Model comparison dashboards
- Team dashboards and hosted storage
- Compliance reports
- IDE plugins
- Distributed multi-agent traces
- Slack, Jira, or pull-request integrations
- OpenTelemetry export

These can be evaluated after the local event model proves reliable.

## Demo target

The complete v1 demo should show:

```text
vision start "Fix authentication timeout"
vision run -- codex
vision run -- pytest
vision timeline
vision inspect HEAD
```

The inspection view should make the following visible: the prompt, changed files, failed attempt, human correction, passing test, and final commit.
