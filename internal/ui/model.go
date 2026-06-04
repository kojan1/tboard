package ui

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/kojan1/tboard/internal/board"
	"github.com/kojan1/tboard/internal/task"
	"github.com/kojan1/tboard/internal/watch"
)

type mode int

const (
	modeNormal mode = iota
	modeInput
	modeConfirmDelete
	modeHelp
)

type pendingKind int

const (
	pendNone pendingKind = iota
	pendEditText
	pendNewCard
	pendSchedule
	pendAssignee
)

type pending struct {
	kind     pendingKind
	col, row int
}

// fileChangedMsg is emitted when a watched board changes on disk.
type fileChangedMsg string

// Model is the root Bubble Tea model for the board zone.
type Model struct {
	boards  []*board.Board
	bi      int
	col     int
	row     int
	mode    mode
	pending pending

	width, height int
	input         textinput.Model
	help          help.Model
	keys          keyMap
	st            styles

	status    string
	statusErr bool
	watcher   *watch.Watcher
}

// New builds the root model over the given boards.
func New(boards []*board.Board, w *watch.Watcher) Model {
	in := textinput.New()
	in.Prompt = "› "
	in.CharLimit = 240
	return Model{
		boards:  boards,
		input:   in,
		help:    help.New(),
		keys:    newKeyMap(),
		st:      newStyles(),
		watcher: w,
	}
}

func (m Model) Init() tea.Cmd { return m.listen() }

func (m Model) listen() tea.Cmd {
	if m.watcher == nil {
		return nil
	}
	w := m.watcher
	return func() tea.Msg {
		path, ok := <-w.Events()
		if !ok {
			return nil
		}
		return fileChangedMsg(path)
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.help.Width = msg.Width
		return m, nil
	case fileChangedMsg:
		m.handleFileChange(string(msg))
		return m, m.listen()
	case tea.KeyMsg:
		switch m.mode {
		case modeInput:
			return m.updateInput(msg)
		case modeConfirmDelete:
			return m.updateConfirm(msg)
		case modeHelp:
			m.mode = modeNormal
			return m, nil
		default:
			return m.updateNormal(msg)
		}
	}
	return m, nil
}

func (m Model) updateNormal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	m.status, m.statusErr = "", false
	k := m.keys

	if n, err := strconv.Atoi(msg.String()); err == nil && n >= 1 && n <= 9 {
		if n-1 < len(m.boards) {
			m.bi = n - 1
			m.col, m.row = 0, 0
		}
		return m, nil
	}

	switch {
	case key.Matches(msg, k.Quit):
		return m, tea.Quit
	case key.Matches(msg, k.Help):
		m.mode = modeHelp
	case key.Matches(msg, k.NextBoard):
		m.bi = (m.bi + 1) % len(m.boards)
		m.col, m.row = 0, 0
	case key.Matches(msg, k.Left):
		m.col--
		m.clamp()
	case key.Matches(msg, k.Right):
		m.col++
		m.clamp()
	case key.Matches(msg, k.Up):
		m.row--
		m.clamp()
	case key.Matches(msg, k.Down):
		m.row++
		m.clamp()
	case key.Matches(msg, k.Toggle):
		if m.active().ToggleDone(m.col, m.row) {
			m.save()
		}
	case key.Matches(msg, k.Priority):
		if m.active().CyclePriority(m.col, m.row) {
			m.save()
		}
	case key.Matches(msg, k.Today):
		d := task.Today()
		if m.active().SetScheduled(m.col, m.row, &d) {
			m.save()
		}
	case key.Matches(msg, k.Tomorrow):
		d := task.Today().AddDays(1)
		if m.active().SetScheduled(m.col, m.row, &d) {
			m.save()
		}
	case key.Matches(msg, k.Edit):
		if c := m.currentCard(); c != nil {
			m.beginInput(pendEditText, "edit", c.Description)
		}
	case key.Matches(msg, k.New):
		m.beginInput(pendNewCard, "new card", "")
	case key.Matches(msg, k.Schedule):
		m.beginInput(pendSchedule, "schedule (YYYY-MM-DD, today, +3, blank=clear)", "")
	case key.Matches(msg, k.Assignee):
		m.beginInput(pendAssignee, "assignee", "")
	case key.Matches(msg, k.Delete):
		if m.currentCard() != nil {
			m.mode = modeConfirmDelete
		}
	case key.Matches(msg, k.Archive):
		if m.active().Archive(m.col, m.row) {
			m.save()
			m.clamp()
		}
	case key.Matches(msg, k.MoveLeft):
		if c, r, ok := m.active().MoveToColumn(m.col, m.row, m.col-1); ok {
			m.col, m.row = c, r
			m.save()
		}
	case key.Matches(msg, k.MoveRight):
		if c, r, ok := m.active().MoveToColumn(m.col, m.row, m.col+1); ok {
			m.col, m.row = c, r
			m.save()
		}
	case key.Matches(msg, k.MoveUp):
		if r, ok := m.active().MoveWithin(m.col, m.row, -1); ok {
			m.row = r
			m.save()
		}
	case key.Matches(msg, k.MoveDown):
		if r, ok := m.active().MoveWithin(m.col, m.row, 1); ok {
			m.row = r
			m.save()
		}
	case key.Matches(msg, k.Undo):
		if m.active().Undo() {
			m.save()
			m.clamp()
			m.status = "undo"
		}
	case key.Matches(msg, k.Refresh):
		m.refreshAll()
		m.status = "refreshed"
	}
	return m, nil
}

