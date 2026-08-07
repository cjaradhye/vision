# Vision Product Requirements Document

## Vision

**Tagline:** A local flight recorder for AI-assisted development.

Git tells us what changed. Vision records the evidence behind how it came to exist.

AI coding tools read files, propose edits, run commands, fail, retry, and eventually produce a commit. Git preserves the final snapshot, but not the debugging context that explains the path to it.

Vision captures that path locally so a developer can reconstruct, inspect, and understand an AI-assisted code change.

## Problem

When an AI-assisted change breaks, developers often cannot answer:

- Which task and session produced the change?
- What prompt or instruction led to it?
- Which commands and tool calls ran?
- Which files changed, and when?
- What failed before the final version worked?
- Did a human edit the AI-produced change afterward?
- Was the final commit actually tested?

Git stores snapshots. Vision stores local debugging evidence.

## Product Promise

Vision reconstructs the evidence behind an AI-assisted code change.

It does not claim to perfectly infer intent, contribution percentages, or causality. It shows what was recorded, labels uncertainty, and keeps the developer in control of captured data.

## Goals

### Primary goal

Capture enough local execution evidence to debug and explain a software change after the fact.

### Secondary goals

- Connect AI sessions, human edits, tests, commands, and commits.
- Make failed attempts and retries visible.
- Provide a fast CLI workflow with no hosted service or account.
- Export a task timeline for sharing or further analysis.

## Non-goals for v1

Vision is not:

- A Git hosting platform or Git replacement.
- A coding assistant, IDE, or language model.
- A cloud observability service.
- A team dashboard or productivity surveillance system.
- A guaranteed recorder of every GUI-based AI interaction.
- A deterministic replay engine for arbitrary commands.
- A precise AI-versus-human contribution calculator.

## Target user

The primary user is a software developer debugging work performed with a CLI-based AI tool such as Claude Code, Codex CLI, or Aider.

The initial workflow is deliberately local and single-developer. Team sharing, hosted storage, and compliance reporting may be considered later, but are not required for the core product.

## Core workflow

```text
vision init
vision start "Fix authentication timeout"
vision run -- codex
vision run -- pytest
vision timeline
vision inspect HEAD
vision stop
```

The task is the top-level container:

```text
Task
├── AI and human sessions
├── Prompts and tool events
├── Commands and test results
├── File changes and diffs
└── Commits
```

## Core entities

### Task

An engineering objective being investigated or implemented.

Fields include ID, name, repository, branch, start time, end time, and status.

### Session

A bounded period of activity from an AI tool or the human developer.

Fields include actor, tool, start time, end time, exit status, and optional captured transcript content.

### Event

A timestamped piece of recorded evidence.

Examples include task started, prompt sent, tool call made, command executed, file changed, test completed, session ended, and commit created.

Each event should identify its task and session where applicable, along with event type, actor, timestamp, affected files, status, and optional content.

### Commit

A Git commit associated with the active task.

Stores the SHA, branch, timestamp, task ID, and the recorded evidence leading up to it.

## Capture policy

Vision is local-first, but local does not mean risk-free. Prompts and command output can contain secrets or sensitive source code.

The default policy is structured-first:

- Always record task/session lifecycle, commands, exit codes, file changes, diffs, test results, and commit links.
- Capture prompts, tool calls, errors, and relevant tool output for wrapped sessions.
- Store full model prose only when explicitly enabled or when a session fails, subject to retention settings.
- Allow excluded paths, secret redaction, session deletion, and retention limits.
- Never require a network connection or hosted account for the v1 workflow.

Capture coverage is explicit: Vision can reliably record commands and CLI sessions launched through its wrapper, but cannot promise complete visibility into independently launched GUI tools or processes it does not control.

## MVP requirements

### Repository initialization

`vision init` creates `.vision/` with a local database and configuration, validates that the current directory is a Git repository, and installs the required Git integration.

### Task tracking

`vision start "<name>"` creates an active task associated with the current repository and branch. `vision stop` closes it. `vision status` shows the active task and running sessions.

### Generic command wrapper

`vision run -- <command> [args...]` runs an arbitrary CLI command while recording its lifecycle, arguments, input where available, output according to capture policy, exit status, duration, and related file changes.

Named integrations such as `vision codex`, `vision claude`, and `vision aider` may be convenience aliases, but the generic wrapper is the primary interface.

### Filesystem and Git tracking

Vision records files created, modified, deleted, and the relevant diffs during an active task. Git hooks associate commits with the active task when possible.

### Timeline and inspection

`vision timeline` presents a chronological task view. `vision inspect HEAD` presents the sessions, prompts, commands, file changes, tests, failures, and commits associated with the selected commit.

### Test and build evidence

Commands run through Vision expose test, build, and lint outcomes as ordinary command events. Vision should show pass/fail status and progression without pretending to understand every project’s test framework.

### Export

Export a task timeline as JSON or Markdown. Export must respect redaction and retention settings.

## Future work

Potential later capabilities include:

- Richer integrations for IDEs and GUI tools.
- Prompt and transcript search with stronger privacy controls.
- Sandboxed, opt-in command replay.
- GitHub pull-request links.
- OpenTelemetry export.
- Team or hosted workflows.
- Cost and model metadata where reliably available.
- Heuristic change churn and human-edit analysis.

These should build on trustworthy recorded events rather than being assumed by the initial product.

## Hackathon demo

Demo a single broken change:

```text
Task: Fix authentication timeout

Codex session
  prompt captured
  auth/token.ts and auth/client.ts changed

pytest
  4 failures

Human edit
  auth/token.ts changed again

pytest
  passing

Commit
  abc123
```

The value is immediate: when the final code is confusing or broken, the developer can see the attempts, failures, prompts, edits, and validation that led to it.
