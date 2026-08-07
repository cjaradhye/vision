# Query, Export, and TUI Contract

## Shared Read Model

CLI timeline/inspection/history/search, JSON export, Markdown export, and the TUI MUST call
the same read-only query layer. The query layer returns source records, structured
enrichments, derived file differences, commit links, and explicit capture limitations.

Every result is ordered by `timestamp ASC, sequence ASC, event_id ASC` and includes stable IDs
and nullable source references. Equal timestamps never use map or database incidental order.

## JSON Export

The root object contains `schema_version`, `repository`, `task`, `events`, `sessions`,
`workspace_changes`, `commits`, and `limitations`. Events retain the canonical fields from
[event-contract.md](event-contract.md). Raw payloads are referenced by digest unless the user
explicitly requests local payload inclusion.

## Markdown Export

Markdown contains task metadata, an ordered timeline, session and command summaries, workspace
change labels, commit links, raw blob references, and a limitations section. It is a
presentation of the same query result, not a rewritten forensic record.

## TUI

The TUI is read-only and exposes task list, timeline, session/raw transcript reference,
workspace changes, command/test results, commit details, navigation, and quit. It uses the
same ordering and source/enrichment labels as CLI and export. No key binding executes a
command, writes a file, changes Git state, starts/stops a task, or appends evidence.
