package setup

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/umputun/agterm-hub/app/agterm"

	"github.com/umputun/agterm-hub/app/config"
	"github.com/umputun/agterm-hub/app/setup/mocks"
)

const starterKeymap = "# keymap\nmap cmd+l toggle_split # mine\n"

type claudeState struct {
	market  string
	source  string // of a marketplace that is no folder, which market names then
	version string
	off     bool
	broken  bool
	out     string
}

func (c *claudeState) markets() []map[string]any {
	switch {
	case c.source != "":
		return []map[string]any{{"name": name, "source": c.source, "repo": c.market}}
	case c.market != "":
		return []map[string]any{{"name": name, "source": "directory", "path": c.market}}
	}
	return []map[string]any{}
}

// desk is a Mac with the programs setup calls, all of it in a folder of the test.
type desk struct {
	*Setup
	t        *testing.T
	runner   *mocks.RunnerMock
	claudes  map[string]*claudeState
	keys     map[string]any
	programs []string
	settings config.Settings
	conf     string
	agterm   string
	now      time.Time
	failing  string
	ran      []string

	restoring agterm.Restoring
	modeless  error
}

func newDesk(t *testing.T) *desk {
	t.Helper()
	root := t.TempDir()
	d := &desk{t: t, claudes: map[string]*claudeState{"": {out: "yes"}}, programs: []string{"claude", "agtermctl"},
		settings: config.Settings{Claude: []string{"claude"}}, conf: filepath.Join(root, "conf"), agterm: "0.50.0",
		restoring: agterm.Restoring{Active: agterm.Live, Configured: agterm.Live}, now: time.Unix(1_000_000, 0), keys: map[string]any{}}
	d.runner = &mocks.RunnerMock{RunFunc: d.fake}
	app := &mocks.AgtermMock{VersionFunc: func(context.Context) (string, error) {
		if d.agterm == "" {
			return "", errors.New("connection refused")
		}
		return d.agterm, nil
	}, RestoringFunc: func(context.Context) (agterm.Restoring, error) { return d.restoring, d.modeless }}
	d.Setup = New(Params{Folder: filepath.Join(root, "state"), Home: filepath.Join(root, "home"),
		Program: filepath.Join(root, "bin", "agterm-hub"), Runner: d.runner, Agterm: app, Socket: "/tmp/agterm.sock",
		Settings: func() config.Settings { return d.settings },
		Now:      func() time.Time { return d.now },
		Apps:     filepath.Join(root, "apps"),
		Serving:  func(context.Context, string) bool { return true },
		Look: func(program string) (string, error) {
			if slices.Contains(d.programs, program) {
				return "/bin/" + program, nil
			}
			return "", errors.New("not found")
		}})
	require.NoError(t, os.MkdirAll(filepath.Join(d.Home, ".claude"), 0o750))
	require.NoError(t, os.MkdirAll(d.conf, 0o750))
	d.put(filepath.Join(d.conf, keymapFile), starterKeymap)
	return d
}

func (d *desk) put(path, text string) {
	d.t.Helper()
	require.NoError(d.t, os.MkdirAll(filepath.Dir(path), 0o750))
	require.NoError(d.t, os.WriteFile(path, []byte(text), 0o600))
}

func (d *desk) text(path string) string {
	d.t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(d.t, err)
	return string(data)
}

func (d *desk) reply(v any) ([]byte, error) {
	data, err := json.Marshal(v)
	require.NoError(d.t, err)
	return data, nil
}

