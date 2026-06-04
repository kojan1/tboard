// Package board is the mutable store over a parsed markdown board: it exposes
// card operations, an undo stack, and atomic persistence back to the file.
package board

import (
	"os"
	"regexp"
	"strings"

	"github.com/kojan1/tboard/internal/parser"
	"github.com/kojan1/tboard/internal/task"
	"github.com/kojan1/tboard/internal/watch"
)

// Board wraps a parsed Document with mutation operations and undo history.
type Board struct {
	Name          string
	Path          string
	DoneColumn    string
	ArchiveColumn string

	doc  *parser.Document
	undo []string
}

const maxUndo = 100

// Load reads and parses a board file.
func Load(name, path string) (*Board, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return &Board{Name: name, Path: path, doc: parser.Parse(string(data))}, nil
}

// New builds a board around an already-parsed document (used in tests).
func New(name string, doc *parser.Document) *Board {
	return &Board{Name: name, doc: doc}
}

// Columns returns the board's columns.
func (b *Board) Columns() []*parser.Column { return b.doc.Columns }

// Serialize renders the current board to markdown.
func (b *Board) Serialize() string { return b.doc.Serialize() }

// Save atomically writes the current board to its file.
func (b *Board) Save() error {
	if b.Path == "" {
		return nil
	}
	return watch.WriteAtomic(b.Path, b.doc.Serialize())
}

func (b *Board) card(col, idx int) *task.Task {
	if col < 0 || col >= len(b.doc.Columns) {
		return nil
	}
	c := b.doc.Columns[col]
	if idx < 0 || idx >= len(c.Cards) {
		return nil
	}
	return c.Cards[idx]
}

func (b *Board) snapshot() {
	b.undo = append(b.undo, b.doc.Serialize())
	if len(b.undo) > maxUndo {
		b.undo = b.undo[len(b.undo)-maxUndo:]
	}
}

// Undo reverts the most recent mutation. Returns false if history is empty.
func (b *Board) Undo() bool {
	if len(b.undo) == 0 {
		return false
	}
	prev := b.undo[len(b.undo)-1]
	b.undo = b.undo[:len(b.undo)-1]
	b.doc = parser.Parse(prev)
	return true
}

// Reload replaces the document with freshly parsed content (external edit).
// Undo history is preserved.
func (b *Board) Reload(src string) { b.doc = parser.Parse(src) }

// ToggleDone flips a card's done state, setting or clearing its ✅ done date.
func (b *Board) ToggleDone(col, idx int) bool {
	c := b.card(col, idx)
	if c == nil {
		return false
	}
	b.snapshot()
	c.Done = !c.Done
	if c.Done {
		d := task.Today()
		c.DoneDate = &d
	} else {
		c.DoneDate = nil
	}
	return true
}

// CyclePriority advances a card's priority lowest→…→highest→none.
func (b *Board) CyclePriority(col, idx int) bool {
	c := b.card(col, idx)
	if c == nil {
		return false
	}
	b.snapshot()
	if c.Priority == task.PriorityHighest {
		c.Priority = task.PriorityNone
	} else {
		c.Priority++
	}
	return true
}

// SetDescription replaces a card's free-text body.
func (b *Board) SetDescription(col, idx int, text string) bool {
	c := b.card(col, idx)
	if c == nil {
		return false
	}
	b.snapshot()
	c.Description = text
	return true
}

// SetScheduled sets (or clears, when d is nil) a card's ⏳ scheduled date.
func (b *Board) SetScheduled(col, idx int, d *task.Date) bool {
	c := b.card(col, idx)
	if c == nil {
		return false
	}
	b.snapshot()
	c.Scheduled = d
	return true
}

// NewCard appends an open card to a column and returns its index.
func (b *Board) NewCard(col int, text string) int {
	if col < 0 || col >= len(b.doc.Columns) {
		return -1
	}
	b.snapshot()
	c := b.doc.Columns[col]
	c.Cards = append(c.Cards, &task.Task{Marker: "-", Description: text})
	return len(c.Cards) - 1
}

