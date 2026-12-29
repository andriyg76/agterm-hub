package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// Origins keep the built-in text each text of the user came from, so that a later program can say what is new in it.
// Of a file that was written by hand nobody knows where it came from: it counts from when the hub first saw it.
type Origins struct {
	*Config
	dir string
	mu  sync.Mutex // or a look could take away what is just being written
}

// Drift is what is new in a built-in text since the user's own took its place.
type Drift struct {
	Name  string  `json:"name"`
	Since float64 `json:"since"`
	Diff  string  `json:"diff"` // a line that is new starts with "+ ", one that went with "- "
}

// Origins are kept in a folder, which is not the user's: there they would look like texts of their own.
func (c *Config) Origins(dir string) *Origins { return &Origins{Config: c, dir: dir} }

// SetText writes the user's own text of that name, which from now on counts as made from the present built-in one. A nil
// text takes it away.
func (o *Origins) SetText(name string, text *string) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if text == nil {
		if err := o.Config.SetText(name, nil); err != nil {
			return err
		}
		return o.forget(name)
	}
	if err := o.Config.SetText(name, text); err != nil {
		return err
	}
	return o.keep(name)
}

// Look keeps the origin of each text that has none yet, and forgets those of texts that are gone.
func (o *Origins) Look() error {
	o.mu.Lock()
	defer o.mu.Unlock()
	var errs []error
	for _, t := range o.Texts() {
		if !t.Own {
			errs = append(errs, o.forget(t.Name))
			continue
		}
		if o.Known(t.Name) && !o.isBuiltin(t.Name) {
			continue
		}
		errs = append(errs, o.keep(t.Name))
	}
	return errors.Join(errs...)
}

// Known tells whether the origin of a text is kept.
func (o *Origins) Known(name string) bool {
	_, err := os.Stat(o.path(name))
	return err == nil
}

// Drifts are the user's texts whose built-in one has changed, by name. It writes nothing.
func (o *Origins) Drifts() map[string]Drift {
	o.mu.Lock()
	defer o.mu.Unlock()
	res := map[string]Drift{}
	for _, t := range o.Texts() {
		if !t.Own || o.isBuiltin(t.Name) {
			continue
		}
		was, err := os.ReadFile(o.path(t.Name))
		if err != nil {
			continue
		}
		now, err := o.Builtin(t.Name)
		if err != nil || string(was) == now {
			continue
		}
		since := time.Now()
		if info, err := os.Stat(o.path(t.Name)); err == nil {
			since = info.ModTime()
		}
		res[t.Name] = Drift{Name: t.Name, Since: float64(since.UnixMilli()) / 1000, Diff: diff(string(was), now)}
	}
	return res
}

// isBuiltin tells whether the text in force is the built-in one, word for word.
func (o *Origins) isBuiltin(name string) bool {
	own, err := o.Text(name)
	now, e := o.Builtin(name)
	return err == nil && e == nil && own == now
}

func (o *Origins) path(name string) string { return filepath.Join(o.dir, filepath.FromSlash(name)) }

func (o *Origins) keep(name string) error {
	now, err := o.Builtin(name)
	if err != nil {
		return err
	}
	if was, err := os.ReadFile(o.path(name)); err == nil && string(was) == now {
		return nil
	}
	return (&Config{dir: o.dir}).write(name, []byte(now))
}

func (o *Origins) forget(name string) error {
	if err := os.Remove(o.path(name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("forget the origin of %s: %w", name, err)
	}
	return nil
}

// diff has the lines that went and that came, with one line around each place.
func diff(old, now string) string {
	lines := merged(strings.Split(strings.TrimSuffix(old, "\n"), "\n"), strings.Split(strings.TrimSuffix(now, "\n"), "\n"))
	changed := func(i int) bool { return i >= 0 && i < len(lines) && lines[i][0] != ' ' }
	var res []string
	last := -1
	for i := range lines {
		if !changed(i-1) && !changed(i) && !changed(i+1) {
			continue
		}
		if last >= 0 && i > last+1 {
			res = append(res, "  …")
		}
		res = append(res, lines[i])
		last = i
	}
	return strings.Join(res, "\n")
}

// merged has all lines of both, each with its mark. The built-in texts are short enough for a table of all pairs.
func merged(a, b []string) []string {
	same := make([][]int, len(a)+1) // how many lines the rests from i and j have in common
	same[len(a)] = make([]int, len(b)+1)
	for i := range slices.Backward(a) {
		same[i] = make([]int, len(b)+1)
		for j := range slices.Backward(b) {
			if same[i][j] = max(same[i+1][j], same[i][j+1]); a[i] == b[j] {
				same[i][j] = same[i+1][j+1] + 1
			}
		}
	}
	var res []string
	for i, j := 0, 0; i < len(a) || j < len(b); {
		switch {
		case i < len(a) && j < len(b) && a[i] == b[j]:
			res = append(res, "  "+a[i])
			i, j = i+1, j+1
		case j == len(b) || i < len(a) && same[i+1][j] >= same[i][j+1]:
			res = append(res, "- "+a[i])
			i++
		default:
			res = append(res, "+ "+b[j])
			j++
		}
	}
	return res
}
