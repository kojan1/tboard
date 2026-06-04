package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/kojan1/tboard/internal/board"
	"github.com/kojan1/tboard/internal/parser"
	"github.com/kojan1/tboard/internal/task"
)

func testModel(t *testing.T) Model {
	t.Helper()
	src := "## To Do\n- [ ] alpha @bob #core ⏳ 2026-06-10 🔺\n- [ ] beta\n\n## Doing\n- [ ] gamma ⌚ 09:00-10:30\n\n## Done\n- [x] delta ✅ 2026-06-01\n"
	b := board.New("Work", parser.Parse(src))
	m := New([]*board.Board{b}, nil, Options{})
	next, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	return next.(Model)
}

func plannerModel(t *testing.T) (Model, *board.Board) {
	t.Helper()
	today := task.Today().String()
	tomorrow := task.Today().AddDays(1).String()
	src := "## To Do\n- [ ] plan me ⏳ " + today + "\n- [ ] later ⏳ " + tomorrow + "\n- [ ] someday\n"
	b := board.New("Work", parser.Parse(src))
	m := New([]*board.Board{b}, nil, Options{Planner: true})
	next, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	return next.(Model), b
}

func press(m Model, key string) Model {
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
	return next.(Model)
}

func TestViewRendersColumnsAndCards(t *testing.T) {
	m := testModel(t)
	out := m.View()
	for _, want := range []string{"tboard", "To Do", "Doing", "Done", "alpha", "gamma", "delta"} {
		if !strings.Contains(out, want) {
			t.Errorf("rendered frame missing %q", want)
		}
	}
	t.Logf("\n%s", out)
}

func TestEnterTogglesDone(t *testing.T) {
	m := testModel(t)
	// cursor starts at To Do / alpha
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(Model)
	if !m.active().Columns()[0].Cards[0].Done {
		t.Fatal("Enter did not mark alpha done")
	}
}

func TestNavigationAndPriorityCycle(t *testing.T) {
	m := testModel(t)
	m = press(m, "p") // alpha: highest -> none (it was highest)
	if got := m.active().Columns()[0].Cards[0].Priority.String(); got != "none" {
		t.Errorf("after cycle from highest, priority = %s, want none", got)
	}
	m = press(m, "j") // move to beta
	if m.row != 1 {
		t.Errorf("row = %d after j, want 1", m.row)
	}
	m = press(m, "l") // move to Doing column
	if m.col != 1 {
		t.Errorf("col = %d after l, want 1", m.col)
	}
}

func TestMoveCardRightFollowsCard(t *testing.T) {
	m := testModel(t)
	m = press(m, "L") // move alpha from To Do -> Doing
	if m.col != 1 {
		t.Fatalf("cursor col = %d after move, want 1", m.col)
	}
	doing := m.active().Columns()[1].Cards
	if doing[len(doing)-1].Description != "alpha @bob #core" {
		t.Errorf("alpha not at end of Doing: %q", doing[len(doing)-1].Description)
	}
}

func TestPlannerRendersWhenShown(t *testing.T) {
	m, _ := plannerModel(t)
	out := m.View()
	for _, want := range []string{"Planner", "Today", "Tomorrow", "plan me", "later"} {
		if !strings.Contains(out, want) {
			t.Errorf("planner frame missing %q", want)
		}
	}
	// "someday" has no date, so it must not appear in the planner — but it does
	// appear on the board, so just assert the planner buckets are right.
	if g := m.plannerGroups(); len(g.Today) != 1 || len(g.Tomorrow) != 1 {
		t.Errorf("planner buckets = today %d / tomorrow %d, want 1/1", len(g.Today), len(g.Tomorrow))
	}
	t.Logf("\n%s", out)
}

