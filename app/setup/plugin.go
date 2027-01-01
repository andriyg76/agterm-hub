package setup

import (
	"bytes"
	"cmp"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"text/template"

	"github.com/umputun/agterm-hub/app/config"
)

// name is that of the plugin, its marketplace, the skill and the command in agterm's palette.
const name = "agterm-hub"

const (
	pluginID   = name + "@" + name
	pluginFile = "plugin.json"
	marketFile = "marketplace.json"
	editedWhy  = "It is not as setup wrote it, so it stays as it is. Delete it and run setup again for the one of this program."
)

// aboutPlugin stands at all it takes to add the plugin, which the page shows as one step.
const aboutPlugin = "A plugin for Claude Code, whose hooks connect your sessions with the page."

//go:embed files
var files embed.FS

var texts = template.Must(template.New("").Funcs(template.FuncMap{
	"json": asJSON,
	"hook": func(string) (string, error) { return "", nil },
}).ParseFS(files, "files/*"))

func asJSON(v string) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return "", fmt.Errorf("encode a text: %w", err)
	}
	return strings.TrimSpace(buf.String()), nil
}

// fill gives a built-in file its values.
func (s *Setup) fill(file, version string) (string, error) {
	t, err := texts.Clone()
	if err != nil {
		return "", fmt.Errorf("copy the built-in files: %w", err)
	}
	t.Funcs(template.FuncMap{"hook": s.hookFields})
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, file, struct{ Hub, Version string }{programWord(s.Program), version}); err != nil {
		return "", fmt.Errorf("fill %s: %w", file, err)
	}
	return buf.String(), nil
}

// hookFields are the fields of a hook in hooks.json that start the program.
func (s *Setup) hookFields(hook string) (string, error) {
	command, args := hookCommand(s.Program, hook)
	res, err := asJSON(command)
	if err != nil || len(args) == 0 {
		return `"command": ` + res, err
	}
	list, err := json.Marshal(args)
	if err != nil {
		return "", fmt.Errorf("encode the arguments of a hook: %w", err)
	}
	return `"command": ` + res + `, "args": ` + string(list), nil
}

func (s *Setup) pluginFolder() string { return filepath.Join(s.Folder, "plugin") }

// pluginPaths are the files of the plugin and the built-in file each is made from.
func (s *Setup) pluginPaths() [][2]string {
	in := filepath.Join(s.pluginFolder(), name)
	return [][2]string{
		{filepath.Join(s.pluginFolder(), ".claude-plugin", marketFile), marketFile},
		{filepath.Join(in, ".claude-plugin", pluginFile), pluginFile},
		{filepath.Join(in, "hooks", "hooks.json"), "hooks.json"},
		{filepath.Join(in, "skills", name, skillFile), skillFile},
	}
}

// written is the version of the plugin on disk, "" when it has none that can be read.
func (s *Setup) written() string {
	data, err := os.ReadFile(filepath.Join(s.pluginFolder(), name, ".claude-plugin", pluginFile))
	if err != nil {
		return ""
	}
	var plugin struct {
		Version string `json:"version"`
	}
	if json.Unmarshal(data, &plugin) != nil {
		return ""
	}
	return plugin.Version
}

// versioned tells whether a file of the plugin has its version, by the name of the file.
func versioned(name string) bool { return name == pluginFile || name == marketFile }

