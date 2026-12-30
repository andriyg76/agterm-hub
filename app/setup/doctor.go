package setup

import (
	"context"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// TriedClaude is the version of Claude Code the hooks were tried with.
const TriedClaude = "2.1.358"

const loginCheck = "Login in "

// State is how a check came out.
type State string

// states of a check
const (
	OK   State = "ok"
	Warn State = "warn" // the hub works, a part of it may not
	Fail State = "fail" // the hub does not work
)

// Check is one thing the hub needs.
type Check struct {
	Name  string `json:"name"`
	State State  `json:"state"`
	Found string `json:"found"`
	Do    string `json:"do"` // what to do about it, empty when all is well
}

func ok(name, found string) Check       { return Check{Name: name, State: OK, Found: found} }
func warn(name, found, do string) Check { return Check{Name: name, State: Warn, Found: found, Do: do} }
func fail(name, found, do string) Check { return Check{Name: name, State: Fail, Found: found, Do: do} }

// Doctor looks at all the hub needs. It writes nothing and reads no credential: whether somebody is logged in is what
// Claude Code says, and is left out when it does not.
func (s *Setup) Doctor(ctx context.Context) []Check {
	r := s.receipt()
	app, runs := s.checkAgterm(ctx)
	tool := s.agtermctl()
	res := []Check{app}
	if tool == "" {
		res = append(res, fail("agtermctl", "not found", "Choose Help ▸ Install Command Line Tool… in agterm."))
	} else {
		res = append(res, ok("agtermctl", tool))
	}
	res = append(res, s.checkClaude(ctx, r)...)
	res = append(res, s.checkSkills(r)...)
	for _, path := range s.Edited() {
		res = append(res, warn(path, "changed by you, so the newer one of this program was not written", "Delete it and run `agterm-hub setup` to get that one."))
	}
	if !runs {
		tool = ""
	}
	res = append(res, s.checkKey(ctx, tool, r), s.checkStart(ctx, tool, r))
	return append(res, s.checkFolder(), s.checkServer(ctx))
}

func (s *Setup) checkAgterm(ctx context.Context) (c Check, runs bool) {
	version, err := s.Agterm.Version(ctx)
	switch {
	case err != nil:
		return fail("agterm", "does not answer", "Start agterm, or run this in one of its terminals."), false
	case older(version, OldestAgterm):
		return fail("agterm", version, "Update agterm to "+OldestAgterm+" or later."), true
	default:
		return ok("agterm", version), true
	}
}

func (s *Setup) checkClaude(ctx context.Context, r receipt) []Check {
	const title = "Claude Code"
	claude := s.claude()
	if claude == "" {
		return []Check{fail(title, "not found", "Install Claude Code, then run `agterm-hub setup`.")}
	}
	var res []Check
	out, err := s.run(ctx, Command{Program: claude, Args: []string{"--version"}})
	version, _, _ := strings.Cut(strings.TrimSpace(string(out)), " ")
	switch {
	case err != nil || len(numbers(version)) == 0:
		res = append(res, fail(title, "does not say its version", "Run `claude --version` in a terminal to see why."))
	case older(version, TriedClaude):
		res = append(res, warn(title, version, "Run `claude update`, since the hub was tried with "+TriedClaude+"."))
	default:
		res = append(res, ok(title, version))
	}
	for i, config := range s.configs() {
		all := s.checkConfig(ctx, claude, config, r)
		if i > 0 {
			// the hub itself runs on the first account, so without another one all but the tasks there work
			for j, c := range all {
				if c.State == Fail && strings.HasPrefix(c.Name, loginCheck) {
					all[j].State = Warn
				}
			}
		}
		res = append(res, all...)
	}
	return res
}

func (s *Setup) checkConfig(ctx context.Context, claude, config string, r receipt) []Check {
	dir := s.configPath(config)
	if config != "" && !isFolder(config) {
		return []Check{fail("Plugin in "+dir, "the folder is not there", "Correct the setting “claude”, or start Claude Code once with this folder.")}
	}
	var res []Check
	title := loginCheck + dir
	in, known := s.loggedIn(ctx, claude, config)
	switch {
	case !isFolder(dir):
		res = append(res, fail(title, "Claude Code was never started", "Run `claude` in a terminal and log in there."))
	case known && in:
		res = append(res, ok(title, "logged in"))
	case known:
		res = append(res, fail(title, "not logged in", "Start Claude Code with this folder and run /login there."))
	}

	title = "Plugin in " + dir
	has, err := s.ask(ctx, claude, config)
	version := s.written()
	changed, _, broken := s.pluginFiles(&r)
	switch {
	case err != nil:
		res = append(res, fail(title, "Claude Code does not say which plugins it has", "Update Claude Code with `claude update`."))
	case has.version == "" || s.foreign(has):
		res = append(res, fail(title, "not installed", "Run `agterm-hub setup`."))
	case has.off:
		on := Command{Program: "claude", ConfigDir: config, Args: []string{"plugin", "enable", pluginID}}
		res = append(res, fail(title, "turned off", "Run `"+on.String()+"`."))
	case broken != nil || writes(changed) || has.version != version:
		res = append(res, warn(title, "older than this program", "Run `agterm-hub setup`, then start open sessions again."))
	default:
		res = append(res, ok(title, has.version))
	}

	title = "agterm’s status hooks in " + dir
	if s.statusHooks(dir) {
		return append(res, ok(title, "installed"))
	}
	do := "Choose Help ▸ Install Agent Status Hooks… in agterm."
	if config != "" {
		do = "agterm installs them for ~/.claude alone, so copy the hooks with agterm-claude-status.sh from its settings.json into the one here."
	}
	return append(res, warn(title, "not installed", do))
}

// loggedIn is not known when this Claude Code has no such command, nor without the folder, which the question would make.
func (s *Setup) loggedIn(ctx context.Context, claude, config string) (in, known bool) {
	if !isFolder(s.configPath(config)) {
		return false, false
	}
	// it ends with an error when nobody is, and says so all the same
	out, _ := s.run(ctx, Command{Program: claude, ConfigDir: config, Args: []string{"auth", "status", "--json"}})
	var status struct {
		LoggedIn *bool `json:"loggedIn"`
	}
	if json.Unmarshal(out, &status) != nil || status.LoggedIn == nil {
		return false, false
	}
	return *status.LoggedIn, true
}

// statusHooks looks for agterm's own script in the hooks of a settings file, and takes nothing else out of that file.
func (s *Setup) statusHooks(dir string) bool {
	data, err := os.ReadFile(filepath.Join(dir, "settings.json")) //nolint:gosec // a config folder of the user's setting
	if err != nil {
		return false
	}
	var settings struct {
		Hooks json.RawMessage `json:"hooks"`
	}
	return json.Unmarshal(data, &settings) == nil && strings.Contains(string(settings.Hooks), "agterm-claude-status.sh")
}

func (s *Setup) checkSkills(r receipt) []Check {
	text, err := s.fill("SKILL.md", "")
	var res []Check
	for _, a := range s.agents() {
		if !isFolder(a.home) {
			continue
		}
		title := "Skill for " + a.name
		old, there := os.ReadFile(a.skill())
		switch {
		case foreign(a.skill()) != "":
			res = append(res, warn(title, "another skill has its name", "Rename the one in "+filepath.Dir(a.skill())+", then run `agterm-hub setup`."))
		case there != nil:
			res = append(res, warn(title, "not installed", "Run `agterm-hub setup`."))
		case err == nil && r.edited(a.skill(), text):
			res = append(res, ok(title, "installed, with changes of your own"))
		case err != nil || string(old) != text:
			res = append(res, warn(title, "older than this program", "Run `agterm-hub setup`."))
		default:
			res = append(res, ok(title, "installed"))
		}
	}
	return res
}

func (s *Setup) checkKey(ctx context.Context, tool string, r receipt) Check {
	const title = "Key in agterm"
	path := s.noted(r, keymapFile)
	var keys keymap
	listed := false
	if tool != "" {
		if k, err := s.keymap(ctx, tool); err == nil {
			keys, path, listed = k, k.Path, true
		}
	}
	file, err := readLines(path)
	own, there := file.own()
	key := keyOf(own)
	switch {
	case err != nil || !there:
		return warn(title, "not installed", "Run `agterm-hub setup`, or `agterm-hub open` to open the page.")
	case strings.HasPrefix(own, "#"):
		return warn(title, "turned off in "+path, "Take the # off its line there, or run `agterm-hub open` to open the page.")
	case own != s.keyLine(key):
		return warn(title, "its line is not the one of this program", "Run `agterm-hub setup`.")
	case key == "":
		return ok(title, "none, the page opens from the command palette")
	}
	if used, known := keys.command(name); listed && (!known || used == "") {
		return warn(title, key+" is not in use", "Run `agterm-hub setup` with another key, since something else has this one.")
	}
	return ok(title, key)
}

func (s *Setup) checkStart(ctx context.Context, tool string, r receipt) Check {
	const title = "Start hook in agterm"
	path := s.noted(r, hooksFile)
	if tool != "" {
		if p, err := s.hooksPath(ctx, tool); err == nil {
			path = p
		}
	}
	file, err := readLines(path)
	own, there := file.own()
	const without = "without it the page does not come back after a start of agterm"
	switch {
	case err != nil || !there:
		return warn(title, "not installed", "Run `agterm-hub setup`, since "+without+".")
	case strings.HasPrefix(own, "#"):
		return warn(title, "turned off in "+path, "Take the # off its line there, since "+without+".")
	case own != s.startLine():
		return warn(title, "its line is not the one of this program", "Run `agterm-hub setup`.")
	default:
		return ok(title, "installed")
	}
}

// noted is where setup found a file of agterm the last time.
func (s *Setup) noted(r receipt, file string) string {
	for _, path := range r.Files {
		if filepath.Base(path) == file {
			return path
		}
	}
	return s.confPath(file)
}

func (s *Setup) checkFolder() Check {
	const title = "State folder"
	info, err := os.Stat(s.Folder)
	switch {
	case os.IsNotExist(err):
		return ok(title, "not there yet, the first start makes it")
	case err != nil || !info.IsDir():
		return fail(title, s.Folder+" is no folder that can be read", "Move what is there out of the way.")
	case syscall.Access(s.Folder, 2|1) != nil:
		return fail(title, s.Folder+" cannot be written", "Run `chmod u+rwx "+quote(s.Folder)+"`.")
	case info.Mode().Perm()&0o077 != 0:
		return warn(title, s.Folder+" is open to other users of this Mac", "Run `chmod 700 "+quote(s.Folder)+"`.")
	default:
		return ok(title, s.Folder)
	}
}

func (s *Setup) checkServer(ctx context.Context) Check {
	const title = "Server"
	if s.Serving(ctx, filepath.Join(s.Folder, "hub.sock")) {
		return ok(title, "runs")
	}
	return warn(title, "does not run", "Press the key in agterm or run `agterm-hub open`, which starts it.")
}

func answers(ctx context.Context, socket string) bool {
	conn, err := (&net.Dialer{Timeout: time.Second}).DialContext(ctx, "unix", socket)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}
