// Package parser converts a markdown board file to a structured Document and
// back. Columns are `##` headings; cards are top-level `- [ ]` / `- [x]` task
// lines. Every other line (frontmatter, prose, blank lines, indented
// sub-bullets) is preserved verbatim so that serialization round-trips: it is
// byte-identical for already-canonical files and idempotent for any input.
package parser

import (
	"regexp"
	"strings"

	"github.com/kojan1/tboard/internal/task"
)

// Document is the parsed representation of a single board file.
type Document struct {
	Frontmatter     []string // raw lines including the `---` fences; nil if absent
	Preamble        []string // raw lines before the first column heading
	Columns         []*Column
	TrailingNewline bool // whether the source ended with a newline
}

// Column is one kanban column (a `##` heading and the cards beneath it).
type Column struct {
	Heading string // raw heading line, e.g. "## To Do"
	Title   string // heading text with the `##` and surrounding space stripped
	Lead    []string
	Cards   []*task.Task
}

var (
	columnRe = regexp.MustCompile(`^##\s+(.*\S)\s*$`)
	taskRe   = regexp.MustCompile(`^(\s*)([-*+])\s+\[([ xX])\](?: (.*))?$`)
)

// Parse reads markdown source into a Document.
func Parse(src string) *Document {
	lines, trailingNL := splitLines(src)
	doc := &Document{TrailingNewline: trailingNL}

	i := 0
	if fm, end, ok := parseFrontmatter(lines); ok {
		doc.Frontmatter = fm
		i = end
	}

	var cur *Column
	addGap := func(line string) {
		switch {
		case cur == nil:
			doc.Preamble = append(doc.Preamble, line)
		case len(cur.Cards) > 0:
			last := cur.Cards[len(cur.Cards)-1]
			last.Trailing = append(last.Trailing, line)
		default:
			cur.Lead = append(cur.Lead, line)
		}
	}

	for ; i < len(lines); i++ {
		line := lines[i]
		if m := columnRe.FindStringSubmatch(line); m != nil {
			cur = &Column{Heading: line, Title: strings.TrimSpace(m[1])}
			doc.Columns = append(doc.Columns, cur)
			continue
		}
		if t, ok := parseTask(line); ok && t.Indent == "" && cur != nil {
			cur.Cards = append(cur.Cards, t)
			continue
		}
		addGap(line)
	}
	return doc
}

// Serialize renders a Document back to markdown.
func (d *Document) Serialize() string {
	var lines []string
	lines = append(lines, d.Frontmatter...)
	lines = append(lines, d.Preamble...)
	for _, col := range d.Columns {
		lines = append(lines, col.Heading)
		lines = append(lines, col.Lead...)
		for _, c := range col.Cards {
			lines = append(lines, renderTask(c))
			lines = append(lines, c.Trailing...)
		}
	}
	out := strings.Join(lines, "\n")
	if d.TrailingNewline && len(lines) > 0 {
		out += "\n"
	}
	return out
}

// Tasks returns every card across all columns.
func (d *Document) Tasks() []*task.Task {
	var out []*task.Task
	for _, col := range d.Columns {
		out = append(out, col.Cards...)
	}
	return out
}

func splitLines(src string) (lines []string, trailingNewline bool) {
	if src == "" {
		return nil, false
	}
	trailingNewline = strings.HasSuffix(src, "\n")
	s := strings.TrimSuffix(src, "\n")
	return strings.Split(s, "\n"), trailingNewline
}

func parseFrontmatter(lines []string) (fm []string, end int, ok bool) {
	if len(lines) == 0 || lines[0] != "---" {
		return nil, 0, false
	}
	for j := 1; j < len(lines); j++ {
		if lines[j] == "---" {
			return lines[:j+1], j + 1, true
		}
	}
	return nil, 0, false
}

func parseTask(line string) (*task.Task, bool) {
	m := taskRe.FindStringSubmatch(line)
	if m == nil {
		return nil, false
	}
	t := &task.Task{
		Indent: m[1],
		Marker: m[2],
		Done:   m[3] == "x" || m[3] == "X",
	}
	t.Description = extractMetadata(m[4], t)
	return t, true
}

var (
	scheduledRe = dateRe(task.EmojiScheduled)
	dueRe       = dateRe(task.EmojiDue)
	startRe     = dateRe(task.EmojiStart)
	doneDateRe  = dateRe(task.EmojiDoneDate)
	blockRe     = regexp.MustCompile(`\s*` + regexp.QuoteMeta(task.EmojiBlock) + `\s*(\d{1,2}:\d{2}-\d{1,2}:\d{2})`)
	priorityRe  = regexp.MustCompile(`\s*(🔺|⏫|🔼|🔽|⏬)`)
)

func dateRe(emoji string) *regexp.Regexp {
	return regexp.MustCompile(`\s*` + regexp.QuoteMeta(emoji) + `\s*(\d{4}-\d{2}-\d{2})`)
}

// extractMetadata pulls trailing emoji metadata out of the raw card content,
// populates t, and returns the remaining free-text description.
func extractMetadata(content string, t *task.Task) string {
	content = extractDate(content, scheduledRe, &t.Scheduled)
	content = extractDate(content, dueRe, &t.Due)
	content = extractDate(content, startRe, &t.Start)
	content = extractDate(content, doneDateRe, &t.DoneDate)

	if m := blockRe.FindStringSubmatch(content); m != nil {
		if b, err := task.ParseTimeBlock(m[1]); err == nil {
			t.Block = &b
			content = strings.Replace(content, m[0], "", 1)
		}
	}
	if m := priorityRe.FindStringSubmatch(content); m != nil {
		if p, ok := task.PriorityFromEmoji(m[1]); ok {
			t.Priority = p
			content = strings.Replace(content, m[0], "", 1)
		}
	}
	return strings.TrimSpace(collapseSpaces(content))
}

func extractDate(content string, re *regexp.Regexp, dst **task.Date) string {
	m := re.FindStringSubmatch(content)
	if m == nil {
		return content
	}
	d, err := task.ParseDate(m[1])
	if err != nil {
		return content
	}
	*dst = &d
	return strings.Replace(content, m[0], "", 1)
}

var multiSpaceRe = regexp.MustCompile(`  +`)

func collapseSpaces(s string) string {
	return multiSpaceRe.ReplaceAllString(s, " ")
}

func renderTask(t *task.Task) string {
	status := " "
	if t.Done {
		status = "x"
	}
	prefix := t.Indent + t.Marker + " [" + status + "]"

	parts := make([]string, 0, 7)
	if t.Description != "" {
		parts = append(parts, t.Description)
	}
	if t.Scheduled != nil {
		parts = append(parts, task.EmojiScheduled+" "+t.Scheduled.String())
	}
	if t.Due != nil {
		parts = append(parts, task.EmojiDue+" "+t.Due.String())
	}
	if t.Start != nil {
		parts = append(parts, task.EmojiStart+" "+t.Start.String())
	}
	if t.DoneDate != nil {
		parts = append(parts, task.EmojiDoneDate+" "+t.DoneDate.String())
	}
	if t.Block != nil {
		parts = append(parts, task.EmojiBlock+" "+t.Block.String())
	}
	if e := t.Priority.Emoji(); e != "" {
		parts = append(parts, e)
	}

	if len(parts) == 0 {
		return prefix
	}
	return prefix + " " + strings.Join(parts, " ")
}
