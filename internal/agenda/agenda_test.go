package agenda

import (
	"testing"
	"time"

	"github.com/kojan1/tboard/internal/board"
	"github.com/kojan1/tboard/internal/parser"
	"github.com/kojan1/tboard/internal/task"
)

func TestBuildTimedAndUntimed(t *testing.T) {
	date := task.NewDate(2026, time.June, 8)
	src := "## To Do\n" +
		"- [ ] standup ⏳ 2026-06-08 ⌚ 09:30-10:00\n" +
		"- [ ] deep work ⏳ 2026-06-08 ⌚ 08:00-09:00\n" +
		"- [ ] reply emails ⏳ 2026-06-08\n" +
		"- [ ] other day ⏳ 2026-06-09 ⌚ 10:00-11:00\n" +
		"- [ ] no date ⌚ 12:00-13:00\n"
	b := board.New("Work", parser.Parse(src))
	d := Build([]*board.Board{b}, date)

	if len(d.Timed) != 2 {
		t.Fatalf("timed = %d, want 2", len(d.Timed))
	}
	if len(d.Untimed) != 1 {
		t.Fatalf("untimed = %d, want 1", len(d.Untimed))
	}
	// Sorted by start: deep work (08:00) before standup (09:30).
	if d.Timed[0].Task.Description != "deep work" || d.Timed[1].Task.Description != "standup" {
		t.Errorf("timed order wrong: %q then %q", d.Timed[0].Task.Description, d.Timed[1].Task.Description)
	}
	if d.Timed[0].Block.StartMin != 8*60 {
		t.Errorf("deep work start = %d", d.Timed[0].Block.StartMin)
	}
	if d.Untimed[0].Task.Description != "reply emails" {
		t.Errorf("untimed = %q", d.Untimed[0].Task.Description)
	}
}
