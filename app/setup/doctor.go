package setup

import (
	"context"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/umputun/agterm-hub/app/agterm"
)

// TriedClaude is the version of Claude Code the hooks were tried with.
const TriedClaude = "2.1.358"

const (
	loginCheck = "Claude account"
	bySetup    = "Run `agterm-hub setup`" // how a check begins that setup itself takes care of

	settingsFile = "settings.json"
)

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

// BySetup tells whether setup itself takes care of it.
func (c Check) BySetup() bool { return strings.HasPrefix(c.Do, bySetup) }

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
	if runs {
		res = append(res, s.checkLive(ctx))
	}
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

// checkLive looks for the mode without which agterm starts no program again in a pane, so neither a supervisor nor a task.
func (s *Setup) checkLive(ctx context.Context) Check {
	const title = "Live sessions in agterm"
	const again = "restart agterm. That ends what runs in its terminals now. After it, run `agterm-hub open` again."
	mode, err := s.Agterm.Restoring(ctx)
	switch {
	case err != nil:
		return warn(title, "agterm does not say whether they are on", "In the settings of agterm, under General, “Restore sessions” has to be “Live sessions”.")
	case mode.Active == agterm.Live:
		return ok(title, "on")
	case mode.Configured == agterm.Live && mode.Reason != "":
		return fail(title, "agterm cannot use them: "+mode.Reason, "The hub does not work without them.")
	case mode.Configured == agterm.Live:
		return fail(title, "they begin with the next start of agterm", "To turn them on, "+again)
	default:
		return fail(title, "turned off", "Without them the hub cannot start Claude. In the settings of agterm, under General, set “Restore sessions” to “Live sessions”, then "+again)
	}
}

func (s *Setup) checkClaude(ctx context.Context, r receipt) []Check {
	const title = "Claude Code"
	claude := s.claude()
	if claude == "" {
		return []Check{fail(title, "not found", "Install Claude Code, then run `agterm-hub setup`. If `claude` is an alias of your shell, the hub does not see it: write `claude = ` and the path of the program into ~/.config/agterm-hub/config.")}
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
		return []Check{fail("Plugin for Claude Code in "+dir, "the folder is not there", "Correct the setting “claude”, or start Claude Code once with this folder.")}
	}
	var res []Check
	title, login := loginCheck, "Run `claude` in a terminal and log in there."
	if config != "" {
		title += " in " + dir
		login = "Run `" + Command{Program: "claude", ConfigDir: config}.String() + "` in a terminal and log in there."
	}
	in, known := s.loggedIn(ctx, claude, config)
	switch {
	case !isFolder(dir):
		res = append(res, fail(title, "you are not logged in", login))
	case known && in:
		res = append(res, ok(title, "you are logged in"))
	case known:
		res = append(res, fail(title, "you are not logged in", login))
	}

	title = "Plugin for Claude Code"
	if config != "" {
		title += " in " + dir
	}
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

	title = "Agent status in agterm"
	if config != "" {
		title += " for " + dir
	}
	status, off := s.hooks(dir)
	if off {
		// it silences agterm's hooks too
		return append(res, fail("Hooks of Claude Code", "turned off", "The hub works through them. Take “disableAllHooks” out of "+filepath.Join(dir, settingsFile)+"."))
	}
	if status {
		return append(res, ok(title, "installed"))
	}
	do := "With them the hub knows at once when Claude works and when it waits for you. In the menu of agterm, choose Help ▸ Install Agent Status Hooks…"
	if config != "" {
		do = "agterm installs them for ~/.claude alone, so copy the hooks with agterm-claude-status.sh from its settings.json into the one here."
	}
	return append(res, warn(title, "its hooks for Claude Code are not installed", do))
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

// hooks tells whether the settings of a config folder have agterm's own script in their hooks, and whether they turn all
// hooks off. It takes nothing else out of that file.
func (s *Setup) hooks(dir string) (status, off bool) {
	data, err := os.ReadFile(filepath.Join(dir, settingsFile)) //nolint:gosec // a config folder of the user's setting
	if err != nil {
		return false, false
	}
	var settings struct {
		Hooks json.RawMessage `json:"hooks"`
		Off   bool            `json:"disableAllHooks"`
	}
	if json.Unmarshal(data, &settings) != nil {
		return false, false
	}
	// agterm-win's script is a .ps1
	return strings.Contains(string(settings.Hooks), "agterm-claude-status.sh") || strings.Contains(string(settings.Hooks), "agterm-claude-status.ps1"),
		settings.Off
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
	case !writable(s.Folder):
		return fail(title, s.Folder+" cannot be written", "Run `chmod u+rwx "+quote(s.Folder)+"`.")
	case shared(info):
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
