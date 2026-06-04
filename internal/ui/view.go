package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/kojan1/tboard/internal/agenda"
	"github.com/kojan1/tboard/internal/parser"
	"github.com/kojan1/tboard/internal/planner"
	"github.com/kojan1/tboard/internal/task"
)

// View renders the full terminal frame.
func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return "loading…"
	}
	if m.mode == modeHelp {
		return m.helpView()
	}
	header := m.headerView()
	footer := m.footerView()
	bodyH := m.height - lipgloss.Height(header) - lipgloss.Height(footer)
	if bodyH < 3 {
		bodyH = 3
	}
	var body string
	if m.zone == zoneAgenda {
		body = m.agendaView(m.width, bodyH)
	} else {
		body = m.bodyView(bodyH)
	}
	return lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
}

func (m Model) headerView() string {
	var tabs []string
	for i, b := range m.boards {
		label := fmt.Sprintf("%d %s", i+1, b.Name)
		if i == m.bi {
			tabs = append(tabs, m.st.activeTab.Render(label))
		} else {
			tabs = append(tabs, m.st.tab.Render(label))
		}
	}
	left := m.st.title.Render("tboard")
	row := lipgloss.JoinHorizontal(lipgloss.Bottom, left, "  ", strings.Join(tabs, " "))
	if m.showPlanner && m.zone == zoneBoard {
		ind := " planner"
		if m.focusPlanner {
			row = lipgloss.JoinHorizontal(lipgloss.Bottom, row, "  ", m.st.activeTab.Render(ind))
		} else {
			row = lipgloss.JoinHorizontal(lipgloss.Bottom, row, "  ", m.st.tab.Render(ind))
		}
	}
	if m.zone == zoneAgenda {
		row = lipgloss.JoinHorizontal(lipgloss.Bottom, row, "  ", m.st.activeTab.Render(" agenda"))
	}
	return row + "\n"
}

func (m Model) footerView() string {
	switch m.mode {
	case modeInput:
		label := m.st.title.Render(m.input.Placeholder)
		return label + "\n" + m.input.View()
	case modeConfirmDelete:
		return m.st.errStatus.Render("delete this card? ") + m.st.dim.Render("(y/n)")
	}
	help := m.help.ShortHelpView(m.keys.ShortHelp())
	if m.status != "" {
		style := m.st.status
		if m.statusErr {
			style = m.st.errStatus
		}
		return style.Render(m.status) + "\n" + help
	}
	return help
}

func (m Model) bodyView(height int) string {
	if !m.showPlanner || m.width < 60 {
		return m.boardView(m.width, height)
	}
	pw := m.width / 3
	if pw < 26 {
		pw = 26
	}
	if pw > 44 {
		pw = 44
	}
	board := m.boardView(m.width-pw, height)
	panel := m.plannerView(pw, height)
	return lipgloss.JoinHorizontal(lipgloss.Top, board, panel)
}

func (m Model) boardView(width, height int) string {
	cols := m.active().Columns()
	if len(cols) == 0 {
		return m.st.dim.Render("(empty board — press n to add a card)")
	}
	n := len(cols)
	perCol := width / n
	inner := perCol - 4 // borders (2) + horizontal padding (2)
	if inner < 14 {
		inner = 14
	}
	innerH := height - 2
	if innerH < 2 {
		innerH = 2
	}

	boxes := make([]string, 0, n)
	for ci, c := range cols {
		boxes = append(boxes, m.columnView(ci, c, inner, innerH))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, boxes...)
}

func (m Model) columnView(ci int, col *parser.Column, inner, innerH int) string {
	open := 0
	for _, c := range col.Cards {
		if !c.Done {
			open++
		}
	}
	title := truncate(fmt.Sprintf("%s (%d)", col.Title, open), inner)

	capacity := innerH - 1
	if capacity < 1 {
		capacity = 1
	}
	start := 0
	// Only follow the cursor when the board (not the planner) is focused.
	if !m.focusPlanner && ci == m.col && m.row >= capacity {
		start = m.row - capacity + 1
	}
	end := min(start+capacity, len(col.Cards))

	lines := make([]string, 0, capacity+1)
	lines = append(lines, m.st.columnTitle.Render(title))
	for i := start; i < end; i++ {
		active := !m.focusPlanner && ci == m.col && i == m.row
		lines = append(lines, m.cardLine(col.Cards[i], inner, active))
	}
	if hidden := len(col.Cards) - end; hidden > 0 {
		lines[len(lines)-1] = m.st.dim.Render(truncate(fmt.Sprintf("  +%d more ↓", hidden), inner))
	}

	style := m.st.column
	if !m.focusPlanner && ci == m.col {
		style = m.st.activeCol
	}
	return style.Width(inner).Height(innerH).Render(strings.Join(lines, "\n"))
}