// Delete removes a card from its column.
func (b *Board) Delete(col, idx int) bool {
	if b.card(col, idx) == nil {
		return false
	}
	b.snapshot()
	c := b.doc.Columns[col]
	c.Cards = append(c.Cards[:idx], c.Cards[idx+1:]...)
	return true
}

// Archive moves a card to the archive column, creating it if needed.
func (b *Board) Archive(col, idx int) bool {
	c := b.card(col, idx)
	if c == nil || b.ArchiveColumn == "" {
		return false
	}
	b.snapshot()
	src := b.doc.Columns[col]
	src.Cards = append(src.Cards[:idx], src.Cards[idx+1:]...)
	dst := b.findOrCreateColumn(b.ArchiveColumn)
	dst.Cards = append(dst.Cards, c)
	return true
}

// MoveToColumn moves a card to the end of an adjacent column and returns the
// destination column index and the card's new index there.
func (b *Board) MoveToColumn(col, idx, dst int) (int, int, bool) {
	c := b.card(col, idx)
	if c == nil || dst < 0 || dst >= len(b.doc.Columns) || dst == col {
		return col, idx, false
	}
	b.snapshot()
	src := b.doc.Columns[col]
	src.Cards = append(src.Cards[:idx], src.Cards[idx+1:]...)
	d := b.doc.Columns[dst]
	d.Cards = append(d.Cards, c)
	return dst, len(d.Cards) - 1, true
}

// MoveWithin shifts a card up or down inside its column by delta and returns
// its new index.
func (b *Board) MoveWithin(col, idx, delta int) (int, bool) {
	if b.card(col, idx) == nil {
		return idx, false
	}
	c := b.doc.Columns[col]
	to := idx + delta
	if to < 0 || to >= len(c.Cards) {
		return idx, false
	}
	b.snapshot()
	c.Cards[idx], c.Cards[to] = c.Cards[to], c.Cards[idx]
	return to, true
}

const minutesPerDay = 24 * 60

// SetBlock sets (or clears, when blk is nil) a card's ⌚ time block.
func (b *Board) SetBlock(col, idx int, blk *task.TimeBlock) bool {
	c := b.card(col, idx)
	if c == nil {
		return false
	}
	b.snapshot()
	c.Block = blk
	return true
}

// NudgeBlock shifts a card's whole time block by deltaMin, staying within the
// day. No-op if the card has no block or the shift would run off either end.
func (b *Board) NudgeBlock(col, idx, deltaMin int) bool {
	c := b.card(col, idx)
	if c == nil || c.Block == nil {
		return false
	}
	start, end := c.Block.StartMin+deltaMin, c.Block.EndMin+deltaMin
	if start < 0 || end > minutesPerDay {
		return false
	}
	b.snapshot()
	c.Block.StartMin, c.Block.EndMin = start, end
	return true
}

// ResizeBlock changes a card's block end by deltaMin, keeping at least 15
// minutes and staying within the day.
func (b *Board) ResizeBlock(col, idx, deltaMin int) bool {
	c := b.card(col, idx)
	if c == nil || c.Block == nil {
		return false
	}
	end := c.Block.EndMin + deltaMin
	if end-c.Block.StartMin < 15 || end > minutesPerDay {
		return false
	}
	b.snapshot()
	c.Block.EndMin = end
	return true
}

var assigneeToken = regexp.MustCompile(`\s*@[^\s@]+`)

// SetAssignee replaces any @mentions in a card with the given name (or clears
// them when name is empty).
func (b *Board) SetAssignee(col, idx int, name string) bool {
	c := b.card(col, idx)
	if c == nil {
		return false
	}
	b.snapshot()
	desc := strings.TrimSpace(assigneeToken.ReplaceAllString(c.Description, ""))
	if name != "" {
		if desc != "" {
			desc += " "
		}
		desc += "@" + name
	}
	c.Description = desc
	return true
}

func (b *Board) findOrCreateColumn(title string) *parser.Column {
	for _, c := range b.doc.Columns {
		if c.Title == title {
			return c
		}
	}
	col := &parser.Column{Heading: "## " + title, Title: title}
	b.doc.Columns = append(b.doc.Columns, col)
	return col
}
