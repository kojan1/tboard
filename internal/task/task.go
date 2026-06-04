// Package task defines the in-memory model for a kanban task and its
// Obsidian-Tasks-compatible metadata (priority, dates, time blocks).
package task

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

type Priority int

const (
	PriorityNone Priority = iota
	PriorityLowest
	PriorityLow
	PriorityMedium
	PriorityHigh
	PriorityHighest
)

// Metadata emoji vocabulary (Obsidian Tasks plugin, plus the tuiboard-specific
// ⌚ time block). Exported ones are referenced by the parser.
const (
	emojiHighest = "🔺"
	emojiHigh    = "⏫"
	emojiMedium  = "🔼"
	emojiLow     = "🔽"
	emojiLowest  = "⏬"

	EmojiScheduled = "⏳"
	EmojiDue       = "📅"
	EmojiStart     = "🛫"
	EmojiDoneDate  = "✅"
	EmojiBlock     = "⌚"
)

func (p Priority) Emoji() string {
	switch p {
	case PriorityHighest:
		return emojiHighest
	case PriorityHigh:
		return emojiHigh
	case PriorityMedium:
		return emojiMedium
	case PriorityLow:
		return emojiLow
	case PriorityLowest:
		return emojiLowest
	default:
		return ""
	}
}

func (p Priority) String() string {
	switch p {
	case PriorityHighest:
		return "highest"
	case PriorityHigh:
		return "high"
	case PriorityMedium:
		return "medium"
	case PriorityLow:
		return "low"
	case PriorityLowest:
		return "lowest"
	default:
		return "none"
	}
}

// PriorityFromEmoji maps a single priority emoji to its level.
func PriorityFromEmoji(s string) (Priority, bool) {
	switch s {
	case emojiHighest:
		return PriorityHighest, true
	case emojiHigh:
		return PriorityHigh, true
	case emojiMedium:
		return PriorityMedium, true
	case emojiLow:
		return PriorityLow, true
	case emojiLowest:
		return PriorityLowest, true
	default:
		return PriorityNone, false
	}
}

const dateLayout = "2006-01-02"

// Date is a calendar date with no time-of-day component.
type Date struct {
	time.Time
}

func ParseDate(s string) (Date, error) {
	t, err := time.Parse(dateLayout, strings.TrimSpace(s))
	if err != nil {
		return Date{}, err
	}
	return Date{t}, nil
}

func (d Date) String() string { return d.Format(dateLayout) }

// NewDate builds a Date in local time.
func NewDate(y int, m time.Month, d int) Date {
	return Date{time.Date(y, m, d, 0, 0, 0, 0, time.Local)}
}

// Today returns the current local date (midnight).
func Today() Date {
	n := time.Now()
	return NewDate(n.Year(), n.Month(), n.Day())
}

// AddDays returns a Date shifted by n days.
func (d Date) AddDays(n int) Date {
	return Date{d.Time.AddDate(0, 0, n)}
}

// Equal reports whether two dates fall on the same calendar day.
func (d Date) Equal(o Date) bool {
	return d.Year() == o.Year() && d.Month() == o.Month() && d.Day() == o.Day()
}

// TimeBlock is a tuiboard-specific within-day span, stored as minutes since
// midnight so the agenda timeline can place it directly.
type TimeBlock struct {
	StartMin int
	EndMin   int
}

func (b TimeBlock) String() string {
	return fmt.Sprintf("%02d:%02d-%02d:%02d", b.StartMin/60, b.StartMin%60, b.EndMin/60, b.EndMin%60)
}

var timeBlockRe = regexp.MustCompile(`^(\d{1,2}):(\d{2})-(\d{1,2}):(\d{2})$`)

func ParseTimeBlock(s string) (TimeBlock, error) {
	m := timeBlockRe.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return TimeBlock{}, fmt.Errorf("invalid time block %q", s)
	}
	sh, sm := atoi(m[1]), atoi(m[2])
	eh, em := atoi(m[3]), atoi(m[4])
	if sh > 23 || eh > 24 || sm > 59 || em > 59 {
		return TimeBlock{}, fmt.Errorf("time block out of range %q", s)
	}
	return TimeBlock{StartMin: sh*60 + sm, EndMin: eh*60 + em}, nil
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		n = n*10 + int(c-'0')
	}
	return n
}

// Task is one kanban card. Description holds the free-text body including any
// inline #tags and @assignees; the structured fields below are extracted from
// (and re-serialized as) the trailing emoji metadata.
type Task struct {
	Done        bool
	Description string

	Priority  Priority
	Start     *Date // 🛫
	Scheduled *Date // ⏳
	Due       *Date // 📅
	DoneDate  *Date // ✅
	Block     *TimeBlock

	// Marker is the list bullet used in the source ("-", "*", or "+"),
	// preserved so serialization matches the original file.
	Marker string
	// Indent is the leading whitespace of the bullet line.
	Indent string
	// Trailing holds raw lines that followed this task in the source
	// (blank lines, indented notes, sub-bullets) preserved verbatim.
	Trailing []string
}

var (
	tagRe      = regexp.MustCompile(`(^|\s)#([^\s#]+)`)
	assigneeRe = regexp.MustCompile(`(^|\s)@([^\s@]+)`)
)

// Tags returns the #hashtags found in the description, without the leading '#'.
func (t Task) Tags() []string {
	return scan(tagRe, t.Description)
}

// Assignees returns the @mentions found in the description, without the '@'.
func (t Task) Assignees() []string {
	return scan(assigneeRe, t.Description)
}

func scan(re *regexp.Regexp, s string) []string {
	ms := re.FindAllStringSubmatch(s, -1)
	if len(ms) == 0 {
		return nil
	}
	out := make([]string, 0, len(ms))
	for _, m := range ms {
		out = append(out, m[2])
	}
	return out
}
