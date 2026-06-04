# tboard

A terminal kanban dashboard backed by plain markdown files — a Go/Bubble Tea
take on [tuiboard](https://github.com/NazzarenoGiannelli/tuiboard).

Your tasks live in ordinary markdown files (`## headings` are columns,
`- [ ]` / `- [x]` lines are cards) using the Obsidian Tasks emoji vocabulary.
No database, no lock-in — the files stay editable in any editor.

## Status

Working board zone. Phases 0–2 are done and tested:

- **Data core** — task model + a markdown parser whose serialization is
  **byte-identical** for canonical files and **idempotent** for any input. Every
  non-task line (frontmatter, prose, blank lines, indented sub-bullets) is
  preserved verbatim; only task lines are re-rendered from structured fields.
- **Config** — YAML config (`~/.config/tboard/config.yaml`) with `on`/`off`
  zone toggles, plus zero-config auto-discovery of `.md` task files in a folder.
- **Board TUI** — Bubble Tea kanban: bordered columns, vim navigation, multi-board
  tabs, task actions (toggle/edit/new/schedule/priority/assignee/delete/archive),
  move cards within and across columns, undo, atomic save-to-markdown, and
  fsnotify live reload when files change on disk.
- **Planner panel** — a toggleable, focusable side panel aggregating Today,
  Tomorrow, and overdue tasks across all boards (by scheduled ⏳, falling back to
  due 📅). Acting on a planner entry (toggle/schedule/priority/edit/assignee)
  mutates and saves the underlying board.
- **Agenda timeline** — a full-screen 24h timeline (`F2`) placing scheduled,
  time-blocked (⌚) tasks across all boards on a day, with day navigation, an
  "arm" mode to nudge (±15m) and resize blocks, time-block editing, and an
  Unscheduled list for that day's dateless tasks.

## Roadmap

| Phase | Deliverable |
|-------|-------------|
| 0 ✅ | Scaffold, deps, config, CLI smoke |
| 1 ✅ | Task model + lossless markdown round-trip (tested) |
| 2 ✅ | Board zone — columns, vim navigation, task actions, undo, file-watch |
| 3 ✅ | Planner — Today/Tomorrow/overdue across boards |
| 4 ✅ | Agenda — 24h timeline + time-block scheduling |
| 5 | Agents — live `~/.claude` session monitor |
| 6 | Calendar — Google / Microsoft 365 read overlay |

## Keys

| Key | Action | Key | Action |
|-----|--------|-----|--------|
| `h j k l` / arrows | move cursor | `e` | edit card text |
| `Tab`, `1`–`9` | switch board | `n` | new card |
| `Enter` | toggle done | `s` | schedule (date/`today`/`+3`) |
| `p` | cycle priority | `t` / `m` | schedule today / tomorrow |
| `a` | set assignee | `d` | delete (confirm) |
| `H` / `L` | move card ← / → column | `X` | archive |
| `J` / `K` | move card down / up | `u` · `Ctrl-Z` | undo |
| `F1` | toggle planner panel | `v` | focus / unfocus planner |
| `r` | refresh from disk | `?` | help · `q` quit |

When the planner is focused (`v`), `j/k` move within it and task actions
(`Enter`, `t`/`m`/`s`, `p`, `e`, `a`) apply to the highlighted entry's board;
`Esc` returns focus to the board.

### Agenda (`F2`)

| Key | Action | Key | Action |
|-----|--------|-----|--------|
| `[` / `]` | previous / next day | `\` | jump to today |
| `j` / `k` | select event | `c` | arm move/resize |
| `b` | edit time block | `Enter` | toggle done |
| `j` / `k` *(armed)* | nudge block ±15m | `+` / `-` *(armed)* | resize ±15m |

`Esc` (or `c` while armed) disarms; `Esc`/`F2` leaves the agenda.

## Markdown format

```markdown
## To Do
- [ ] Task text @assignee #tag ⏳ 2026-06-04 📅 2026-06-10 🛫 2026-06-01 ⌚ 09:00-10:30 🔺
```

| Token | Meaning |
|-------|---------|
| `@name` | assignee |
| `#tag` | hashtag |
| `⏳ YYYY-MM-DD` | scheduled |
| `📅 YYYY-MM-DD` | due |
| `🛫 YYYY-MM-DD` | start |
| `✅ YYYY-MM-DD` | done date |
| `⌚ HH:MM-HH:MM` | time block (tboard-specific) |
| `🔺 ⏫ 🔼 🔽 ⏬` | priority (highest → lowest) |

## Build & run

Requires **Go 1.26**. The Makefile auto-selects the `go1.26.0` SDK wrapper when
the default `go` is older.

```bash
make run          # launch the TUI against ./examples
make build        # build the ./tboard binary
make test         # run all tests
make check        # fmt + vet + test
make help         # list all targets
```

Or directly:

```bash
go run ./cmd/tboard --dir ./examples     # auto-discover .md boards in a folder
go run ./cmd/tboard --config ~/.config/tboard/config.yaml
```

## Layout

```
cmd/tboard/      entry point + CLI flags
internal/
  task/          task model, dates, priorities, time blocks
  parser/        markdown ⇄ Document (lossless round-trip)
  config/        YAML config + auto-discovery
  board/         board store (phase 2)
  watch/         fsnotify file-watching (phase 2)
  agents/        ~/.claude session reader (phase 5)
  calendar/      Google / MS365 overlay (phase 6)
  ui/            Bubble Tea models (phase 2+)
```
