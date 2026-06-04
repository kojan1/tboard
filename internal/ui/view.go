package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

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
	body := m.bodyView(bodyH)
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
	if m.showPlanner {
		ind := " planner"
		if m.focusPlanner {
			row = lipgloss.JoinHorizontal(lipgloss.Bottom, row, "  ", m.st.activeTab.Render(ind))
		} else {
			row = lipgloss.JoinHorizontal(lipgloss.Bottom, row, "  ", m.st.tab.Render(ind))
		}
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