func (d *desk) fake(_ context.Context, configDir, program string, args []string) ([]byte, error) {
	line := strings.Join(args, " ")
	if d.failing != "" && strings.Contains(line, d.failing) {
		return nil, errors.New("it broke")
	}
	if filepath.Base(program) == "agtermctl" {
		return d.control(strings.TrimSuffix(line, " --socket /tmp/agterm.sock"))
	}
	c := d.claudes[configDir]
	require.NotNil(d.t, c, "claude runs with the config folder %q", configDir)
	if !strings.Contains(line, "list") && !strings.HasPrefix(line, "auth") && line != "--version" {
		d.ran = append(d.ran, strings.TrimSpace(filepath.Base(configDir)+" "+line))
	}
	if c.broken {
		return nil, errors.New("no such command")
	}
	switch line {
	case "--version":
		return []byte("2.1.358 (Claude Code)\n"), nil
	case "auth status --json":
		switch c.out {
		case "yes":
			return []byte(`{"loggedIn": true, "email": "someone@example.com"}`), nil
		case "no":
			return []byte(`{"loggedIn": false}`), errors.New("ended with 1")
		}
		return nil, errors.New("unknown command")
	case "plugin list --json":
		res := []map[string]any{{"id": "other@market", "version": "9.0.0", "scope": "user", "enabled": true}}
		if c.version != "" {
			res = append(res, map[string]any{"id": pluginID, "version": c.version, "scope": "user", "enabled": !c.off})
		}
		return d.reply(res)
	case "plugin marketplace list --json":
		return d.reply(c.markets())
	case "plugin marketplace update " + name:
	case "plugin marketplace remove " + name:
		c.market = ""
	case "plugin install " + pluginID, "plugin update " + pluginID:
		require.Equal(d.t, d.pluginFolder(), c.market)
		c.version = d.written()
	case "plugin uninstall " + pluginID:
		c.version = ""
	default:
		market, ok := strings.CutPrefix(line, "plugin marketplace add ")
		require.True(d.t, ok, line)
		c.market = market
	}
	return nil, nil
}

func (d *desk) control(line string) ([]byte, error) {
	switch line {
	case "keymap list --json":
		file, _ := readLines(filepath.Join(d.conf, keymapFile))
		commands := []map[string]any{{"name": "Lazygit", "shortcut": "ctrl+a>g|cmd+shift+y"}}
		if own, there := file.own(); there && !strings.HasPrefix(own, "#") {
			commands = append(commands, map[string]any{"name": name, "shortcut": keyOf(own)})
		}
		if extra, ok := d.keys["commands"]; ok {
			commands = extra.([]map[string]any)
		}
		return d.reply(map[string]any{"ok": true, "result": map[string]any{"keymap": map[string]any{
			"path": filepath.Join(d.conf, keymapFile), "commands": commands,
			"actions": []map[string]any{{"action": "new_session", "chord": "cmd+n"},
				{"action": "toggle_split", "chord": "cmd+l", "alternates": []string{"ctrl+space>s"}}, {"action": "swap"}},
			"menu": []map[string]any{{"title": "Hide agterm", "chord": "cmd+h"}},
		}}})
	case "hooks list --json":
		return d.reply(map[string]any{"ok": true, "result": map[string]any{"hooks": map[string]any{"path": filepath.Join(d.conf, hooksFile)}}})
	case "keymap reload", "hooks reload":
		d.ran = append(d.ran, line)
		return nil, nil
	}
	d.t.Fatalf("unexpected command of agtermctl: %s", line)
	return nil, nil
}

func (d *desk) install() {
	d.t.Helper()
	plan, err := d.Plan(d.t.Context())
	require.NoError(d.t, err)
	require.NoError(d.t, d.Apply(d.t.Context(), plan))
}

// ages gives a file of the hub a text that an older program wrote.
func (d *desk) ages(path string) {
	d.t.Helper()
	d.put(path, "old "+skillMarker)
	r := d.receipt()
	r.Sums[path] = []string{sum(d.text(path))}
	d.put(d.receiptPath(), r.text())
}

func (d *desk) all() map[string]string {
	d.t.Helper()
	res := map[string]string{}
	root := filepath.Dir(d.Home)
	require.NoError(d.t, filepath.WalkDir(root, func(path string, e fs.DirEntry, err error) error {
		require.NoError(d.t, err)
		rel := strings.TrimPrefix(path, root)
		switch {
		case e.IsDir():
			res[rel] = "folder"
		case e.Type()&fs.ModeSymlink != 0:
			res[rel], err = os.Readlink(path)
			require.NoError(d.t, err)
		default:
			res[rel] = d.text(path)
		}
		return nil
	}))
	return res
}

func kinds(plan []Change) []string {
	res := make([]string, 0, len(plan))
	for _, c := range plan {
		res = append(res, string(c.Kind)+" "+filepath.Base(c.Path))
	}
	return res
}