func (m Model) cardLine(c *task.Task, width int, active bool) string {
	box := "[ ]"
	if c.Done {
		box = "[x]"
	}
	desc := c.Description
	if desc == "" {
		desc = "(empty)"
	}

	var meta []string
	if c.Scheduled != nil {
		meta = append(meta, "⏳"+c.Scheduled.Format("01-02"))
	}
	if c.Due != nil {
		meta = append(meta, "📅"+c.Due.Format("01-02"))
	}
	if c.Block != nil {
		meta = append(meta, "⌚"+c.Block.String())
	}
	if e := c.Priority.Emoji(); e != "" {
		meta = append(meta, e)
	}
	metaStr := ""
	if len(meta) > 0 {
		metaStr = " " + strings.Join(meta, " ")
	}

	content := truncate(box+" "+desc, width-lipgloss.Width(metaStr)) + metaStr
	content = padRight(content, width)

	switch {
	case active:
		return m.st.activeCard.Render(content)
	case c.Done:
		return m.st.done.Render(content)
	default:
		return m.st.card.Render(content)
	}
}

func (m Model) plannerView(width, height int) string {
	g := m.plannerGroups()
	inner := width - 4
	if inner < 12 {
		inner = 12
	}
	innerH := height - 2
	if innerH < 2 {
		innerH = 2
	}

	lines := []string{m.st.columnTitle.Render(truncate("Planner", inner))}
	idx := 0
	section := func(name string, entries []planner.Entry) {
		lines = append(lines, m.st.section.Render(truncate(fmt.Sprintf("%s (%d)", name, len(entries)), inner)))
		if len(entries) == 0 {
			lines = append(lines, m.st.dim.Render("  —"))
		}
		for _, e := range entries {
			active := m.focusPlanner && idx == m.planRow
			lines = append(lines, m.plannerLine(e, inner, active))
			idx++
		}
	}
	section("Today", g.Today)
	section("Tomorrow", g.Tomorrow)

	style := m.st.column
	if m.focusPlanner {
		style = m.st.activeCol
	}
	return style.Width(inner).Height(innerH).Render(strings.Join(lines, "\n"))
}

func (m Model) plannerLine(e planner.Entry, width int, active bool) string {
	desc := e.Task.Description
	if desc == "" {
		desc = "(empty)"
	}
	if e.Overdue {
		desc = "! " + desc
	}
	suffix := m.st.dim.Render(" ·" + e.BoardName)
	if p := e.Task.Priority.Emoji(); p != "" {
		suffix = " " + p + suffix
	}

	content := truncate("[ ] "+desc, width-lipgloss.Width(suffix)) + suffix
	content = padRight(content, width)

	switch {
	case active:
		return m.st.activeCard.Render(content)
	case e.Overdue:
		return m.st.overdue.Render(content)
	default:
		return m.st.card.Render(content)
	}
}

const agendaSlotMin = 15

