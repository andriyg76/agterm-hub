package setup

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// Kind is what a change does.
type Kind string

// kinds of changes
const (
	Write    Kind = "write"     // a file of the hub's own
	SetLine  Kind = "set-line"  // the hub's line in a file of the user, in place of an earlier one
	DropLine Kind = "drop-line" // that line goes, all else stays
	Delete   Kind = "delete"    // a file or folder that setup made. A folder with anything else in it stays
	Start    Kind = "run"       // a command
	Leave    Kind = "leave"     // nothing is done, About says why
)

// Change is one thing setup does, or leaves alone where the user would expect something.
type Change struct {
	Kind    Kind    `json:"kind"`
	Path    string  `json:"path"`
	Text    string  `json:"text"` // all of the file, or the line
	Command Command `json:"command,omitzero"`
	About   string  `json:"about"` // what for, in one sentence
}

// String is the change in one line.
func (c Change) String() string {
	switch c.Kind {
	case Write:
		return "write " + c.Path
	case SetLine:
		return "put a line into " + c.Path
	case DropLine:
		return "take the line out of " + c.Path
	case Delete:
		return "delete " + c.Path
	case Start:
		return "run " + c.Command.String()
	default:
		return "leave alone " + c.Path
	}
}

// Apply carries out changes of Plan, Removal or Renew, which the caller has kept: nobody else may make them up, since they
// name files and commands. One that fails holds up no other, and the error has all of them. What setup needs to finish
// a removal stays when a part of it failed.
func (s *Setup) Apply(ctx context.Context, plan []Change) error {
	var errs []error
	bound := false
	for _, c := range plan {
		if c.Kind == Delete && s.inFolder(c.Path) && len(errs) > 0 {
			continue
		}
		if err := s.apply(ctx, c); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", c, err))
			continue
		}
		bound = bound || c.Kind == SetLine && filepath.Base(c.Path) == keymapFile
	}
	if bound {
		if err := s.bound(ctx); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func (s *Setup) apply(ctx context.Context, c Change) error {
	switch c.Kind {
	case Write:
		// the user can have changed the file since the plan was made
		if r := s.receipt(); c.Path != s.receiptPath() && filepath.Base(c.Path) != pluginFile && r.edited(c.Path, c.Text) {
			return errors.New("it was changed meanwhile")
		}
		if s.inFolder(c.Path) {
			return writeFile(c.Path, c.Text, 0o600, 0o700)
		}
		// the user can have put a file of his own there since the plan was made
		if why := foreign(c.Path); why != "" {
			return errors.New(why)
		}
		return writeFile(c.Path, c.Text, 0o644, 0o755)
	case SetLine, DropLine:
		file, err := readLines(c.Path)
		if err != nil {
			return err
		}
		if c.Kind == SetLine {
			return writeFile(c.Path, file.with(c.Text), 0o644, 0o755)
		}
		if !file.there {
			return nil
		}
		return writeFile(c.Path, file.without(), 0o644, 0o755)
	case Delete:
		return s.remove(c.Path)
	case Start:
		if _, err := s.run(ctx, c.Command); err != nil {
			return fmt.Errorf("the command failed: %w", err)
		}
	case Leave:
	}
	return nil
}

func (s *Setup) remove(path string) error {
	if path == s.pluginFolder() {
		if err := os.RemoveAll(path); err != nil {
			return fmt.Errorf("delete the folder: %w", err)
		}
		return nil
	}
	if err := s.stillOwn(path); err != nil {
		return err
	}
	err := os.Remove(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, syscall.ENOTEMPTY) {
		return fmt.Errorf("delete it: %w", err)
	}
	return nil
}

// stillOwn looks again at a file outside the hub's folder, which the user can have changed since the plan was made.
func (s *Setup) stillOwn(path string) error {
	if s.inFolder(path) || isFolder(path) || !isThere(path) {
		return nil
	}
	if filepath.Base(path) == skillFile {
		if why := foreign(path); why != "" {
			return errors.New(why)
		}
		return nil
	}
	file, err := readLines(path)
	if err != nil {
		return err
	}
	if strings.TrimSpace(file.without()) != "" {
		return errors.New("something else was written into it meanwhile")
	}
	return nil
}

// inFolder tells whether a path is in the hub's own folder.
func (s *Setup) inFolder(path string) bool {
	return strings.HasPrefix(path, filepath.Clean(s.Folder)+string(filepath.Separator))
}