func TestSetup_PlanWritesNothingAndApplyDoesAllOfIt(t *testing.T) {
	d := newDesk(t)
	require.NoError(t, os.MkdirAll(filepath.Join(d.Home, ".codex"), 0o750))
	before := d.all()

	plan, err := d.Plan(t.Context())
	require.NoError(t, err)
	assert.Equal(t, before, d.all())
	assert.Empty(t, d.ran)
	assert.False(t, d.Done())
	assert.Equal(t, []string{"write setup.json", "write marketplace.json", "write plugin.json", "write hooks.json", "write SKILL.md",
		"run .claude", "run .claude", "write SKILL.md", "set-line keymap.conf", "run keymap.conf", "set-line hooks.conf",
		"run hooks.conf"}, kinds(plan))
	for _, c := range plan {
		assert.NotEmpty(t, c.About, c.String())
	}

	require.NoError(t, d.Apply(t.Context(), plan))
	assert.Equal(t, []string{". plugin marketplace add " + d.pluginFolder(), ". plugin install " + pluginID, "keymap reload", "hooks reload"}, d.ran)
	assert.Equal(t, starterKeymap+`command "agterm-hub" cmd+shift+h --error-hud `+d.Program+" open "+marker+"\n",
		d.text(filepath.Join(d.conf, keymapFile)))
	assert.Equal(t, "on app.launched "+d.Program+" restore "+marker+"\n", d.text(filepath.Join(d.conf, hooksFile)))
	assert.Contains(t, d.text(filepath.Join(d.Home, ".codex", "skills", name, skillFile)), d.Program+" tasks")
	assert.NoDirExists(t, filepath.Join(d.Home, ".gemini"))

	again, err := d.Plan(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []Change{}, again)
	assert.True(t, d.Done())
	d.programs = nil
	assert.False(t, d.Done(), "Claude Code is gone")
}

func TestSetup_RemoveLeavesNoTrace(t *testing.T) {
	d := newDesk(t)
	other := filepath.Join(d.Home, ".claude-other")
	d.settings.Claude = []string{"claude", "second=~/.claude-other"}
	d.claudes[other] = &claudeState{}
	require.NoError(t, os.MkdirAll(other, 0o750))
	require.NoError(t, os.MkdirAll(filepath.Join(d.Home, ".codex"), 0o750))
	require.NoError(t, os.MkdirAll(filepath.Join(d.Home, ".gemini", "config", "skills"), 0o750))
	d.put(filepath.Join(d.Folder, "hub.db"), "the record")
	before := d.all()

	d.install()
	assert.NotEqual(t, before, d.all())
	d.settings.Claude = nil
	require.NoError(t, d.Remove(t.Context()))
	assert.Equal(t, before, d.all())
	assert.Equal(t, claudeState{}, *d.claudes[other])
	assert.Empty(t, d.claudes[""].market+d.claudes[""].version)
	assert.Equal(t, []Change{}, d.Removal(t.Context()))
}

func TestSetup_RemoveKeepsWhatTheUserWroteAroundIt(t *testing.T) {
	d := newDesk(t)
	require.NoError(t, os.MkdirAll(filepath.Join(d.Home, ".codex"), 0o750))
	d.install()
	keys, hooks := filepath.Join(d.conf, keymapFile), filepath.Join(d.conf, hooksFile)
	d.put(keys, "map cmd+u new_window\n"+strings.Replace(d.text(keys), "cmd+shift+h", "f5", 1)+"# the end")
	d.put(hooks, d.text(hooks)+"on status true\n")
	mine := filepath.Join(d.Home, ".codex", "skills", "mine", skillFile)
	d.put(mine, "mine")

	require.NoError(t, d.Remove(t.Context()))
	assert.Equal(t, "map cmd+u new_window\n"+starterKeymap+"# the end", d.text(keys))
	assert.Equal(t, "on status true\n", d.text(hooks))
	assert.Equal(t, "mine", d.text(mine))
	assert.NoDirExists(t, filepath.Join(d.Home, ".codex", "skills", name))
}

func TestSetup_RemoveWithNeitherReceiptNorAgterm(t *testing.T) {
	d := newDesk(t)
	d.conf = filepath.Join(d.Home, ".config", "agterm")
	d.put(filepath.Join(d.conf, keymapFile), starterKeymap)
	d.install()
	require.NoError(t, os.Remove(d.receiptPath()))
	d.agterm, d.ran = "", nil

	require.NoError(t, d.Remove(t.Context()))
	assert.Equal(t, starterKeymap, d.text(filepath.Join(d.conf, keymapFile)))
	assert.Equal(t, []string{". plugin uninstall " + pluginID, ". plugin marketplace remove " + name}, d.ran)
	assert.NoDirExists(t, d.pluginFolder())
}