// pluginFiles are the files that have to be written and the version they have then. Claude Code copies a plugin by its
// version, so any changed file needs a new one. The time makes it higher than all before, also after the state folder
// was deleted.
//
// One that the user has changed is left alone, but for those that have the version, or Claude Code
// would not take the others.
func (s *Setup) pluginFiles(r *receipt) ([]Change, string, error) {
	version := s.written()
	same := version != ""
	var res []Change
	var own [][2]string
	for _, p := range s.pluginPaths() {
		text, err := s.fill(p[1], version)
		if err != nil {
			return nil, "", err
		}
		if !versioned(p[1]) && r.edited(p[0], text) {
			res = append(res, Change{Kind: Leave, Path: p[0], Text: text, About: editedWhy})
			continue
		}
		own = append(own, p)
		old, err := os.ReadFile(p[0])
		same = same && err == nil && string(old) == text
	}
	if same {
		// a receipt can be from before the sums, or lost
		for _, p := range own {
			if text, err := s.fill(p[1], version); err == nil {
				r.wrote(p[0], text)
			}
		}
		return res, version, nil
	}
	patch := s.Now().Unix()
	if old := numbers(version); len(old) == 3 {
		// two changes can come in one second, and a clock can go back
		patch = max(patch, int64(old[2])+1)
	}
	version = fmt.Sprintf("1.0.%d", patch)
	for _, p := range own {
		text, err := s.fill(p[1], version)
		if err != nil {
			return nil, "", err
		}
		r.wrote(p[0], text)
		res = append(res, Change{Kind: Write, Path: p[0], Text: text, About: aboutPlugin})
	}
	return res, version, nil
}

func writes(changes []Change) bool {
	return slices.ContainsFunc(changes, func(c Change) bool { return c.Kind == Write })
}

// installed is what one config folder of Claude Code has of the hub.
type installed struct {
	market  bool
	folder  string // of the marketplace, "" when Claude does not say
	source  string // its kind, "directory" for one like that of the hub, "" when Claude does not say
	version string // of the plugin, "" without one
	off     bool   // the user turned it off
}

// configs are the config folders of the settings, each once, "" for the one Claude Code takes by itself.
func (s *Setup) configs() []string {
	var res []string
	for _, a := range s.Settings().Accounts(s.Home) {
		dir := a.Folder
		if dir == s.configPath("") {
			dir = ""
		}
		if !slices.Contains(res, dir) {
			res = append(res, dir)
		}
	}
	return res
}

// configPath is where a config folder is.
func (s *Setup) configPath(dir string) string {
	return cmp.Or(dir, filepath.Join(s.Home, ".claude"))
}

// claude is the program of Claude Code, "" when there is none. A command of the settings can be a script or an alias
// with a folder of its own, so the plain program goes first.
func (s *Setup) claude() string {
	names := []string{"claude"}
	for _, a := range s.Settings().Accounts(s.Home) {
		if words := config.Command(a.Line); len(words) == 1 || len(words) > 1 && strings.HasPrefix(words[1], "-") {
			names = append(names, words[0])
		}
	}
	for _, n := range names {
		if path := s.find(n); path != "" {
			return path
		}
	}
	return ""
}

// find looks for a program, also where an app that no shell started does not.
func (s *Setup) find(program string, more ...string) string {
	if rest, ok := strings.CutPrefix(program, "~/"); ok {
		program = filepath.Join(s.Home, rest)
	}
	if path, err := s.Look(program); err == nil {
		return path
	}
	for _, path := range append(more, filepath.Join(s.Home, ".local", "bin", program)) {
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0 {
			return path
		}
	}
	return ""
}

// ask reads what a config folder has. One that is not there has nothing, and Claude Code would make it to say so.
func (s *Setup) ask(ctx context.Context, claude, dir string) (installed, error) {
	var res installed
	if !isFolder(s.configPath(dir)) {
		return res, nil
	}
	var plugins []struct {
		ID      string `json:"id"`
		Version string `json:"version"`
		Scope   string `json:"scope"`
		Enabled *bool  `json:"enabled"`
	}
	if err := s.read(ctx, Command{Program: claude, ConfigDir: dir, Args: []string{"plugin", "list", "--json"}}, &plugins); err != nil {
		return res, err
	}
	for _, p := range plugins {
		// one of a project is not the one for all sessions
		if p.ID == pluginID && (p.Scope == "" || p.Scope == "user") {
			res.version, res.off = cmp.Or(p.Version, "unknown"), p.Enabled != nil && !*p.Enabled
		}
	}
	var markets []struct {
		Name   string `json:"name"`
		Path   string `json:"path"`
		Source string `json:"source"`
	}
	cmd := Command{Program: claude, ConfigDir: dir, Args: []string{"plugin", "marketplace", "list", "--json"}}
	if err := s.read(ctx, cmd, &markets); err != nil {
		return res, err
	}
	for _, m := range markets {
		if m.Name == name {
			res.market, res.folder, res.source = true, m.Path, m.Source
		}
	}
	return res, nil
}

