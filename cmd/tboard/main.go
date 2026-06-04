// Command tboard is a terminal kanban dashboard backed by plain markdown files.
package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mattn/go-isatty"

	"github.com/kojan1/tboard/internal/board"
	"github.com/kojan1/tboard/internal/config"
	"github.com/kojan1/tboard/internal/parser"
	"github.com/kojan1/tboard/internal/ui"
	"github.com/kojan1/tboard/internal/watch"
)

func main() {
	cfgPath := flag.String("config", "", "path to config.yaml (default: ~/.config/tboard/config.yaml, then auto-discover)")
	dir := flag.String("dir", ".", "directory to auto-discover board files in when no config exists")
	view := flag.String("view", "board", "initial view: board (more zones coming)")
	flag.Parse()

	cfg, source, err := loadConfig(*cfgPath, *dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "tboard:", err)
		os.Exit(1)
	}
	if len(cfg.Boards) == 0 {
		fmt.Fprintln(os.Stderr, "tboard: no boards found. Create ~/.config/tboard/config.yaml or run in a folder with .md task files.")
		os.Exit(1)
	}

	if !isatty.IsTerminal(os.Stdout.Fd()) {
		printSummary(cfg, source, *view)
		return
	}
	if err := run(cfg); err != nil {
		fmt.Fprintln(os.Stderr, "tboard:", err)
		os.Exit(1)
	}
}

func run(cfg config.Config) error {
	boards := make([]*board.Board, 0, len(cfg.Boards))
	paths := make([]string, 0, len(cfg.Boards))
	for _, bc := range cfg.Boards {
		b, err := board.Load(bc.Name, bc.Path)
		if err != nil {
			return fmt.Errorf("load %s: %w", bc.Path, err)
		}
		b.DoneColumn = cfg.DoneColumn
		b.ArchiveColumn = cfg.ArchiveColumn
		boards = append(boards, b)
		paths = append(paths, bc.Path)
	}

	w, err := watch.New(paths)
	if err != nil {
		w = nil // run without live reload rather than failing outright
	}
	if w != nil {
		defer w.Close()
	}

	opts := ui.Options{Planner: bool(cfg.Zones.Planner)}
	p := tea.NewProgram(ui.New(boards, w, opts), tea.WithAltScreen())
	_, err = p.Run()
	return err
}

func loadConfig(cfgPath, dir string) (config.Config, string, error) {
	if cfgPath != "" {
		cfg, err := config.Load(cfgPath)
		return cfg, "config:" + cfgPath, err
	}
	if def := config.DefaultPath(); def != "" {
		if _, err := os.Stat(def); err == nil {
			cfg, err := config.Load(def)
			return cfg, "config:" + def, err
		}
	}
	cfg, err := config.Discover(dir)
	return cfg, "discovery:" + dir, err
}

func printSummary(cfg config.Config, source, view string) {
	fmt.Printf("tboard — %d board(s) via %s, view=%s (no TTY: summary only)\n", len(cfg.Boards), source, view)
	for _, b := range cfg.Boards {
		data, err := os.ReadFile(b.Path)
		if err != nil {
			fmt.Printf("  %s: ERROR %v\n", b.Name, err)
			continue
		}
		doc := parser.Parse(string(data))
		fmt.Printf("  %s (%s): %d column(s)\n", b.Name, b.Path, len(doc.Columns))
		for _, col := range doc.Columns {
			open, done := 0, 0
			for _, c := range col.Cards {
				if c.Done {
					done++
				} else {
					open++
				}
			}
			fmt.Printf("    %-16s %d open, %d done\n", col.Title, open, done)
		}
	}
}
