// Package config loads tboard's YAML configuration and supports zero-config
// auto-discovery of markdown board files in a directory.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config is the top-level tboard configuration.
type Config struct {
	Boards        []Board  `yaml:"boards"`
	Assignees     []string `yaml:"assignees"`
	DoneColumn    string   `yaml:"done_column"`
	ArchiveColumn string   `yaml:"archive_column"`
	Zones         Zones    `yaml:"zones"`
}

// Board points at a single markdown file.
type Board struct {
	Path string `yaml:"path"`
	Name string `yaml:"name"`
}

// Zones toggles the optional panels.
type Zones struct {
	Planner Toggle `yaml:"planner"`
	Agenda  Toggle `yaml:"agenda"`
	Agents  Toggle `yaml:"agents"`
}

// Toggle is a bool that also accepts the on/off spelling in YAML.
type Toggle bool

func (t *Toggle) UnmarshalYAML(value *yaml.Node) error {
	switch strings.ToLower(strings.TrimSpace(value.Value)) {
	case "on", "true", "yes", "1":
		*t = true
	case "off", "false", "no", "0", "":
		*t = false
	default:
		return fmt.Errorf("invalid toggle %q (use on/off)", value.Value)
	}
	return nil
}

// Defaults returns a config with the conventional zone defaults applied
// (planner and agenda on, agents off).
func Defaults() Config {
	return Config{
		DoneColumn:    "Done",
		ArchiveColumn: "Archive",
		Zones:         Zones{Planner: true, Agenda: true, Agents: false},
	}
}

// DefaultPath is ~/.config/tboard/config.yaml.
func DefaultPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "tboard", "config.yaml")
}

// Load reads and parses a config file, applying defaults for unset fields.
func Load(path string) (Config, error) {
	cfg := Defaults()
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("parse %s: %w", path, err)
	}
	for i := range cfg.Boards {
		cfg.Boards[i].Path = expandHome(cfg.Boards[i].Path)
		if cfg.Boards[i].Name == "" {
			cfg.Boards[i].Name = boardName(cfg.Boards[i].Path)
		}
	}
	return cfg, nil
}

// Discover builds a config from every *.md file in dir that contains at least
// one task line, sorted by name. Used when no config file is present.
func Discover(dir string) (Config, error) {
	cfg := Defaults()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return cfg, err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".md") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		if !hasTaskLine(path) {
			continue
		}
		cfg.Boards = append(cfg.Boards, Board{Path: path, Name: boardName(path)})
	}
	sort.Slice(cfg.Boards, func(i, j int) bool { return cfg.Boards[i].Name < cfg.Boards[j].Name })
	return cfg, nil
}

func hasTaskLine(path string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(data), "\n") {
		l := strings.TrimLeft(line, " \t")
		if strings.HasPrefix(l, "- [") || strings.HasPrefix(l, "* [") || strings.HasPrefix(l, "+ [") {
			return true
		}
	}
	return false
}

func boardName(path string) string {
	base := filepath.Base(path)
	return strings.TrimSuffix(base, filepath.Ext(base))
}

func expandHome(path string) string {
	if path == "~" || strings.HasPrefix(path, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, strings.TrimPrefix(path, "~"))
		}
	}
	return path
}
