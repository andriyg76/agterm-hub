package setup

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/umputun/agterm-hub/app/agterm"
)

func (d *desk) check(title string) Check {
	d.t.Helper()
	for _, c := range d.Doctor(d.t.Context()) {
		if strings.HasPrefix(c.Name, title) {
			return c
		}
	}
	return Check{}
}

func TestSetup_DoctorFindsAllWell(t *testing.T) {
	d := newDesk(t)
	require.NoError(t, os.MkdirAll(filepath.Join(d.Home, ".codex"), 0o750))
	d.put(filepath.Join(d.Home, ".claude", "settings.json"), `{"hooks": {"Stop": [{"hooks": [{"command": "/x/agterm-claude-status.sh completed"}]}]}}`)
	d.install()
	before := d.all()

	checks := d.Doctor(t.Context())
	titles := make([]string, 0, len(checks))
	for _, c := range checks {
		assert.Equal(t, OK, c.State, c)
		assert.Empty(t, c.Do, c)
		assert.NotEmpty(t, c.Found, c)
		assert.NotContains(t, c.Found, "someone@example.com")
		titles = append(titles, strings.ReplaceAll(c.Name, filepath.Join(d.Home, ".claude"), "DIR"))
	}
	assert.Equal(t, []string{"agterm", "Live sessions in agterm", "agtermctl", "Claude Code", "Claude account", "Plugin for Claude Code", "Agent status in agterm",
		"Skill for Codex", "Key in agterm", "Start hook in agterm", "State folder", "Server"}, titles)
	assert.Equal(t, before, d.all())
}

func TestSetup_DoctorSaysWhatIsMissing(t *testing.T) {
	conf := func(d *desk, file string, edit func(string) string) {
		path := filepath.Join(d.conf, file)
		d.put(path, edit(d.text(path)))
	}
	off := func(s string) string {
		return strings.NewReplacer("command", "# command", "on app", "# on app").Replace(s)
	}
	old := func(s string) string {
		return strings.NewReplacer(" open #", " start #", " restore #", " back #").Replace(s)
	}
	skill := func(d *desk) string { return filepath.Join(d.Home, ".codex", "skills", name, skillFile) }
	tests := []struct {
		name  string
		set   func(d *desk)
		check string
		state State
		found string
		do    string
	}{
		{"no agterm", func(d *desk) { d.agterm = "" }, "agterm", Fail, "does not answer", "Start agterm"},
		{"an old agterm", func(d *desk) { d.agterm = "0.49.0" }, "agterm", Fail, "0.49.0", "Update agterm to 0.50.0"},
		{"live sessions are off", func(d *desk) { d.restoring = agterm.Restoring{Active: "none", Configured: "rerun"} }, "Live sessions", Fail, "turned off", "under General"},
		{"live sessions begin with the next start", func(d *desk) { d.restoring.Active = "none" }, "Live sessions", Fail, "next start", "restart agterm"},
		{"live sessions cannot be used", func(d *desk) { d.restoring.Active, d.restoring.Reason = "none", "no such shell" }, "Live sessions", Fail, "no such shell", "does not work"},
		{"an agterm that does not say its mode", func(d *desk) { d.modeless = errors.New("unknown command") }, "Live sessions", Warn, "does not say", "Restore sessions"},
		{"no agtermctl", func(d *desk) { d.programs = []string{"claude"} }, "agtermctl", Fail, "not found", "Help"},
		{"no claude", func(d *desk) { d.programs = nil }, "Claude Code", Fail, "not found", "Install Claude Code"},
		{"a silent claude", func(d *desk) { d.failing = "--version" }, "Claude Code", Fail, "does not say", "claude --version"},
		{"no login", func(d *desk) { d.claudes[""].out = "no" }, "Claude account", Fail, "not logged in", "Run `claude` in a terminal"},
		{"a claude that never ran", func(d *desk) { require.NoError(d.t, os.RemoveAll(filepath.Join(d.Home, ".claude"))) }, "Claude account", Fail, "not logged in", "Run `claude` in a terminal"},
		{"a claude that does not tell of a login", func(d *desk) { d.claudes[""].out = "" }, "Claude account", "", "", ""},
		{"no config folder", func(d *desk) { d.settings.Claude = []string{"claude=/nowhere/at/all"} }, "Plugin", Fail, "not there", "setting"},
		{"no answer about plugins", func(d *desk) { d.failing = "plugin list" }, "Plugin", Fail, "does not say", "claude update"},
		{"no plugin", func(d *desk) { d.claudes[""].version = "" }, "Plugin", Fail, "not installed", "agterm-hub setup"},
		{"a plugin turned off", func(d *desk) { d.claudes[""].off = true }, "Plugin", Fail, "turned off", "claude plugin enable " + "agterm-hub@agterm-hub"},
		{"an old plugin", func(d *desk) { d.claudes[""].version = "1.0.1" }, "Plugin", Warn, "older", "agterm-hub setup"},
		{"hooks turned off", func(d *desk) {
			d.put(filepath.Join(d.Home, ".claude", "settings.json"), `{"disableAllHooks": true}`)
		}, "Hooks of Claude Code", Fail, "turned off", "disableAllHooks"},
		{"no status hooks", func(*desk) {}, "Agent status", Warn, "not installed", "Install Agent Status Hooks"},
		{"no status hooks in another folder", func(d *desk) {
			dir := filepath.Join(d.Home, ".claude-2")
			d.put(filepath.Join(dir, "settings.json"), `{"env": {"X": "agterm-claude-status.sh"}}`)
			d.settings.Claude, d.claudes[dir] = []string{"claude=" + dir}, &claudeState{}
		}, "Agent status", Warn, "not installed", "copy the hooks"},
		{"no skill", func(d *desk) { require.NoError(d.t, os.Remove(skill(d))) }, "Skill", Warn, "not installed", "agterm-hub setup"},
		{"an old skill", func(d *desk) { d.ages(skill(d)) }, "Skill", Warn, "older", "agterm-hub setup"},
		{"a skill the user changed", func(d *desk) { d.put(skill(d), "mine "+skillMarker) }, "Skill", OK, "changes of your own", ""},
		{"a hook the user changed", func(d *desk) { d.put(d.pluginPaths()[2][0], "{}"); d.Program += "-2" }, "/", Warn, "changed by you", "Delete it"},
		{"another skill", func(d *desk) { d.put(skill(d), "mine") }, "Skill", Warn, "another skill", "Rename"},
		{"no key", func(d *desk) { d.put(filepath.Join(d.conf, keymapFile), starterKeymap) }, "Key", Warn, "not installed", "agterm-hub setup"},
		{"a key turned off", func(d *desk) { conf(d, keymapFile, off) }, "Key", Warn, "turned off", "#"},
		{"the key of an old program", func(d *desk) { conf(d, keymapFile, old) }, "Key", Warn, "not the one", "agterm-hub setup"},
		{"a key something else has", func(d *desk) { d.keys["commands"] = []map[string]any{{"name": name}} }, "Key", Warn, "not in use", "another key"},
		{"no key by choice", func(d *desk) {
			conf(d, keymapFile, func(s string) string { return strings.Replace(s, "cmd+shift+h ", "", 1) })
		}, "Key", OK, "none", ""},
		{"no start hook", func(d *desk) { require.NoError(d.t, os.Remove(filepath.Join(d.conf, hooksFile))) }, "Start hook", Warn, "not installed", "setup"},
		{"a start hook turned off", func(d *desk) { conf(d, hooksFile, off) }, "Start hook", Warn, "turned off", "#"},
		{"the start hook of an old program", func(d *desk) { conf(d, hooksFile, old) }, "Start hook", Warn, "not the one", "setup"},
		{"the lines with agterm away", func(d *desk) { d.agterm = "" }, "Start hook", OK, "installed", ""},
		{"an open folder", func(d *desk) { require.NoError(d.t, os.Chmod(d.Folder, 0o755)) }, "State folder", Warn, "other users", "chmod 700"},                          //nolint:gosec // the case
		{"a folder that cannot be written", func(d *desk) { require.NoError(d.t, os.Chmod(d.Folder, 0o500)) }, "State folder", Fail, "cannot be written", "chmod u+rwx"}, //nolint:gosec // the case
		{"a file in its place", func(d *desk) { d.Folder = d.Program; d.put(d.Program, "") }, "State folder", Fail, "is no folder", "Move"},
		{"no folder", func(d *desk) { d.Folder += "2" }, "State folder", OK, "not there yet", ""},
		{"no server", func(d *desk) { d.Serving = func(context.Context, string) bool { return false } }, "Server", Warn, "does not run", "agterm-hub open"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := newDesk(t)
			require.NoError(t, os.MkdirAll(filepath.Join(d.Home, ".codex"), 0o750))
			d.install()
			folder := d.Folder
			t.Cleanup(func() { _ = os.Chmod(folder, 0o700) }) //nolint:gosec // else the folder of the test cannot be deleted
			tt.set(d)
			c := d.check(tt.check)
			assert.Equal(t, tt.state, c.State, c)
			assert.Contains(t, c.Found, tt.found)
			assert.Contains(t, c.Do, tt.do)
			assert.Equal(t, tt.do == "", c.Do == "", c)
		})
	}
}

