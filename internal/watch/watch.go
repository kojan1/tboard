// Package watch provides atomic file writes and a debounced fsnotify watcher
// used to reload boards when they change on disk outside tboard.
package watch

import (
	"os"
	"path/filepath"

	"github.com/fsnotify/fsnotify"
)

// WriteAtomic writes content to path via a temp file and rename, so readers
// never observe a partially written board.
func WriteAtomic(path, content string) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".tboard-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if _, err := tmp.WriteString(content); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

// Watcher reports filesystem changes to a set of files on its Events channel.
type Watcher struct {
	fsw    *fsnotify.Watcher
	events chan string
}

// New starts watching the given file paths. Changes are delivered as absolute
// paths on the Events channel.
func New(paths []string) (*Watcher, error) {
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	// Watch parent directories: editors often replace files via rename, which
	// drops a direct file watch.
	dirs := map[string]struct{}{}
	for _, p := range paths {
		if abs, err := filepath.Abs(p); err == nil {
			dirs[filepath.Dir(abs)] = struct{}{}
		}
	}
	for d := range dirs {
		if err := fsw.Add(d); err != nil {
			fsw.Close()
			return nil, err
		}
	}

	w := &Watcher{fsw: fsw, events: make(chan string, 8)}
	watched := map[string]struct{}{}
	for _, p := range paths {
		if abs, err := filepath.Abs(p); err == nil {
			watched[abs] = struct{}{}
		}
	}
	go w.loop(watched)
	return w, nil
}

func (w *Watcher) loop(watched map[string]struct{}) {
	for {
		select {
		case ev, ok := <-w.fsw.Events:
			if !ok {
				close(w.events)
				return
			}
			if ev.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Rename) == 0 {
				continue
			}
			abs, err := filepath.Abs(ev.Name)
			if err != nil {
				continue
			}
			if _, ok := watched[abs]; ok {
				w.events <- abs
			}
		case _, ok := <-w.fsw.Errors:
			if !ok {
				close(w.events)
				return
			}
		}
	}
}

// Events returns the channel of changed file paths.
func (w *Watcher) Events() <-chan string { return w.events }

// Close stops watching.
func (w *Watcher) Close() error { return w.fsw.Close() }
