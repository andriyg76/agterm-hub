// Package setup puts the hub into Claude Code, Codex, Antigravity and agterm, takes it out again, and says what is
// missing. Setup and removal say each change before they make it, a renewal after an update only logs
// it, and none touches what setup did not write.
package setup

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"time"

	"github.com/umputun/agterm-hub/app/config"
)

// Params are what setup works with. It reads nothing from the environment.
type Params struct {
	Folder   string                 // the state folder of the hub
	Home     string                 // the home folder of the user
	Version  string                 // the release of this program, empty for a build that is none
	Program  string                 // the path that hooks and sessions call, see Program
	Key      string                 // the key the user picked, empty for the one there is or DefaultKey
	Socket   string                 // of agterm, empty for the one agtermctl takes by itself
	Settings func() config.Settings // the ones in force
	Agterm   Agterm                 // the one at Socket
	Runner   Runner                 // Programs when nil

	Apps    string                                        // where apps are, /Applications when empty
	Look    func(program string) (string, error)          // finds a program, exec.LookPath when nil
	Now     func() time.Time                              // time.Now when nil
	Serving func(ctx context.Context, socket string) bool // tells whether a server answers there, by a connection when nil
}

// Setup installs, renews, checks and removes. It keeps nothing between two calls.
type Setup struct{ Params }

// New makes a Setup.
func New(p Params) *Setup {
	if p.Runner == nil {
		p.Runner = Programs{}
	}
	if p.Apps == "" {
		p.Apps = "/Applications"
	}
	if p.Look == nil {
		p.Look = exec.LookPath
	}
	if p.Now == nil {
		p.Now = time.Now
	}
	if p.Serving == nil {
		p.Serving = answers
	}
	return &Setup{p}
}

// Plan is every file, line and command that is needed, in their order, and what is left alone and why. It writes
// nothing, and is empty when all is up to date. With a KeyTakenError or a KeyError it has all but the key in agterm,
// and the user has to pick another one.
func (s *Setup) Plan(ctx context.Context) ([]Change, error) {
	r := s.receipt()
	res, err := s.planPlugin(ctx, &r)
	if err != nil {
		return nil, err
	}
	skills, err := s.planSkills(&r)
	if err != nil {
		return nil, err
	}
	conf, err := s.planAgterm(ctx, &r)
	res = append(append(append([]Change{}, res...), skills...), conf...)

	old, _ := os.ReadFile(s.receiptPath())
	if text := r.text(); string(old) != text && (len(r.Configs) > 0 || len(r.Files) > 0) {
		// first, so that a removal finds what a setup wrote before it was cut off
		res = slices.Insert(res, 0, Change{Kind: Write, Path: s.receiptPath(), Text: text,
			About: "A list of what setup did, so that all of it can be removed again."})
	}
	return res, err
}

// Removal is what Remove will do. The record of the tasks and the settings of the user are no part of it.
func (s *Setup) Removal(ctx context.Context) []Change {
	r := s.receipt()
	for _, dir := range s.configs() {
		r.config(dir)
	}
	paths := append(slices.Clone(r.Files), s.confPath(keymapFile), s.confPath(hooksFile))
	for _, a := range s.agents() {
		paths = append(paths, a.skill())
	}
	slices.Sort(paths)

	plugins, complete := s.removePlugin(ctx, r)
	res := append([]Change{}, plugins...)
	tool := ""
	if _, err := s.Agterm.Version(ctx); err == nil {
		tool = s.agtermctl()
	}
	folders := slices.Clone(r.Made)
	for _, path := range slices.Compact(paths) {
		if !isThere(path) {
			continue
		}
		if filepath.Base(path) != skillFile {
			res = append(res, s.removeLine(path, tool, &r)...)
			continue
		}
		if foreign(path) == "" {
			res = append(res, Change{Kind: Delete, Path: path, About: "The skill setup wrote."})
			folders = append(folders, filepath.Dir(path))
		}
	}
	res = append(res, emptied(folders, res)...)
	if !complete {
		return res
	}
	if isThere(s.pluginFolder()) {
		res = append(res, Change{Kind: Delete, Path: s.pluginFolder(), About: "The plugin Claude Code took its copy from."})
	}
	if isThere(s.receiptPath()) {
		res = append(res, Change{Kind: Delete, Path: s.receiptPath(), About: "What setup wrote where."})
	}
	return res
}

// emptied are the folders setup made that have nothing in them after the other changes, the innermost first.
func emptied(folders []string, changes []Change) []Change {
	gone := map[string]bool{}
	for _, c := range changes {
		gone[c.Path] = gone[c.Path] || c.Kind == Delete
	}
	slices.Sort(folders)
	var res []Change
	for _, dir := range slices.Backward(slices.Compact(folders)) {
		entries, err := os.ReadDir(dir)
		if err != nil || slices.ContainsFunc(entries, func(e os.DirEntry) bool { return !gone[filepath.Join(dir, e.Name())] }) {
			continue
		}
		gone[dir] = true
		res = append(res, Change{Kind: Delete, Path: dir, About: "Setup made this folder, and nothing else is in it."})
	}
	return res
}

// Remove takes all out again that setup wrote, also when agterm does not run or the settings have changed since. When
// a part of it fails, a second call goes on from there.
func (s *Setup) Remove(ctx context.Context) error { return s.Apply(ctx, s.Removal(ctx)) }

// Done tells whether a Claude with the plugin can start, by what setup noted and without asking a program.
func (s *Setup) Done() bool { return len(s.receipt().Configs) > 0 && s.claude() != "" }

// Outdated tells whether the plugin or a skill that setup wrote is not the one of this program. What was never set up
// is not outdated, and neither is an account that left the settings, which no plan has any more. It asks Claude Code once
// for each config folder, and an error stands for those it could not ask.
func (s *Setup) Outdated(ctx context.Context) (bool, error) {
	r := s.receipt()
	text, err := s.fill(skillFile, "")
	if err != nil {
		return false, err
	}
	for _, path := range r.Files {
		old, e := os.ReadFile(path) //nolint:gosec // setup wrote it
		if e == nil && filepath.Base(path) == skillFile && foreign(path) == "" && string(old) != text && !r.edited(path, text) {
			return true, nil
		}
	}
	version := s.written()
	if version == "" || len(r.Configs) == 0 {
		return false, nil
	}
	changed, _, err := s.pluginFiles(&r)
	if err != nil || writes(changed) {
		return err == nil, err
	}
	claude := s.claude()
	if claude == "" {
		return false, errors.New("claude code was not found")
	}
	var errs []error
	for _, dir := range s.configs() {
		if !slices.Contains(r.Configs, dir) {
			continue
		}
		in, err := s.ask(ctx, claude, dir)
		if err != nil {
			errs = append(errs, fmt.Errorf("look at the plugin in %s: %w", s.configPath(dir), err))
			continue
		}
		if in.version != "" && in.version != version && !s.foreign(in) {
			return true, nil
		}
	}
	return false, errors.Join(errs...)
}

func (s *Setup) run(ctx context.Context, cmd Command) ([]byte, error) {
	return s.Runner.Run(ctx, cmd.ConfigDir, cmd.Program, cmd.Args) //nolint:wrapcheck // callers say what it was for
}
