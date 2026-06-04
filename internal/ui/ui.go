// Package ui implements the Bubble Tea terminal interface for the board zone.
package ui

import (
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/lipgloss"
)

type styles struct {
	title       lipgloss.Style
	tab         lipgloss.Style
	activeTab   lipgloss.Style
	column      lipgloss.Style
	activeCol   lipgloss.Style
	columnTitle lipgloss.Style
	card        lipgloss.Style
	activeCard  lipgloss.Style
	dim         lipgloss.Style
	done        lipgloss.Style
	section     lipgloss.Style
	overdue     lipgloss.Style
	armed       lipgloss.Style
	status      lipgloss.Style
	errStatus   lipgloss.Style
	modal       lipgloss.Style
}

func newStyles() styles {
	const (
		accent   = lipgloss.Color("39")  // blue
		subtle   = lipgloss.Color("240") // gray
		fg       = lipgloss.Color("252")
		red      = lipgloss.Color("203")
		selectBg = lipgloss.Color("236")
	)
	return styles{
		title:       lipgloss.NewStyle().Bold(true).Foreground(accent),
		tab:         lipgloss.NewStyle().Foreground(subtle).Padding(0, 1),
		activeTab:   lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("231")).Background(accent).Padding(0, 1),
		column:      lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(subtle).Padding(0, 1),
		activeCol:   lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(accent).Padding(0, 1),
		columnTitle: lipgloss.NewStyle().Bold(true).Foreground(fg),
		card:        lipgloss.NewStyle().Foreground(fg),
		activeCard:  lipgloss.NewStyle().Foreground(lipgloss.Color("231")).Background(selectBg).Bold(true),
		dim:         lipgloss.NewStyle().Foreground(subtle),
		done:        lipgloss.NewStyle().Foreground(subtle).Strikethrough(true),
		section:     lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39")),
		overdue:     lipgloss.NewStyle().Foreground(red),
		armed:       lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("231")).Background(red),
		status:      lipgloss.NewStyle().Foreground(subtle),
		errStatus:   lipgloss.NewStyle().Foreground(red),
		modal:       lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(accent).Padding(1, 2),
	}
}

type keyMap struct {
	Left, Right, Up, Down key.Binding
	NextBoard             key.Binding
	TogglePlanner         key.Binding
	FocusPlanner          key.Binding
	ToggleAgenda          key.Binding
	PrevDay, NextDay      key.Binding
	JumpToday             key.Binding
	Arm                   key.Binding
	Block                 key.Binding
	Grow, Shrink          key.Binding
	Toggle                key.Binding
	Edit                  key.Binding
	New                   key.Binding
	Schedule              key.Binding
	Today                 key.Binding
	Tomorrow              key.Binding
	Priority              key.Binding
	Assignee              key.Binding
	Delete                key.Binding
	Archive               key.Binding
	MoveLeft, MoveRight   key.Binding
	MoveUp, MoveDown      key.Binding
	Undo                  key.Binding
	Refresh               key.Binding
	Help                  key.Binding
	Quit                  key.Binding
}

func newKeyMap() keyMap {
	return keyMap{
		Left:          key.NewBinding(key.WithKeys("h", "left"), key.WithHelp("h/←", "prev column")),
		Right:         key.NewBinding(key.WithKeys("l", "right"), key.WithHelp("l/→", "next column")),
		Up:            key.NewBinding(key.WithKeys("k", "up"), key.WithHelp("k/↑", "up")),
		Down:          key.NewBinding(key.WithKeys("j", "down"), key.WithHelp("j/↓", "down")),
		NextBoard:     key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "next board")),
		TogglePlanner: key.NewBinding(key.WithKeys("f1"), key.WithHelp("F1", "toggle planner")),
		FocusPlanner:  key.NewBinding(key.WithKeys("v"), key.WithHelp("v", "focus planner")),
		ToggleAgenda:  key.NewBinding(key.WithKeys("f2"), key.WithHelp("F2", "agenda")),
		PrevDay:       key.NewBinding(key.WithKeys("["), key.WithHelp("[", "prev day")),
		NextDay:       key.NewBinding(key.WithKeys("]"), key.WithHelp("]", "next day")),
		JumpToday:     key.NewBinding(key.WithKeys("\\"), key.WithHelp("\\", "today")),
		Arm:           key.NewBinding(key.WithKeys("c"), key.WithHelp("c", "arm move/resize")),
		Block:         key.NewBinding(key.WithKeys("b"), key.WithHelp("b", "time block")),
		Grow:          key.NewBinding(key.WithKeys("+", "="), key.WithHelp("+", "grow block")),
		Shrink:        key.NewBinding(key.WithKeys("-", "_"), key.WithHelp("-", "shrink block")),
		Toggle:        key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "toggle done")),
		Edit:          key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "edit")),
		New:           key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "new card")),
		Schedule:      key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "schedule")),
		Today:         key.NewBinding(key.WithKeys("t"), key.WithHelp("t", "sched today")),
		Tomorrow:      key.NewBinding(key.WithKeys("m"), key.WithHelp("m", "sched tomorrow")),
		Priority:      key.NewBinding(key.WithKeys("p"), key.WithHelp("p", "cycle priority")),
		Assignee:      key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "assignee")),
		Delete:        key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "delete")),
		Archive:       key.NewBinding(key.WithKeys("X"), key.WithHelp("X", "archive")),
		MoveLeft:      key.NewBinding(key.WithKeys("H"), key.WithHelp("H", "move ← column")),
		MoveRight:     key.NewBinding(key.WithKeys("L"), key.WithHelp("L", "move → column")),
		MoveUp:        key.NewBinding(key.WithKeys("K"), key.WithHelp("K", "move up")),
		MoveDown:      key.NewBinding(key.WithKeys("J"), key.WithHelp("J", "move down")),
		Undo:          key.NewBinding(key.WithKeys("u", "ctrl+z"), key.WithHelp("u", "undo")),
		Refresh:       key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "refresh")),
		Help:          key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
		Quit:          key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
	}
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Left, k.Right, k.Up, k.Down, k.Toggle, k.New, k.FocusPlanner, k.Help, k.Quit}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Left, k.Right, k.Up, k.Down, k.NextBoard},
		{k.TogglePlanner, k.FocusPlanner, k.ToggleAgenda, k.Toggle, k.New},
		{k.Edit, k.Delete, k.Archive, k.Schedule, k.Today},
		{k.Tomorrow, k.Priority, k.Assignee, k.MoveLeft, k.MoveRight},
		{k.MoveUp, k.MoveDown, k.Undo, k.Refresh, k.Help},
		{k.PrevDay, k.NextDay, k.JumpToday, k.Arm, k.Block},
		{k.Grow, k.Shrink, k.Quit},
	}
}