func (m Model) updateInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.endInput()
		return m, nil
	case "enter":
		m.applyInput()
		m.endInput()
		return m, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m Model) updateConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "y" || msg.String() == "Y" {
		if m.active().Delete(m.col, m.row) {
			m.save()
			m.clamp()
		}
	}
	m.mode = modeNormal
	return m, nil
}

func (m *Model) beginInput(kind pendingKind, prompt, value string) {
	m.mode = modeInput
	m.pending = pending{kind: kind, col: m.col, row: m.row}
	m.input.Placeholder = prompt
	m.input.SetValue(value)
	m.input.CursorEnd()
	m.input.Focus()
}

func (m *Model) endInput() {
	m.mode = modeNormal
	m.input.Blur()
	m.input.SetValue("")
}

func (m *Model) applyInput() {
	val := strings.TrimSpace(m.input.Value())
	b := m.active()
	switch m.pending.kind {
	case pendEditText:
		if val != "" && b.SetDescription(m.pending.col, m.pending.row, val) {
			m.save()
		}
	case pendNewCard:
		if val == "" {
			return
		}
		if idx := b.NewCard(m.pending.col, val); idx >= 0 {
			m.col, m.row = m.pending.col, idx
			m.save()
		}
	case pendSchedule:
		d, clear, err := parseDateInput(val)
		if err != nil {
			m.status, m.statusErr = "bad date: "+val, true
			return
		}
		var dp *task.Date
		if !clear {
			dp = &d
		}
		if b.SetScheduled(m.pending.col, m.pending.row, dp) {
			m.save()
		}
	case pendAssignee:
		if b.SetAssignee(m.pending.col, m.pending.row, val) {
			m.save()
		}
	}
}

func parseDateInput(s string) (task.Date, bool, error) {
	s = strings.TrimSpace(strings.ToLower(s))
	switch {
	case s == "":
		return task.Date{}, true, nil
	case s == "today":
		return task.Today(), false, nil
	case s == "tomorrow":
		return task.Today().AddDays(1), false, nil
	case strings.HasPrefix(s, "+") || strings.HasPrefix(s, "-"):
		n, err := strconv.Atoi(s)
		if err != nil {
			return task.Date{}, false, err
		}
		return task.Today().AddDays(n), false, nil
	default:
		d, err := task.ParseDate(s)
		return d, false, err
	}
}

func (m *Model) save() {
	if err := m.active().Save(); err != nil {
		m.status, m.statusErr = "save failed: "+err.Error(), true
	}
}

func (m *Model) refreshAll() {
	for _, b := range m.boards {
		data, err := os.ReadFile(b.Path)
		if err != nil {
			continue
		}
		b.Reload(string(data))
	}
	m.clamp()
}

func (m *Model) handleFileChange(path string) {
	for _, b := range m.boards {
		if !sameFile(b.Path, path) {
			continue
		}
		data, err := os.ReadFile(b.Path)
		if err != nil {
			return
		}
		if string(data) == b.Serialize() {
			return // our own atomic write
		}
		b.Reload(string(data))
		m.clamp()
		m.status = "reloaded " + b.Name
		return
	}
}

func sameFile(a, b string) bool {
	aa, err1 := filepath.Abs(a)
	bb, err2 := filepath.Abs(b)
	return err1 == nil && err2 == nil && aa == bb
}

func (m *Model) active() *board.Board { return m.boards[m.bi] }

func (m *Model) currentCard() *task.Task {
	cols := m.active().Columns()
	if m.col < 0 || m.col >= len(cols) {
		return nil
	}
	cards := cols[m.col].Cards
	if m.row < 0 || m.row >= len(cards) {
		return nil
	}
	return cards[m.row]
}

func (m *Model) clamp() {
	cols := m.active().Columns()
	if len(cols) == 0 {
		m.col, m.row = 0, 0
		return
	}
	if m.col < 0 {
		m.col = 0
	}
	if m.col >= len(cols) {
		m.col = len(cols) - 1
	}
	n := len(cols[m.col].Cards)
	switch {
	case n == 0:
		m.row = 0
	case m.row < 0:
		m.row = 0
	case m.row >= n:
		m.row = n - 1
	}
}
