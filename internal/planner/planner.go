// Package planner aggregates scheduled tasks across all boards into Today and
// Tomorrow groups for the planner panel. A task's planner date is its scheduled
// (⏳) date, falling back to its due (📅) date; done tasks are excluded.
package planner

import (
	"sort"

	"github.com/kojan1/tboard/internal/board"
	"github.com/kojan1/tboard/internal/task"
)

// Entry locates a card within the boards plus its planner date.
type Entry struct {
	BoardIdx  int
	BoardName string
	Col, Row  int
	Task      *task.Task
	Date      task.Date
	Overdue   bool
}

// Groups holds the planner entries split into Today (including overdue) and
// Tomorrow buckets.
type Groups struct {
	Today    []Entry
	Tomorrow []Entry
}

// Len is the total number of entries across both buckets.
func (g Groups) Len() int { return len(g.Today) + len(g.Tomorrow) }

// Flat returns Today entries followed by Tomorrow entries, matching the order
// the planner panel renders and navigates them.
func (g Groups) Flat() []Entry {
	out := make([]Entry, 0, g.Len())
	out = append(out, g.Today...)
	out = append(out, g.Tomorrow...)
	return out
}

// At returns the nth flattened entry.
func (g Groups) At(n int) (Entry, bool) {
	if n < 0 || n >= g.Len() {
		return Entry{}, false
	}
	if n < len(g.Today) {
		return g.Today[n], true
	}
	return g.Tomorrow[n-len(g.Today)], true
}

func plannerDate(t *task.Task) (task.Date, bool) {
	switch {
	case t.Scheduled != nil:
		return *t.Scheduled, true
	case t.Due != nil:
		return *t.Due, true
	default:
		return task.Date{}, false
	}
}

// Build collects Today/Tomorrow/overdue tasks from every board relative to the
// given date.
func Build(boards []*board.Board, today task.Date) Groups {
	tomorrow := today.AddDays(1)
	var g Groups
	for bi, b := range boards {
		for ci, col := range b.Columns() {
			for ri, c := range col.Cards {
				if c.Done {
					continue
				}
				d, ok := plannerDate(c)
				if !ok {
					continue
				}
				e := Entry{BoardIdx: bi, BoardName: b.Name, Col: ci, Row: ri, Task: c, Date: d}
				switch {
				case d.Time.Before(today.Time):
					e.Overdue = true
					g.Today = append(g.Today, e)
				case d.Equal(today):
					g.Today = append(g.Today, e)
				case d.Equal(tomorrow):
					g.Tomorrow = append(g.Tomorrow, e)
				}
			}
		}
	}
	sortEntries(g.Today)
	sortEntries(g.Tomorrow)
	return g
}

func sortEntries(es []Entry) {
	sort.SliceStable(es, func(i, j int) bool {
		if es[i].Overdue != es[j].Overdue {
			return es[i].Overdue
		}
		if !es[i].Date.Equal(es[j].Date) {
			return es[i].Date.Time.Before(es[j].Date.Time)
		}
		if es[i].Task.Priority != es[j].Task.Priority {
			return es[i].Task.Priority > es[j].Task.Priority
		}
		return es[i].BoardName < es[j].BoardName
	})
}
