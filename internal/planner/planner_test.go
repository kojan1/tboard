package planner

import (
	"testing"
	"time"

	"github.com/kojan1/tboard/internal/board"
	"github.com/kojan1/tboard/internal/parser"
	"github.com/kojan1/tboard/internal/task"
)

func TestBuildGroupsAndOrdering(t *testing.T) {
	today := task.NewDate(2026, time.June, 4)

	src := "" +
		"## To Do\n" +
		"- [ ] overdue thing ⏳ 2026-06-01\n" +
		"- [ ] today plain ⏳ 2026-06-04\n" +
		"- [ ] today urgent ⏳ 2026-06-04 🔺\n" +
		"- [ ] tomorrow thing ⏳ 2026-06-05\n" +
		"- [ ] due today only 📅 2026-06-04\n" +
		"- [ ] no dates at all\n" +
		"- [x] done today ⏳ 2026-06-04\n" +
		"- [ ] far future ⏳ 2026-07-01\n"

	b := board.New("Work", parser.Parse(src))
	g := Build([]*board.Board{b}, today)

	// Today = overdue + 2 scheduled-today + 1 due-today = 4; done & no-date & future excluded.
	if len(g.Today) != 4 {
		t.Fatalf("Today count = %d, want 4: %+v", len(g.Today), descs(g.Today))
	}
	if len(g.Tomorrow) != 1 {
		t.Fatalf("Tomorrow count = %d, want 1", len(g.Tomorrow))
	}

	// Overdue sorts first.
	if !g.Today[0].Overdue || g.Today[0].Task.Description != "overdue thing" {
		t.Errorf("first Today entry = %q (overdue=%v), want overdue thing", g.Today[0].Task.Description, g.Today[0].Overdue)
	}
	// Among same-date today entries, higher priority sorts earlier.
	got := descs(g.Today)
	if indexOf(got, "today urgent") > indexOf(got, "today plain") {
		t.Errorf("urgent should sort before plain: %v", got)
	}
}

func TestFlatAndAt(t *testing.T) {
	today := task.NewDate(2026, time.June, 4)
	src := "## C\n- [ ] a ⏳ 2026-06-04\n- [ ] b ⏳ 2026-06-05\n"
	b := board.New("B", parser.Parse(src))
	g := Build([]*board.Board{b}, today)

	if g.Len() != 2 {
		t.Fatalf("len = %d", g.Len())
	}
	flat := g.Flat()
	if flat[0].Task.Description != "a" || flat[1].Task.Description != "b" {
		t.Errorf("flat order wrong: %v", descs(flat))
	}
	if e, ok := g.At(1); !ok || e.Task.Description != "b" {
		t.Errorf("At(1) = %+v, ok=%v", e, ok)
	}
	if _, ok := g.At(2); ok {
		t.Error("At(2) should be out of range")
	}
}

func descs(es []Entry) []string {
	out := make([]string, len(es))
	for i, e := range es {
		out[i] = e.Task.Description
	}
	return out
}

func indexOf(ss []string, s string) int {
	for i, v := range ss {
		if v == s {
			return i
		}
	}
	return -1
}
