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

	"github.com/kojan1/tboard/internal/agenda"
	"github.com/kojan1/tboard/internal/board"
	"github.com/kojan1/tboard/internal/planner"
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

type zone int

const (
	zoneBoard zone = iota
	zoneAgenda
)

type pendingKind int

const (
	pendNone pendingKind = iota
	pendEditText
	pendNewCard
	pendSchedule
	pendAssignee
	pendBlock
)

type pending struct {
	kind            pendingKind
	board, col, row int
}

// fileChangedMsg is emitted when a watched board changes on disk.
type fileChangedMsg string

// Options configures the initial UI state.
type Options struct {
	Planner bool // show the planner panel at startup
}

// Model is the root Bubble Tea model.
type Model struct {
	boards  []*board.Board
	bi      int
	col     int
	row     int
	mode    mode
	pending pending

	showPlanner  bool
	focusPlanner bool
	planRow      int

	zone       zone
	agendaDate task.Date
	agendaSel  *task.Task
	armed      bool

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
func New(boards []*board.Board, w *watch.Watcher, opts Options) Model {
	in := textinput.New()
	in.Prompt = "› "
	in.CharLimit = 240
	return Model{
		boards:      boards,
		input:       in,
		help:        help.New(),
		keys:        newKeyMap(),
		st:          newStyles(),
		watcher:     w,
		showPlanner: opts.Planner,
		agendaDate:  task.Today(),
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
			if m.zone == zoneAgenda {
				return m.updateAgenda(msg)
			}
			return m.updateNormal(msg)
		}
	}
	return m, nil
}

