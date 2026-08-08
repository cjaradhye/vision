// Package tui implements Vision's read-only terminal explorer (Capability
// 8 / User Story 9): a minimal internal renderer over terminal input, not a
// hosted or network-backed UI framework. Every fact it shows comes from
// internal/query, the same read-only layer the CLI and exporters use; no
// key binding in this package may execute a command, write a file, change
// Git state, start or stop a task, or append evidence
// (query-export-contract.md's TUI section).
package tui

import "vision/internal/query"

// Screen identifies which view is currently active.
type Screen int

const (
	// ScreenTaskList shows every recorded task (query.History).
	ScreenTaskList Screen = iota
	// ScreenTimeline shows one selected task's full evidence
	// (query.InspectTask): events, sessions, workspace changes, commits.
	ScreenTimeline
	// ScreenDetail shows the full detail of one selected row from the
	// timeline screen.
	ScreenDetail
	// ScreenQuit is a terminal state: the app loop exits once the model
	// reaches it.
	ScreenQuit
)

// RowKind identifies which section of an EvidenceSet a Row selects into.
type RowKind int

const (
	RowEvent RowKind = iota
	RowSession
	RowWorkspaceChange
	RowCommit
)

// Row is one selectable line on the timeline screen: it names which
// EvidenceSet slice and index it points at, so the detail screen can render
// exactly that item without re-querying anything.
type Row struct {
	Kind  RowKind
	Index int
}

// Command is an effect the pure Model cannot perform itself (a database
// read, or quitting the process). Handle returns one so app.go can execute
// it and hand the result back via SetEvidenceSet.
type Command int

const (
	// CmdNone means the transition was handled entirely within the model;
	// no further action is needed before the next render.
	CmdNone Command = iota
	// CmdLoadTask asks the caller to load the selected task's evidence via
	// query.InspectTask and pass the result to SetEvidenceSet.
	CmdLoadTask
	// CmdQuit asks the caller to end the app loop.
	CmdQuit
)

// Model is the TUI's entire navigation state machine: which screen is
// active, what is selected on it, and an explicit empty-state flag. It
// never touches a database or the filesystem itself, which is what makes it
// possible to unit test with synthetic key events and no real terminal or
// store (T070).
type Model struct {
	Screen Screen

	// Task list state (query.History's result).
	Tasks     []query.TaskSummary
	TaskIndex int
	Empty     bool // true when there are no recorded tasks at all

	// Timeline/detail state for the currently selected task, loaded via
	// query.InspectTask. Set is nil until a task has been entered at least
	// once.
	Set      *query.EvidenceSet
	Rows     []Row
	RowIndex int
}

// NewModel builds the initial task-list state from an already-loaded
// query.History result. Empty is set explicitly rather than left to be
// inferred later from len(Tasks) == 0 at render time, per the "empty/error
// states" requirement in T070 and Acceptance Scenario 3 in
// capabilities/08-read-only-tui.md.
func NewModel(tasks []query.TaskSummary) *Model {
	return &Model{
		Screen: ScreenTaskList,
		Tasks:  tasks,
		Empty:  len(tasks) == 0,
	}
}

// SelectedTaskID returns the task_id at TaskIndex, or "" if there is no
// selectable task (an empty list, or an out-of-range index).
func (m *Model) SelectedTaskID() string {
	if m.TaskIndex < 0 || m.TaskIndex >= len(m.Tasks) {
		return ""
	}
	return m.Tasks[m.TaskIndex].Task.TaskID
}

// SelectedRow returns the Row at RowIndex and true, or a zero Row and false
// if there is nothing selected (no task loaded yet, or an empty timeline).
func (m *Model) SelectedRow() (Row, bool) {
	if m.RowIndex < 0 || m.RowIndex >= len(m.Rows) {
		return Row{}, false
	}
	return m.Rows[m.RowIndex], true
}

// BuildRows flattens one EvidenceSet's selectable sections into a single
// ordered list, in the same order the CLI/export renderers already present
// them (events, then sessions, then workspace changes, then commits) so TUI
// navigation order matches CLI/export order (query-export-contract.md).
// Section headers and the Limitations list are informational only and are
// not selectable rows.
func BuildRows(set *query.EvidenceSet) []Row {
	if set == nil {
		return nil
	}
	var rows []Row
	for i := range set.Events {
		rows = append(rows, Row{Kind: RowEvent, Index: i})
	}
	for i := range set.Sessions {
		rows = append(rows, Row{Kind: RowSession, Index: i})
	}
	for i := range set.WorkspaceChanges {
		rows = append(rows, Row{Kind: RowWorkspaceChange, Index: i})
	}
	for i := range set.Commits {
		rows = append(rows, Row{Kind: RowCommit, Index: i})
	}
	return rows
}

// SetEvidenceSet installs a task's evidence, loaded by the caller via
// query.InspectTask in response to a CmdLoadTask, and transitions to the
// timeline screen. It never performs the load itself: Model has no database
// handle.
func (m *Model) SetEvidenceSet(set *query.EvidenceSet) {
	m.Set = set
	m.Rows = BuildRows(set)
	m.RowIndex = 0
	m.Screen = ScreenTimeline
}

// Handle applies action to the model's current screen and returns the
// Command the caller must perform before the next render, if any. It is the
// single entry point exercised by model_test.go's synthetic key-event
// tests.
func (m *Model) Handle(action Action) Command {
	if action == ActionQuit {
		m.Screen = ScreenQuit
		return CmdQuit
	}

	switch m.Screen {
	case ScreenTaskList:
		return m.handleTaskList(action)
	case ScreenTimeline:
		return m.handleTimeline(action)
	case ScreenDetail:
		return m.handleDetail(action)
	default:
		return CmdNone
	}
}

func (m *Model) handleTaskList(action Action) Command {
	if m.Empty {
		return CmdNone
	}
	switch action {
	case ActionUp:
		if m.TaskIndex > 0 {
			m.TaskIndex--
		}
	case ActionDown:
		if m.TaskIndex < len(m.Tasks)-1 {
			m.TaskIndex++
		}
	case ActionEnter:
		if m.SelectedTaskID() != "" {
			return CmdLoadTask
		}
	}
	return CmdNone
}

func (m *Model) handleTimeline(action Action) Command {
	switch action {
	case ActionUp:
		if m.RowIndex > 0 {
			m.RowIndex--
		}
	case ActionDown:
		if m.RowIndex < len(m.Rows)-1 {
			m.RowIndex++
		}
	case ActionEnter:
		if len(m.Rows) > 0 {
			m.Screen = ScreenDetail
		}
	case ActionBack:
		m.Screen = ScreenTaskList
		m.Set = nil
		m.Rows = nil
		m.RowIndex = 0
	}
	return CmdNone
}

func (m *Model) handleDetail(action Action) Command {
	if action == ActionBack {
		m.Screen = ScreenTimeline
	}
	return CmdNone
}