func TestSetup_OnlyTheFirstAccountHasToBeLoggedIn(t *testing.T) {
	d := newDesk(t)
	dir := filepath.Join(d.Home, ".claude-2")
	require.NoError(t, os.MkdirAll(dir, 0o750))
	d.claudes[dir] = &claudeState{out: "no"}
	d.settings.Claude = []string{"claude", "claude=" + dir}
	assert.Equal(t, OK, d.check(loginCheck).State)
	second := d.check(loginCheck + " in " + dir)
	assert.Equal(t, []any{Warn, "you are not logged in"}, []any{second.State, second.Found})
	assert.Contains(t, second.Do, "CLAUDE_CONFIG_DIR="+dir+" claude")
	d.settings.Claude = []string{"claude=" + dir, "claude"}
	assert.Equal(t, Fail, d.check(loginCheck+" in "+dir).State)
}

func TestSetup_DoctorWarnsOfAnOldClaude(t *testing.T) {
	d := newDesk(t)
	run := d.runner.RunFunc
	d.runner.RunFunc = func(ctx context.Context, configDir, program string, args []string) ([]byte, error) {
		if args[0] == "--version" {
			return []byte("2.1.300 (Claude Code)\n"), nil
		}
		return run(ctx, configDir, program, args)
	}
	c := d.check("Claude Code")
	assert.Equal(t, Warn, c.State)
	assert.Contains(t, c.Do, "claude update")
}

func TestAnswers(t *testing.T) {
	// the folder of a test can be too long for the path of a socket
	dir, err := os.MkdirTemp("", "hub")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	path := filepath.Join(dir, "s")
	assert.False(t, answers(t.Context(), path))
	l, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = l.Close() })
	assert.True(t, answers(t.Context(), path))
}