func TestSetup_RemoveGoesOnAfterAFailure(t *testing.T) {
	d := newDesk(t)
	d.install()

	d.failing = "uninstall"
	require.ErrorContains(t, d.Remove(t.Context()), "it broke")
	assert.FileExists(t, d.receiptPath())
	assert.DirExists(t, d.pluginFolder())
	assert.Equal(t, starterKeymap, d.text(filepath.Join(d.conf, keymapFile)))

	d.failing, d.programs = "", []string{"agtermctl"}
	left := d.Removal(t.Context())
	assert.Equal(t, []string{"leave .claude"}, kinds(left))
	require.NoError(t, d.Remove(t.Context()))
	assert.FileExists(t, d.receiptPath())

	d.programs = []string{"claude"}
	require.NoError(t, d.Remove(t.Context()))
	assert.NoFileExists(t, d.receiptPath())
	assert.Empty(t, d.claudes[""].version)
}

func TestSetup_PlanHasAllButATakenKey(t *testing.T) {
	d := newDesk(t)
	d.Key = "Cmd+N"
	plan, err := d.Plan(t.Context())
	var taken *KeyTakenError
	require.ErrorAs(t, err, &taken)
	assert.Equal(t, KeyTakenError{Key: "cmd+n", By: "“new session”"}, *taken)
	assert.Contains(t, kinds(plan), "set-line hooks.conf")
	assert.NotContains(t, kinds(plan), "set-line keymap.conf")

	d.Key = "f7"
	d.install()
	assert.Contains(t, d.text(filepath.Join(d.conf, keymapFile)), `command "agterm-hub" f7 `)
}

func TestSetup_OutdatedAndRenewed(t *testing.T) {
	d := newDesk(t)
	outdated := func() bool {
		res, err := d.Outdated(t.Context())
		require.NoError(t, err)
		return res
	}
	assert.False(t, outdated(), "never set up")

	require.NoError(t, os.MkdirAll(filepath.Join(d.Home, ".codex"), 0o750))
	d.install()
	assert.False(t, outdated())
	first := d.claudes[""].version

	d.Program += "-2"
	d.now = d.now.Add(time.Hour)
	assert.True(t, outdated())
	d.ran = nil
	d.install()
	assert.False(t, outdated())
	assert.Equal(t, []string{". plugin marketplace update " + name, ". plugin update " + pluginID, "keymap reload", "hooks reload"}, d.ran)
	assert.NotEqual(t, first, d.claudes[""].version)

	d.claudes[""].version = first
	assert.True(t, outdated(), "a renewal that did not reach this folder")
	d.claudes[""].version = ""
	assert.False(t, outdated(), "the user uninstalled it")

	d.claudes[""].broken = true
	_, err := d.Outdated(t.Context())
	require.Error(t, err)
	d.programs = nil
	_, err = d.Outdated(t.Context())
	require.Error(t, err)

	d.ages(filepath.Join(d.Home, ".codex", "skills", name, skillFile))
	assert.True(t, outdated())
}

func TestSetup_LookingMakesNoConfigFolder(t *testing.T) {
	// regression: Claude Code makes the config folder it is asked about, so a look brought a deleted one back
	d := newDesk(t)
	own, second := filepath.Join(d.Home, ".claude"), filepath.Join(d.Home, ".claude-2")
	run := d.runner.RunFunc
	d.runner.RunFunc = func(ctx context.Context, configDir, program string, args []string) ([]byte, error) {
		if filepath.Base(program) == "claude" && args[0] != "--version" {
			require.NoError(t, os.MkdirAll(d.configPath(configDir), 0o750))
		}
		return run(ctx, configDir, program, args)
	}
	d.settings.Claude, d.claudes[second] = []string{"claude", "claude2=~/.claude-2"}, &claudeState{}
	require.NoError(t, os.MkdirAll(second, 0o750))
	require.NoError(t, os.Remove(own))
	_, err := d.Plan(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "not installed", d.check("Plugin for Claude Code").Found)
	assert.Equal(t, "you are not logged in", d.check(loginCheck).Found)
	assert.NoDirExists(t, own)

	d.install()
	assert.NotEmpty(t, d.claudes[""].version, "it is made by the install")
	require.NoError(t, os.Remove(own))
	require.NoError(t, os.Remove(second))
	old, err := d.Outdated(t.Context())
	require.NoError(t, err)
	assert.False(t, old)
	assert.NoDirExists(t, own)
	assert.NoDirExists(t, second)
}
