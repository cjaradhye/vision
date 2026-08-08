package tui

import (
	"testing"

	"vision/internal/query"
	"vision/internal/repository"
)

func TestNewModel_EmptyFlag(t *testing.T) {
	empty := NewModel(nil)
	if !empty.Empty {
		t.Errorf("expected Empty=true for no tasks")
	}
	if empty.Screen != ScreenTaskList {
		t.Errorf("expected initial screen to be ScreenTaskList, got %v", empty.Screen)
	}

	nonEmpty := NewModel(fixtureTasks())
	if nonEmpty.Empty {
		t.Errorf("expected Empty=false when tasks are present")
	}
}

func TestModel_TaskListNavigation(t *testing.T) {
	m := NewModel(fixtureTasks())

	if cmd := m.Handle(ActionDown); cmd != CmdNone || m.TaskIndex != 1 {
		t.Fatalf("ActionDown: got index=%d cmd=%v, want index=1 cmd=CmdNone", m.TaskIndex, cmd)
	}
	// Bounded: another Down at the last task must not go out of range.
	if cmd := m.Handle(ActionDown); cmd != CmdNone || m.TaskIndex != 1 {
		t.Fatalf("ActionDown at bottom: got index=%d cmd=%v, want index=1 cmd=CmdNone", m.TaskIndex, cmd)
	}
	if cmd := m.Handle(ActionUp); cmd != CmdNone || m.TaskIndex != 0 {
		t.Fatalf("ActionUp: got index=%d cmd=%v, want index=0 cmd=CmdNone", m.TaskIndex, cmd)
	}
	// Bounded: Up at the first task must not go negative.
	if cmd := m.Handle(ActionUp); cmd != CmdNone || m.TaskIndex != 0 {
		t.Fatalf("ActionUp at top: got index=%d cmd=%v, want index=0 cmd=CmdNone", m.TaskIndex, cmd)
	}
}

func TestModel_EnterOnTaskListRequestsLoad(t *testing.T) {
	m := NewModel(fixtureTasks())
	cmd := m.Handle(ActionEnter)
	if cmd != CmdLoadTask {
		t.Fatalf("expected CmdLoadTask, got %v", cmd)
	}
	if m.Screen != ScreenTaskList {
		t.Fatalf("expected screen to stay ScreenTaskList until SetEvidenceSet is called, got %v", m.Screen)
	}
	if got := m.SelectedTaskID(); got != "task-1" {
		t.Fatalf("expected selected task task-1, got %q", got)
	}
}

func TestModel_EnterOnEmptyTaskListIsNoop(t *testing.T) {
	m := NewModel(nil)
	if cmd := m.Handle(ActionEnter); cmd != CmdNone {
		t.Fatalf("expected CmdNone for Enter on empty task list, got %v", cmd)
	}
	if m.Screen != ScreenTaskList {
		t.Fatalf("expected screen to remain ScreenTaskList, got %v", m.Screen)
	}
}

func TestModel_SetEvidenceSetTransitionsToTimeline(t *testing.T) {
	m := NewModel(fixtureTasks())
	m.Handle(ActionEnter)
	m.SetEvidenceSet(fixtureEvidenceSet())

	if m.Screen != ScreenTimeline {
		t.Fatalf("expected ScreenTimeline, got %v", m.Screen)
	}
	// 2 events + 1 session + 1 workspace change + 1 commit = 5 rows.
	if len(m.Rows) != 5 {
		t.Fatalf("expected 5 rows, got %d: %+v", len(m.Rows), m.Rows)
	}
	if m.RowIndex != 0 {
		t.Fatalf("expected RowIndex reset to 0, got %d", m.RowIndex)
	}
}

func TestModel_TimelineNavigationAndBack(t *testing.T) {
	m := NewModel(fixtureTasks())
	m.Handle(ActionEnter)
	m.SetEvidenceSet(fixtureEvidenceSet())

	m.Handle(ActionDown)
	m.Handle(ActionDown)
	if m.RowIndex != 2 {
		t.Fatalf("expected RowIndex=2 after two Downs, got %d", m.RowIndex)
	}

	// Enter drills into detail.
	if cmd := m.Handle(ActionEnter); cmd != CmdNone || m.Screen != ScreenDetail {
		t.Fatalf("expected ScreenDetail after Enter, got screen=%v cmd=%v", m.Screen, cmd)
	}

	// Back from detail returns to timeline, preserving selection.
	m.Handle(ActionBack)
	if m.Screen != ScreenTimeline || m.RowIndex != 2 {
		t.Fatalf("expected back to ScreenTimeline with RowIndex=2, got screen=%v rowIndex=%d", m.Screen, m.RowIndex)
	}

	// Back from timeline returns to the task list and clears loaded state.
	m.Handle(ActionBack)
	if m.Screen != ScreenTaskList {
		t.Fatalf("expected ScreenTaskList, got %v", m.Screen)
	}
	if m.Set != nil || m.Rows != nil {
		t.Fatalf("expected Set/Rows cleared after returning to task list")
	}
}

func TestModel_QuitFromAnyScreen(t *testing.T) {
	for _, screen := range []Screen{ScreenTaskList, ScreenTimeline, ScreenDetail} {
		m := NewModel(fixtureTasks())
		m.Screen = screen
		cmd := m.Handle(ActionQuit)
		if cmd != CmdQuit {
			t.Fatalf("screen %v: expected CmdQuit, got %v", screen, cmd)
		}
		if m.Screen != ScreenQuit {
			t.Fatalf("screen %v: expected ScreenQuit, got %v", screen, m.Screen)
		}
	}
}

func TestModel_TimelineRowBoundsAreClamped(t *testing.T) {
	m := NewModel(fixtureTasks())
	m.Handle(ActionEnter)
	m.SetEvidenceSet(&query.EvidenceSet{Task: &repository.Task{TaskID: "task-1"}})

	if len(m.Rows) != 0 {
		t.Fatalf("expected no rows for an empty EvidenceSet, got %d", len(m.Rows))
	}
	if cmd := m.Handle(ActionDown); cmd != CmdNone || m.RowIndex != 0 {
		t.Fatalf("expected no movement on empty rows, got index=%d cmd=%v", m.RowIndex, cmd)
	}
	// Enter must not crash into ScreenDetail when there is nothing to show.
	if cmd := m.Handle(ActionEnter); cmd != CmdNone || m.Screen != ScreenTimeline {
		t.Fatalf("expected Enter on empty rows to stay on ScreenTimeline, got screen=%v cmd=%v", m.Screen, cmd)
	}
}
