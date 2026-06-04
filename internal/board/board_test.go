package board

import (
	"testing"

	"github.com/kojan1/tboard/internal/parser"
	"github.com/kojan1/tboard/internal/task"
)

func newBoard(t *testing.T) *Board {
	t.Helper()
	src := "## To Do\n- [ ] alpha\n- [ ] beta\n\n## Done\n- [x] gamma ✅ 2026-01-01\n"
	b := New("test", parser.Parse(src))
	b.ArchiveColumn = "Archive"
	return b
}

func TestToggleSetsAndClearsDoneDate(t *testing.T) {
	b := newBoard(t)
	b.ToggleDone(0, 0)
	c := b.Columns()[0].Cards[0]
	if !c.Done || c.DoneDate == nil {
		t.Fatalf("expected done with date, got done=%v date=%v", c.Done, c.DoneDate)
	}
	b.ToggleDone(0, 0)
	if c2 := b.Columns()[0].Cards[0]; c2.Done || c2.DoneDate != nil {
		t.Fatalf("expected open with no date, got done=%v date=%v", c2.Done, c2.DoneDate)
	}
}

func TestCyclePriorityWraps(t *testing.T) {
	b := newBoard(t)
	want := []task.Priority{
		task.PriorityLowest, task.PriorityLow, task.PriorityMedium,
		task.PriorityHigh, task.PriorityHighest, task.PriorityNone,
	}
	for i, w := range want {
		b.CyclePriority(0, 0)
		if got := b.Columns()[0].Cards[0].Priority; got != w {
			t.Errorf("step %d: priority = %v, want %v", i, got, w)
		}
	}
}

func TestUndoRestoresPreviousState(t *testing.T) {
	b := newBoard(t)
	before := b.Serialize()
	b.NewCard(0, "delta")
	if len(b.Columns()[0].Cards) != 3 {
		t.Fatalf("expected 3 cards after add")
	}
	if !b.Undo() {
		t.Fatal("undo returned false")
	}
	if b.Serialize() != before {
		t.Errorf("undo did not restore original:\n want %q\n got  %q", before, b.Serialize())
	}
}

func TestMoveToColumn(t *testing.T) {
	b := newBoard(t)
	col, idx, ok := b.MoveToColumn(0, 0, 1)
	if !ok || col != 1 {
		t.Fatalf("move failed: col=%d ok=%v", col, ok)
	}
	if got := b.Columns()[1].Cards[idx].Description; got != "alpha" {
		t.Errorf("moved card description = %q", got)
	}
	if len(b.Columns()[0].Cards) != 1 {
		t.Errorf("source column should have 1 card, has %d", len(b.Columns()[0].Cards))
	}
}

func TestArchiveCreatesColumn(t *testing.T) {
	b := newBoard(t)
	if !b.Archive(0, 0) {
		t.Fatal("archive failed")
	}
	cols := b.Columns()
	last := cols[len(cols)-1]
	if last.Title != "Archive" || len(last.Cards) != 1 {
		t.Errorf("archive column = %q with %d cards", last.Title, len(last.Cards))
	}
}