func (s *Setup) read(ctx context.Context, cmd Command, into any) error {
	out, err := s.run(ctx, cmd)
	if err != nil {
		return fmt.Errorf("ask %s: %w", filepath.Base(cmd.Program), err)
	}
	if err = json.Unmarshal(out, into); err != nil {
		return fmt.Errorf("read the answer of %s: %w", cmd, err)
	}
	return nil
}

// foreign tells whether the marketplace of that name is somebody else's. Claude Code names no folder for one that it
// takes from a repo or an address.
func (s *Setup) foreign(in installed) bool {
	if !in.market {
		return false
	}
	return in.source != "" && in.source != "directory" || in.folder != "" && realPath(in.folder) != realPath(s.pluginFolder())
}

// realPath is the path without links, which Claude Code can have followed.
func realPath(path string) string {
	if target, err := filepath.EvalSymlinks(path); err == nil {
		return target
	}
	return filepath.Clean(path)
}

// planPlugin is the files and commands that bring the plugin into each config folder, or up to date there.
func (s *Setup) planPlugin(ctx context.Context, r *receipt) ([]Change, error) {
	claude := s.claude()
	if claude == "" {
		return leave(s.configPath(""), "Claude Code was not found, so it gets no plugin. Install it, then run setup again."), nil
	}
	res, version, err := s.pluginFiles(r)
	if err != nil {
		return nil, err
	}
	renewed := writes(res)
	for _, config := range s.configs() {
		skip := func(why string) { res = append(res, leave(s.configPath(config), why)...) }
		if config != "" && !isFolder(config) {
			skip("This folder of the setting “claude” is not there, so nothing is installed in it.")
			continue
		}
		in, err := s.ask(ctx, claude, config)
		if err != nil {
			skip("Claude Code did not say which plugins it has here: " + err.Error())
			continue
		}
		if s.foreign(in) {
			skip("Another plugin marketplace named " + name + " is there, from " + cmp.Or(in.folder, in.source) + ".")
			continue
		}
		r.config(config)
		run := func(about string, args ...string) {
			res = append(res, Change{Kind: Start, Path: s.configPath(config), About: about,
				Command: Command{Program: claude, ConfigDir: config, Args: append([]string{"plugin"}, args...)}})
		}
		switch {
		case !in.market:
			run(aboutPlugin, "marketplace", "add", s.pluginFolder())
		case renewed || in.version != version:
			run("Has Claude Code read the new version.", "marketplace", "update", name)
		}
		switch {
		case in.version == "":
			run(aboutPlugin, "install", pluginID)
		case renewed || in.version != version:
			run("Renews the plugin. Open sessions keep the old one until they are started again.", "update", pluginID)
		}
	}
	return res, nil
}

// removePlugin takes the plugin out of each config folder. It is not complete when one could not be asked.
func (s *Setup) removePlugin(ctx context.Context, r receipt) (res []Change, complete bool) {
	complete = true
	claude, noted := s.claude(), s.receipt().Configs
	for _, config := range r.Configs {
		skip := func(why string) {
			res = append(res, leave(s.configPath(config), why)...)
			complete = false
		}
		if !isFolder(s.configPath(config)) {
			continue
		}
		if claude == "" && !slices.Contains(noted, config) {
			continue
		}
		if claude == "" {
			skip("Claude Code was not found, so its settings still name the plugin. Install it and remove the hub again.")
			continue
		}
		in, err := s.ask(ctx, claude, config)
		if err != nil {
			skip("Claude Code did not say which plugins it has here: " + err.Error())
			continue
		}
		if s.foreign(in) {
			continue
		}
		run := func(about string, args ...string) {
			res = append(res, Change{Kind: Start, Path: s.configPath(config), About: about,
				Command: Command{Program: claude, ConfigDir: config, Args: append([]string{"plugin"}, args...)}})
		}
		if in.version != "" {
			run("Takes the plugin out of Claude Code.", "uninstall", pluginID)
		}
		if in.market {
			run("Has Claude Code forget where it was.", "marketplace", "remove", name)
		}
	}
	return res, complete
}