func (m Model) updateNormal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	m.status, m.statusErr = "", false
	k := m.keys

	if msg.String() == "esc" && m.focusPlanner {
		m.focusPlanner = false
		return m, nil
	}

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
	case key.Matches(msg, k.TogglePlanner):
		m.showPlanner = !m.showPlanner
		if !m.showPlanner {
			m.focusPlanner = false
		}
	case key.Matches(msg, k.FocusPlanner):
		if m.showPlanner {
			m.focusPlanner = !m.focusPlanner
			m.clampPlanner()
		}
	case key.Matches(msg, k.ToggleAgenda):
		m.zone = zoneAgenda
		m.agendaSelectFirst()
	case key.Matches(msg, k.NextBoard):
		m.bi = (m.bi + 1) % len(m.boards)
		m.col, m.row = 0, 0
	case key.Matches(msg, k.Left):
		if !m.focusPlanner {
			m.col--
			m.clamp()
		}
	case key.Matches(msg, k.Right):
		if !m.focusPlanner {
			m.col++
			m.clamp()
		}
	case key.Matches(msg, k.Up):
		if m.focusPlanner {
			m.planRow--
			m.clampPlanner()
		} else {
			m.row--
			m.clamp()
		}
	case key.Matches(msg, k.Down):
		if m.focusPlanner {
			m.planRow++
			m.clampPlanner()
		} else {
			m.row++
			m.clamp()
		}
	case key.Matches(msg, k.Toggle):
		if bi, c, r, ok := m.target(); ok && m.boards[bi].ToggleDone(c, r) {
			m.saveBoard(bi)
			m.clampPlanner()
		}
	case key.Matches(msg, k.Priority):
		if bi, c, r, ok := m.target(); ok && m.boards[bi].CyclePriority(c, r) {
			m.saveBoard(bi)
		}
	case key.Matches(msg, k.Today):
		if bi, c, r, ok := m.target(); ok {
			d := task.Today()
			if m.boards[bi].SetScheduled(c, r, &d) {
				m.saveBoard(bi)
				m.clampPlanner()
			}
		}
	case key.Matches(msg, k.Tomorrow):
		if bi, c, r, ok := m.target(); ok {
			d := task.Today().AddDays(1)
			if m.boards[bi].SetScheduled(c, r, &d) {
				m.saveBoard(bi)
				m.clampPlanner()
			}
		}
	case key.Matches(msg, k.Edit):
		if bi, c, r, ok := m.target(); ok {
			card := m.boards[bi].Columns()[c].Cards[r]
			m.beginInput(pendEditText, "edit", card.Description, bi, c, r)
		}
	case key.Matches(msg, k.New):
		if !m.focusPlanner {
			m.beginInput(pendNewCard, "new card", "", m.bi, m.col, m.row)
		}
	case key.Matches(msg, k.Schedule):
		if bi, c, r, ok := m.target(); ok {
			m.beginInput(pendSchedule, "schedule (YYYY-MM-DD, today, +3, blank=clear)", "", bi, c, r)
		}
	case key.Matches(msg, k.Assignee):
		if bi, c, r, ok := m.target(); ok {
			m.beginInput(pendAssignee, "assignee", "", bi, c, r)
		}
	case key.Matches(msg, k.Delete):
		if !m.focusPlanner && m.currentCard() != nil {
			m.mode = modeConfirmDelete
		}
	case key.Matches(msg, k.Archive):
		if !m.focusPlanner && m.active().Archive(m.col, m.row) {
			m.save()
			m.clamp()
		}
	case key.Matches(msg, k.MoveLeft):
		if !m.focusPlanner {
			if c, r, ok := m.active().MoveToColumn(m.col, m.row, m.col-1); ok {
				m.col, m.row = c, r
				m.save()
			}
		}
	case key.Matches(msg, k.MoveRight):
		if !m.focusPlanner {
			if c, r, ok := m.active().MoveToColumn(m.col, m.row, m.col+1); ok {
				m.col, m.row = c, r
				m.save()
			}
		}
	case key.Matches(msg, k.MoveUp):
		if !m.focusPlanner {
			if r, ok := m.active().MoveWithin(m.col, m.row, -1); ok {
				m.row = r
				m.save()
			}
		}
	case key.Matches(msg, k.MoveDown):
		if !m.focusPlanner {
			if r, ok := m.active().MoveWithin(m.col, m.row, 1); ok {
				m.row = r
				m.save()
			}
		}
	case key.Matches(msg, k.Undo):
		if m.active().Undo() {
			m.save()
			m.clamp()
			m.clampPlanner()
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

func (m Model) updateAgenda(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	m.status, m.statusErr = "", false
	k := m.keys
	switch {
	case key.Matches(msg, k.Quit):
		return m, tea.Quit
	case key.Matches(msg, k.Help):
		m.mode = modeHelp
	case msg.String() == "esc" || key.Matches(msg, k.ToggleAgenda):
		if m.armed {
			m.armed = false
		} else {
			m.zone = zoneBoard
		}
	case key.Matches(msg, k.PrevDay):
		if !m.armed {
			m.agendaDate = m.agendaDate.AddDays(-1)
			m.agendaSelectFirst()
		}
	case key.Matches(msg, k.NextDay):
		if !m.armed {
			m.agendaDate = m.agendaDate.AddDays(1)
			m.agendaSelectFirst()
		}
	case key.Matches(msg, k.JumpToday):
		if !m.armed {
			m.agendaDate = task.Today()
			m.agendaSelectFirst()
		}
	case key.Matches(msg, k.Up):
		if m.armed {
			m.nudgeSelected(-15)
		} else {
			m.agendaMove(-1)
		}
	case key.Matches(msg, k.Down):
		if m.armed {
			m.nudgeSelected(15)
		} else {
			m.agendaMove(1)
		}
	case key.Matches(msg, k.Grow):
		if m.armed {
			m.resizeSelected(15)
		}
	case key.Matches(msg, k.Shrink):
		if m.armed {
			m.resizeSelected(-15)
		}
	case key.Matches(msg, k.Arm):
		if _, ok := m.agendaSelectedEntry(); ok {
			m.armed = !m.armed
		}
	case key.Matches(msg, k.Toggle):
		if e, ok := m.agendaSelectedEntry(); ok && m.boards[e.BoardIdx].ToggleDone(e.Col, e.Row) {
			m.saveBoard(e.BoardIdx)
		}
	case key.Matches(msg, k.Block):
		if e, ok := m.agendaSelectedEntry(); ok {
			m.beginInput(pendBlock, "time block HH:MM-HH:MM (blank=clear)", e.Block.String(), e.BoardIdx, e.Col, e.Row)
		}
	}
	return m, nil
}

func (m *Model) agendaDay() agenda.Day { return agenda.Build(m.boards, m.agendaDate) }

// agendaSelectedEntry returns the timed entry matching the selected task.
func (m *Model) agendaSelectedEntry() (agenda.Entry, bool) {
	for _, e := range m.agendaDay().Timed {
		if e.Task == m.agendaSel {
			return e, true
		}
	}
	return agenda.Entry{}, false
}

func (m *Model) agendaSelectFirst() {
	m.armed = false
	timed := m.agendaDay().Timed
	if len(timed) > 0 {
		m.agendaSel = timed[0].Task
	} else {
		m.agendaSel = nil
	}
}

func (m *Model) agendaMove(delta int) {
	timed := m.agendaDay().Timed
	if len(timed) == 0 {
		m.agendaSel = nil
		return
	}
	idx := 0
	for i, e := range timed {
		if e.Task == m.agendaSel {
			idx = i
			break
		}
	}
	idx += delta
	if idx < 0 {
		idx = 0
	}
	if idx >= len(timed) {
		idx = len(timed) - 1
	}
	m.agendaSel = timed[idx].Task
}

func (m *Model) nudgeSelected(delta int) {
	if e, ok := m.agendaSelectedEntry(); ok && m.boards[e.BoardIdx].NudgeBlock(e.Col, e.Row, delta) {
		m.saveBoard(e.BoardIdx)
	}
}

func (m *Model) resizeSelected(delta int) {
	if e, ok := m.agendaSelectedEntry(); ok && m.boards[e.BoardIdx].ResizeBlock(e.Col, e.Row, delta) {
		m.saveBoard(e.BoardIdx)
	}
}

// target returns the board/column/row the next action should apply to, based on
// whether the planner is focused.
func (m *Model) target() (bIdx, col, row int, ok bool) {
	if m.focusPlanner {
		if e, found := m.plannerGroups().At(m.planRow); found {
			return e.BoardIdx, e.Col, e.Row, true
		}
		return 0, 0, 0, false
	}
	cols := m.active().Columns()
	if m.col < 0 || m.col >= len(cols) {
		return 0, 0, 0, false
	}
	if m.row < 0 || m.row >= len(cols[m.col].Cards) {
		return 0, 0, 0, false
	}
	return m.bi, m.col, m.row, true
}

func (m *Model) plannerGroups() planner.Groups {
	return planner.Build(m.boards, task.Today())
}

func (m *Model) beginInput(kind pendingKind, prompt, value string, bIdx, col, row int) {
	m.mode = modeInput
	m.pending = pending{kind: kind, board: bIdx, col: col, row: row}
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
	p := m.pending
	if p.board < 0 || p.board >= len(m.boards) {
		return
	}
	b := m.boards[p.board]
	switch p.kind {
	case pendEditText:
		if val != "" && b.SetDescription(p.col, p.row, val) {
			m.saveBoard(p.board)
		}
	case pendNewCard:
		if val == "" {
			return
		}
		if idx := b.NewCard(p.col, val); idx >= 0 {
			m.col, m.row = p.col, idx
			m.saveBoard(p.board)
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
		if b.SetScheduled(p.col, p.row, dp) {
			m.saveBoard(p.board)
			m.clampPlanner()
		}
	case pendAssignee:
		if b.SetAssignee(p.col, p.row, val) {
			m.saveBoard(p.board)
		}
	case pendBlock:
		if val == "" {
			if b.SetBlock(p.col, p.row, nil) {
				m.saveBoard(p.board)
				m.agendaSelectFirst()
			}
			return
		}
		blk, err := task.ParseTimeBlock(val)
		if err != nil {
			m.status, m.statusErr = "bad time block: "+val, true
			return
		}
		if b.SetBlock(p.col, p.row, &blk) {
			m.saveBoard(p.board)
			m.agendaSel = b.Columns()[p.col].Cards[p.row]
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

func (m *Model) save() { m.saveBoard(m.bi) }

func (m *Model) saveBoard(idx int) {
	if idx < 0 || idx >= len(m.boards) {
		return
	}
	if err := m.boards[idx].Save(); err != nil {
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
	m.clampPlanner()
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
		m.clampPlanner()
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

func (m *Model) clampPlanner() {
	n := m.plannerGroups().Len()
	switch {
	case n == 0:
		m.planRow = 0
	case m.planRow < 0:
		m.planRow = 0
	case m.planRow >= n:
		m.planRow = n - 1
	}
}
