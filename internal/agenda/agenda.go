// Package agenda places scheduled tasks onto a single day's 24h timeline. A
// task appears on the agenda for its scheduled (⏳) date; if it also has a time
// block (⌚) it is "timed" and drawn on the timeline, otherwise it is "untimed".
package agenda

import (
	"sort"

	"github.com/kojan1/tboard/internal/board"
	"github.com/kojan1/tboard/internal/task"
)

// Entry locates a card within the boards plus its (optional) time block.
type Entry struct {
	BoardIdx  int
	BoardName string
	Col, Row  int
	Task      *task.Task
	Block     task.TimeBlock
}

// Day is the agenda for one calendar date.
type Day struct {
	Date    task.Date
	Timed   []Entry // have a ⌚ block, sorted by start then end
	Untimed []Entry // scheduled that day with no block
}

// Build collects the agenda for date across every board.
func Build(boards []*board.Board, date task.Date) Day {
	d := Day{Date: date}
	for bi, b := range boards {
		for ci, col := range b.Columns() {
			for ri, c := range col.Cards {
				if c.Scheduled == nil || !c.Scheduled.Equal(date) {
					continue
				}
				e := Entry{BoardIdx: bi, BoardName: b.Name, Col: ci, Row: ri, Task: c}
				if c.Block != nil {
					e.Block = *c.Block
					d.Timed = append(d.Timed, e)
				} else {
					d.Untimed = append(d.Untimed, e)
				}
			}
		}
	}
	sort.SliceStable(d.Timed, func(i, j int) bool {
		if d.Timed[i].Block.StartMin != d.Timed[j].Block.StartMin {
			return d.Timed[i].Block.StartMin < d.Timed[j].Block.StartMin
		}
		return d.Timed[i].Block.EndMin < d.Timed[j].Block.EndMin
	})
	return d
}
