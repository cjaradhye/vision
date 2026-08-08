package main

import (
	"fmt"
	"os"

	"golang.org/x/term"

	"vision/internal/render"
)

// wantColor reports whether ANSI styling should be emitted when writing to
// f: f must be a real terminal, and NO_COLOR (no-color.org) must be unset.
func wantColor(f *os.File) bool {
	return term.IsTerminal(int(f.Fd())) && os.Getenv("NO_COLOR") == ""
}

// runTimeline implements `vision timeline [--task <task-id>]`.
func runTimeline(args []string, stdout, stderr *os.File) int {
	taskID, ok := parseOptionalTaskFlag(args)
	if !ok {
		fmt.Fprintln(stderr, "vision: timeline: usage: vision timeline [--task <task-id>]")
		return 1
	}

	db, repositoryID, _, err := openInitializedStore()
	if err != nil {
		fmt.Fprintf(stderr, "vision: timeline: %v\n", err)
		return 1
	}
	defer db.Close()

	if err := render.RunTimeline(stdout, db, repositoryID, taskID, wantColor(stdout)); err != nil {
		fmt.Fprintf(stderr, "vision: timeline: %v\n", err)
		return 1
	}
	return 0
}

// runInspect implements `vision inspect <task-id|commit-sha|HEAD>`.
func runInspect(args []string, stdout, stderr *os.File) int {
	if len(args) != 1 || args[0] == "" {
		fmt.Fprintln(stderr, "vision: inspect: usage: vision inspect <task-id|commit-sha|HEAD>")
		return 1
	}
	target := args[0]

	db, repositoryID, repoRoot, err := openInitializedStore()
	if err != nil {
		fmt.Fprintf(stderr, "vision: inspect: %v\n", err)
		return 1
	}
	defer db.Close()

	if err := render.RunInspect(stdout, db, repositoryID, repoRoot, target, wantColor(stdout)); err != nil {
		fmt.Fprintf(stderr, "vision: inspect: %v\n", err)
		return 1
	}
	return 0
}

// runHistory implements `vision history`.
func runHistory(args []string, stdout, stderr *os.File) int {
	if len(args) != 0 {
		fmt.Fprintln(stderr, "vision: history: usage: vision history")
		return 1
	}

	db, repositoryID, _, err := openInitializedStore()
	if err != nil {
		fmt.Fprintf(stderr, "vision: history: %v\n", err)
		return 1
	}
	defer db.Close()

	if err := render.RunHistory(stdout, db, repositoryID, wantColor(stdout)); err != nil {
		fmt.Fprintf(stderr, "vision: history: %v\n", err)
		return 1
	}
	return 0
}

// runSearch implements `vision search <query>`.
func runSearch(args []string, stdout, stderr *os.File) int {
	if len(args) != 1 || args[0] == "" {
		fmt.Fprintln(stderr, "vision: search: usage: vision search <query>")
		return 1
	}
	queryText := args[0]

	db, repositoryID, _, err := openInitializedStore()
	if err != nil {
		fmt.Fprintf(stderr, "vision: search: %v\n", err)
		return 1
	}
	defer db.Close()

	if err := render.RunSearch(stdout, db, repositoryID, queryText, wantColor(stdout)); err != nil {
		fmt.Fprintf(stderr, "vision: search: %v\n", err)
		return 1
	}
	return 0
}

// runExport implements
// `vision export --format json|markdown [--task <task-id>] [--output <path>]`.
// Without --output, the export is written to stdout, per
// contracts/cli-contract.md's "successful machine-readable JSON goes to
// stdout or the explicitly selected output path" rule.
func runExport(args []string, stdout, stderr *os.File) int {
	format, taskID, outputPath, ok := parseExportArgs(args)
	if !ok {
		fmt.Fprintln(stderr, "vision: export: usage: vision export --format json|markdown [--task <task-id>] [--output <path>]")
		return 1
	}

	db, repositoryID, _, err := openInitializedStore()
	if err != nil {
		fmt.Fprintf(stderr, "vision: export: %v\n", err)
		return 1
	}
	defer db.Close()

	out := stdout
	if outputPath != "" {
		f, err := os.Create(outputPath)
		if err != nil {
			fmt.Fprintf(stderr, "vision: export: open %s for writing: %v\n", outputPath, err)
			return 1
		}
		defer f.Close()
		out = f
	}

	if err := render.RunExport(out, db, repositoryID, taskID, format); err != nil {
		fmt.Fprintf(stderr, "vision: export: %v\n", err)
		return 1
	}
	return 0
}

// parseOptionalTaskFlag parses an optional `--task <task-id>` flag and
// nothing else. ok is false for any other argument shape.
func parseOptionalTaskFlag(args []string) (taskID *string, ok bool) {
	switch len(args) {
	case 0:
		return nil, true
	case 2:
		if args[0] != "--task" || args[1] == "" {
			return nil, false
		}
		id := args[1]
		return &id, true
	default:
		return nil, false
	}
}

// parseExportArgs parses `--format json|markdown [--task <task-id>] [--output <path>]`
// in any order. ok is false if --format is missing, its value is not
// "json" or "markdown", or any flag is malformed.
func parseExportArgs(args []string) (format render.ExportFormat, taskID *string, outputPath string, ok bool) {
	var formatSeen bool

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--format":
			if i+1 >= len(args) {
				return "", nil, "", false
			}
			i++
			switch args[i] {
			case string(render.ExportFormatJSON):
				format = render.ExportFormatJSON
			case string(render.ExportFormatMarkdown):
				format = render.ExportFormatMarkdown
			default:
				return "", nil, "", false
			}
			formatSeen = true
		case "--task":
			if i+1 >= len(args) || args[i+1] == "" {
				return "", nil, "", false
			}
			i++
			id := args[i]
			taskID = &id
		case "--output":
			if i+1 >= len(args) || args[i+1] == "" {
				return "", nil, "", false
			}
			i++
			outputPath = args[i]
		default:
			return "", nil, "", false
		}
	}

	if !formatSeen {
		return "", nil, "", false
	}
	return format, taskID, outputPath, true
}