func TestFocusPlannerAndToggleAcrossZone(t *testing.T) {
	m, b := plannerModel(t)
	m = press(m, "v")
	if !m.focusPlanner {
		t.Fatal("v did not focus the planner")
	}
	// Enter toggles the planner-targeted card (Today bucket = "plan me").
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(Model)
	if !b.Columns()[0].Cards[0].Done {
		t.Fatal("Enter in planner focus did not mark 'plan me' done")
	}
	// A done task drops out of the planner.
	if g := m.plannerGroups(); len(g.Today) != 0 {
		t.Errorf("Today bucket should be empty after completion, got %d", len(g.Today))
	}
}

func TestPlannerScheduleToTodayFromBoard(t *testing.T) {
	m, _ := plannerModel(t)
	// On the board, cursor starts at To Do/plan me; move to "someday" (row 2).
	m = press(m, "j")
	m = press(m, "j")
	if m.row != 2 {
		t.Fatalf("row = %d, want 2 (someday)", m.row)
	}
	m = press(m, "t") // schedule today
	if g := m.plannerGroups(); len(g.Today) != 2 {
		t.Errorf("Today bucket = %d after scheduling someday, want 2", len(g.Today))
	}
}

func agendaModel(t *testing.T) (Model, *board.Board) {
	t.Helper()
	today := task.Today().String()
	src := "## To Do\n" +
		"- [ ] deep work ⏳ " + today + " ⌚ 08:00-09:00\n" +
		"- [ ] standup ⏳ " + today + " ⌚ 09:30-10:00\n" +
		"- [ ] emails ⏳ " + today + "\n"
	b := board.New("Work", parser.Parse(src))
	m := New([]*board.Board{b}, nil, Options{})
	next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 36})
	m = next.(Model)
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyF2}) // enter agenda
	m = next.(Model)
	return m, b
}

func TestAgendaRendersTimeline(t *testing.T) {
	m, _ := agendaModel(t)
	if m.zone != zoneAgenda {
		t.Fatal("F2 did not switch to the agenda zone")
	}
	out := m.View()
	for _, want := range []string{"Agenda", "agenda", "08:00", "deep work", "standup", "Unscheduled", "emails"} {
		if !strings.Contains(out, want) {
			t.Errorf("agenda frame missing %q", want)
		}
	}
	t.Logf("\n%s", out)
}

func TestAgendaArmNudgeAndResize(t *testing.T) {
	m, b := agendaModel(t)
	// Selection defaults to the earliest timed entry (deep work, 08:00-09:00).
	m = press(m, "c")
	if !m.armed {
		t.Fatal("c did not arm")
	}
	m = press(m, "j") // nudge +15 → 08:15-09:15
	if got := b.Columns()[0].Cards[0].Block.String(); got != "08:15-09:15" {
		t.Fatalf("after nudge, block = %s, want 08:15-09:15", got)
	}
	m = press(m, "+") // grow end +15 → 08:15-09:30
	if got := b.Columns()[0].Cards[0].Block.String(); got != "08:15-09:30" {
		t.Fatalf("after grow, block = %s, want 08:15-09:30", got)
	}
	m = press(m, "-") // shrink end -15 → 08:15-09:15
	if got := b.Columns()[0].Cards[0].Block.String(); got != "08:15-09:15" {
		t.Errorf("after shrink, block = %s, want 08:15-09:15", got)
	}
}

func TestAgendaDayNavigation(t *testing.T) {
	m, _ := agendaModel(t)
	before := m.agendaDate.String()
	m = press(m, "]")
	if m.agendaDate.String() == before {
		t.Fatal("] did not advance the day")
	}
	if g := m.agendaDay(); len(g.Timed) != 0 {
		t.Errorf("next day should have no timed entries, got %d", len(g.Timed))
	}
	m = press(m, "[")
	if m.agendaDate.String() != before {
		t.Errorf("[ did not return to the original day")
	}
	if g := m.agendaDay(); len(g.Timed) != 2 {
		t.Errorf("back on today, timed = %d, want 2", len(g.Timed))
	}
}
