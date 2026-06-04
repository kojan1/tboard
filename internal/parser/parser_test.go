package parser

import (
	"testing"

	"github.com/kojan1/tboard/internal/task"
)

const canonicalBoard = `---
title: Work
---

# Work board

## To Do
- [ ] Write the parser @alice #core ⏳ 2026-06-04 📅 2026-06-10 🔺
- [ ] Plan the agenda zone

## In Progress
- [ ] Wire the board view ⌚ 09:00-10:30 🔼
  - subtask kept verbatim

## Done
- [x] Scaffold the module ✅ 2026-06-04
`

func TestRoundTripByteIdentical(t *testing.T) {
	got := Parse(canonicalBoard).Serialize()
	if got != canonicalBoard {
		t.Fatalf("round-trip not byte-identical:\n--- want ---\n%q\n--- got ---\n%q", canonicalBoard, got)
	}
}

func TestSerializeIsIdempotent(t *testing.T) {
	inputs := []string{
		canonicalBoard,
		"## A\n- [ ] no trailing newline",
		"",
		"## Empty column\n",
		"just preamble, no columns\n",
		"## Mixed\n- [x] done 📅 2026-01-02 🔽\n\n- [ ] spaced out\n",
		// metadata mid-line and out of order gets canonicalised on first pass:
		"## Messy\n- [ ] 🔺 do a thing 📅 2026-02-02 ⏳ 2026-02-01\n",
	}
	for _, in := range inputs {
		once := Parse(in).Serialize()
		twice := Parse(once).Serialize()
		if once != twice {
			t.Errorf("not idempotent for %q:\n once: %q\ntwice: %q", in, once, twice)
		}
	}
}

func TestParseFields(t *testing.T) {
	doc := Parse(canonicalBoard)
	if len(doc.Columns) != 3 {
		t.Fatalf("want 3 columns, got %d", len(doc.Columns))
	}
	if doc.Columns[0].Title != "To Do" {
		t.Errorf("col0 title = %q", doc.Columns[0].Title)
	}

	first := doc.Columns[0].Cards[0]
	if first.Done {
		t.Error("first card should be open")
	}
	if first.Priority != task.PriorityHighest {
		t.Errorf("priority = %v, want highest", first.Priority)
	}
	if first.Scheduled == nil || first.Scheduled.String() != "2026-06-04" {
		t.Errorf("scheduled = %v", first.Scheduled)
	}
	if first.Due == nil || first.Due.String() != "2026-06-10" {
		t.Errorf("due = %v", first.Due)
	}
	if first.Description != "Write the parser @alice #core" {
		t.Errorf("description = %q", first.Description)
	}
	if got := first.Tags(); len(got) != 1 || got[0] != "core" {
		t.Errorf("tags = %v", got)
	}
	if got := first.Assignees(); len(got) != 1 || got[0] != "alice" {
		t.Errorf("assignees = %v", got)
	}

	prog := doc.Columns[1].Cards[0]
	if prog.Block == nil || prog.Block.String() != "09:00-10:30" {
		t.Errorf("block = %v", prog.Block)
	}
	// The indented sub-bullet plus the blank line before the next column are
	// both preserved verbatim as trailing content of this card.
	if len(prog.Trailing) != 2 || prog.Trailing[0] != "  - subtask kept verbatim" || prog.Trailing[1] != "" {
		t.Errorf("trailing = %q", prog.Trailing)
	}

	done := doc.Columns[2].Cards[0]
	if !done.Done {
		t.Error("done card should be done")
	}
	if done.DoneDate == nil || done.DoneDate.String() != "2026-06-04" {
		t.Errorf("done date = %v", done.DoneDate)
	}
}

func TestTimeBlockParsing(t *testing.T) {
	b, err := task.ParseTimeBlock("09:05-10:30")
	if err != nil {
		t.Fatal(err)
	}
	if b.StartMin != 9*60+5 || b.EndMin != 10*60+30 {
		t.Errorf("got %+v", b)
	}
	if b.String() != "09:05-10:30" {
		t.Errorf("string = %q", b.String())
	}
}