func (m Model) agendaView(width, height int) string {
	day := m.agendaDay()
	inner := width - 4
	if inner < 24 {
		inner = 24
	}
	innerH := height - 2
	if innerH < 6 {
		innerH = 6
	}

	titleText := "Agenda — " + day.Date.Format("Mon 2006-01-02")
	if day.Date.Equal(task.Today()) {
		titleText += " (today)"
	}
	hint := "[ prev  ] next  \\ today  j/k select  c arm  b block"
	if m.armed {
		hint = "ARMED — j/k move ±15  +/- resize  c/esc done"
	}

	lines := []string{
		m.st.columnTitle.Render(truncate(titleText, inner)),
		m.armedOrDim(truncate(hint, inner)),
	}

	untimedLines := 0
	if len(day.Untimed) > 0 {
		untimedLines = min(len(day.Untimed)+1, 5)
	}
	visible := innerH - len(lines) - untimedLines
	if visible < 4 {
		visible = 4
	}
	lines = append(lines, m.timelineRows(day, inner, visible)...)

	if len(day.Untimed) > 0 {
		lines = append(lines, m.st.section.Render(truncate(fmt.Sprintf("Unscheduled (%d)", len(day.Untimed)), inner)))
		for i, e := range day.Untimed {
			if i >= 4 {
				break
			}
			lines = append(lines, m.st.card.Render(truncate("· "+e.Task.Description, inner)))
		}
	}

	return m.st.column.Width(inner).Height(innerH).Render(strings.Join(lines, "\n"))
}

func (m Model) timelineRows(day agenda.Day, inner, visible int) []string {
	const total = 24 * 60 / agendaSlotMin
	start := 8 * 60 / agendaSlotMin // default window opens at 08:00
	if e, ok := m.agendaSelectedEntry(); ok {
		s := e.Block.StartMin / agendaSlotMin
		if s < start {
			start = s
		}
		if s > start+visible-1 {
			start = s - visible + 1
		}
	} else if len(day.Timed) > 0 {
		start = day.Timed[0].Block.StartMin / agendaSlotMin
	}
	if start > total-visible {
		start = total - visible
	}
	if start < 0 {
		start = 0
	}

	rows := make([]string, 0, visible)
	for r := 0; r < visible; r++ {
		slot := start + r
		minute := slot * agendaSlotMin
		label := fmt.Sprintf("%02d:%02d", minute/60, minute%60)

		cover, isStart := coveringEntry(day.Timed, slot)
		bar, body := " ", ""
		if cover != nil {
			bar = "█"
			if isStart {
				body = " " + cover.Block.String() + " " + cover.Task.Description
				if cover.BoardName != "" && len(m.boards) > 1 {
					body += " ·" + cover.BoardName
				}
			}
		}
		line := padRight(truncate(label+" "+bar+body, inner), inner)

		switch {
		case cover != nil && cover.Task == m.agendaSel && m.armed:
			rows = append(rows, m.st.armed.Render(line))
		case cover != nil && cover.Task == m.agendaSel:
			rows = append(rows, m.st.activeCard.Render(line))
		case cover != nil && cover.Task.Done:
			rows = append(rows, m.st.done.Render(line))
		case cover != nil:
			rows = append(rows, m.st.card.Render(line))
		case minute%60 == 0:
			rows = append(rows, m.st.dim.Render(line))
		default:
			rows = append(rows, m.st.dim.Render(padRight("     "+bar+body, inner)))
		}
	}
	return rows
}

func coveringEntry(timed []agenda.Entry, slot int) (*agenda.Entry, bool) {
	for i := range timed {
		e := &timed[i]
		s := e.Block.StartMin / agendaSlotMin
		end := (e.Block.EndMin + agendaSlotMin - 1) / agendaSlotMin // ceil
		if slot >= s && slot < end {
			return e, slot == s
		}
	}
	return nil, false
}

func (m Model) armedOrDim(s string) string {
	if m.armed {
		return m.st.overdue.Render(s)
	}
	return m.st.dim.Render(s)
}

func (m Model) helpView() string {
	title := m.st.title.Render("tboard — keys")
	body := m.help.FullHelpView(m.keys.FullHelp())
	hint := m.st.dim.Render("press any key to close")
	content := lipgloss.JoinVertical(lipgloss.Left, title, "", body, "", hint)
	return m.st.modal.Render(content)
}

func truncate(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= w {
		return s
	}
	if w == 1 {
		return "…"
	}
	out := make([]rune, 0, w)
	width := 0
	for _, r := range s {
		rw := lipgloss.Width(string(r))
		if width+rw > w-1 {
			break
		}
		out = append(out, r)
		width += rw
	}
	return string(out) + "…"
}

func padRight(s string, w int) string {
	if gap := w - lipgloss.Width(s); gap > 0 {
		return s + strings.Repeat(" ", gap)
	}
	return s
}
