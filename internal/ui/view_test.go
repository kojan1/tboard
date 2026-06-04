package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/kojan1/tboard/internal/board"
	"github.com/kojan1/tboard/internal/parser"
)

func testModel(t *testing.T) Model {
	t.Helper()
	src := "## To Do\n- [ ] alpha @bob #core ⏳ 2026-06-10 🔺\n- [ ] beta\n\n## Doing\n- [ ] gamma ⌚ 09:00-10:30\n\n## Done\n- [x] delta ✅ 2026-06-01\n"
	b := board.New("Work", parser.Parse(src))
	m := New([]*board.Board{b}, nil)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	return next.(Model)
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
