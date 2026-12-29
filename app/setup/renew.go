package setup

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"

	log "github.com/go-pkgz/lgr"
)

// Renew brings the plugin and the skills that setup installed up to date with this release, once for each. It adds
// nothing where setup installed nothing or the user took it out, and leaves the files of agterm and those the user has
// changed alone. After an error the next start tries again.
func (s *Setup) Renew(ctx context.Context) error {
	had := s.receipt()
	if s.Version == "" || had.Version == s.Version || len(had.Configs) == 0 && len(had.Files) == 0 {
		return nil
	}
	r := s.receipt()
	plan, err := s.planPlugin(ctx, &r)
	if err != nil {
		return err
	}
	skills, err := s.planSkills(&r)
	if err != nil {
		return err
	}
	plan = slices.DeleteFunc(append(plan, skills...), func(c Change) bool { return !s.renews(had, c) })
	had.Sums = r.Sums
	if writes(plan) {
		if err = writeFile(s.receiptPath(), had.text(), 0o600, 0o700); err != nil {
			return err
		}
	}
	for _, c := range plan {
		log.Printf("[INFO] renew: %s", c)
	}
	if err = s.Apply(ctx, plan); err != nil {
		return err
	}
	old, err := s.Outdated(ctx)
	if err == nil && old {
		err = errors.New("claude code still has the old plugin")
	}
	if err != nil {
		return fmt.Errorf("look at what was renewed: %w", err)
	}
	had.Version = s.Version
	return writeFile(s.receiptPath(), had.text(), 0o600, 0o700)
}

// renews tells whether a change renews something that setup installed.
func (s *Setup) renews(had receipt, c Change) bool {
	switch {
	case c.Kind == Start:
		return slices.Contains(had.Configs, c.Command.ConfigDir) && slices.Contains(c.Command.Args, "update")
	case c.Kind == Write && s.inFolder(c.Path):
		return len(had.Configs) > 0
	default:
		return c.Kind == Write && slices.Contains(had.Files, c.Path) && isThere(c.Path)
	}
}

// Edited are the files the user has changed that this program has another text for than setup last knew of.
func (s *Setup) Edited() []string {
	files := s.left()
	res := make([]string, 0, len(files))
	for _, c := range files {
		res = append(res, c.Path)
	}
	return res
}

// Keep notes that the user keeps those files as they are, so Edited has them again only with the next new text.
func (s *Setup) Keep() error {
	r, files := s.receipt(), s.left()
	if len(files) == 0 {
		return nil
	}
	for _, c := range files {
		r.wrote(c.Path, c.Text)
	}
	return writeFile(s.receiptPath(), r.text(), 0o600, 0o700)
}

// left are those files with the text of this program.
func (s *Setup) left() []Change {
	r := s.receipt()
	files, _, err := s.pluginFiles(&r)
	if err != nil {
		return nil
	}
	res := slices.DeleteFunc(files, func(c Change) bool { return c.Kind != Leave })
	text, err := s.fill(skillFile, "")
	for _, path := range r.Files {
		if err == nil && filepath.Base(path) == skillFile && foreign(path) == "" && r.edited(path, text) {
			res = append(res, Change{Kind: Leave, Path: path, Text: text})
		}
	}
	return slices.DeleteFunc(res, func(c Change) bool { return slices.Contains(r.Sums[c.Path], sum(c.Text)) })
}
