package setup

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetup_PluginFiles(t *testing.T) {
	d := newDesk(t)
	d.Program = "/Users/a user/it's/agterm-hub"
	plan, version, err := d.pluginFiles(&receipt{})
	require.NoError(t, err)
	assert.Equal(t, "1.0.1000000", version)
	require.Len(t, plan, 4)

	var market struct {
		Plugins []struct{ Name, Source, Version string }
	}
	require.NoError(t, json.Unmarshal([]byte(plan[0].Text), &market))
	assert.Equal(t, version, market.Plugins[0].Version)
	assert.DirExists(t, filepath.Dir(d.Folder))
	assert.Equal(t, filepath.Join(d.pluginFolder(), market.Plugins[0].Source, ".claude-plugin", "plugin.json"), plan[1].Path)

	type hook struct {
		Command     string
		Timeout     int
		AsyncRewake bool
	}
	var hooks struct {
		Hooks map[string][]struct {
			Matcher string
			Hooks   []hook
		}
	}
	require.NoError(t, json.Unmarshal([]byte(plan[2].Text), &hooks))
	got := map[string][]string{}
	hub := `'/Users/a user/it'\''s/agterm-hub'`
	for event, groups := range hooks.Hooks {
		for _, g := range groups {
			require.Len(t, g.Hooks, 1)
			h := g.Hooks[0]
			var called string
			for _, n := range []string{"session-start", "prompt", "wait", "tool", "tool-done", "tool-failed", "permission", "stop",
				"interrupt", "session-end"} {
				if h.Command == "[ -x "+hub+" ] || exit 0; exec "+hub+" hook "+n {
					called = n
				}
			}
			require.NotEmpty(t, called, h.Command)
			assert.Equal(t, called == "wait", h.AsyncRewake)
			assert.Equal(t, called == "wait" || g.Matcher == "AskUserQuestion" && called == "permission", h.Timeout == 2_000_000)
			got[event] = append(got[event], g.Matcher+":"+called)
		}
	}
	assert.Equal(t, map[string][]string{
		"SessionStart": {":session-start", ":wait"}, "UserPromptSubmit": {":prompt", ":wait"}, "Stop": {":stop", ":wait"},
		"PreToolUse": {"Bash:tool", "AskUserQuestion:tool"}, "PermissionRequest": {"^(?!AskUserQuestion$):permission", "AskUserQuestion:permission"},
		"PostToolUse": {":tool-done"}, "PostToolUseFailure": {":tool-failed"}, "SessionEnd": {":session-end"}, "Interrupt": {":interrupt"},
	}, got)
	assert.Contains(t, plan[3].Text, hub+" task 482")
	assert.NotContains(t, plan[3].Text, "{{")
}

func TestSetup_PluginVersionAlwaysRises(t *testing.T) {
	// regression: Claude Code keeps its old copy when changed files have a version it knows
	d := newDesk(t)
	d.install()
	for _, tt := range []struct {
		now  int64
		want string
	}{{1_000_000, "1.0.1000001"}, {900_000, "1.0.1000002"}, {2_000_000, "1.0.2000000"}} {
		d.now = time.Unix(tt.now, 0)
		d.Program += "-2"
		d.install()
		assert.Equal(t, tt.want, d.written())
		assert.Equal(t, tt.want, d.claudes[""].version)
	}
}

func TestSetup_HookIsSilentWithoutTheProgramAndKeepsItsCode(t *testing.T) {
	d := newDesk(t)
	line, _ := hookCommand(d.Program, "wait")
	run := func() ([]byte, error) {
		return Programs{}.Run(t.Context(), "", "/bin/sh", []string{"-c", line})
	}
	out, err := run()
	require.NoError(t, err)
	assert.Empty(t, out)

	d.put(d.Program, "#!/bin/sh\necho \"$@\"\nexit 2\n")
	require.NoError(t, os.Chmod(d.Program, 0o700)) //nolint:gosec // a program has to be one that runs
	out, err = run()
	require.ErrorContains(t, err, "exit status 2")
	assert.Equal(t, "hook wait\n", string(out))
}

func TestSetup_ConfigFolders(t *testing.T) {
	d := newDesk(t)
	d.settings.Claude = []string{"claude", "again", "own=~/.claude", "second=~/.claude-2", "third=/data/claude/", "other=~/.claude-2"}
	assert.Equal(t, []string{"", filepath.Join(d.Home, ".claude-2"), "/data/claude"}, d.configs())

	// regression: the value of an option or of a variable was taken for a config folder
	d.settings.Claude = []string{"claude --model=x", "/opt/claude3 --effort=high = /srv/claude3", "FOO=1 claude2", "claude4=~",
		"claude --settings=/etc/s.json"}
	assert.Equal(t, []string{"", "/srv/claude3", d.Home}, d.configs())
}

func TestSetup_FindsClaude(t *testing.T) {
	d := newDesk(t)
	d.settings.Claude = []string{"claude --verbose", "claude-beta=~/.beta"}
	assert.Equal(t, "/bin/claude", d.claude())
	d.programs = []string{"claude-beta"}
	assert.Equal(t, "/bin/claude-beta", d.claude())
	d.settings.Claude, d.programs = []string{"FOO=1 claude2"}, []string{"FOO", "claude2"}
	assert.Equal(t, "/bin/claude2", d.claude())
	d.settings.Claude, d.programs = []string{"claude3 --verbose"}, []string{"claude3"}
	assert.Equal(t, "/bin/claude3", d.claude())
	d.programs = nil
	assert.Empty(t, d.claude())
	path := filepath.Join(d.Home, ".local", "bin", "claude")
	d.put(path, "")
	assert.Empty(t, d.claude())
	require.NoError(t, os.Chmod(path, 0o700)) //nolint:gosec // a program has to be one that runs
	assert.Equal(t, path, d.claude())

	require.NoError(t, os.Remove(path))
	d.settings.Claude = []string{"~/tools/claude"}
	d.programs = append(d.programs, filepath.Join(d.Home, "tools", "claude"))
	assert.Equal(t, "/bin/"+filepath.Join(d.Home, "tools", "claude"), d.claude(), "a shell reads ~ in the command too")
}

func TestSetup_PlanLeavesAClaudeItCannotServe(t *testing.T) {
	tests := []struct {
		name string
		set  func(d *desk)
		want string
	}{
		{"no claude", func(d *desk) { d.programs = []string{"agtermctl"} }, "Claude Code was not found"},
		{"an old claude", func(d *desk) { d.claudes[""].broken = true }, "did not say which plugins"},
		{"no folder", func(d *desk) { d.settings.Claude = []string{"claude=/nowhere/at/all"} }, "is not there"},
		{"another marketplace", func(d *desk) { d.claudes[""].market = "/somewhere/else" }, "/somewhere/else"},
		// regression: Claude Code names no folder for this one, so setup took it for its own
		{"another marketplace from a repo", func(d *desk) { d.claudes[""].market, d.claudes[""].source = "owner/app", "github" }, "from github"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := newDesk(t)
			tt.set(d)
			plan, err := d.Plan(t.Context())
			require.NoError(t, err)
			var why string
			for _, c := range plan {
				if c.Kind == Leave {
					why = c.About
				}
			}
			assert.Contains(t, why, tt.want)
			require.NoError(t, d.Apply(t.Context(), plan))
			assert.Equal(t, []string{"keymap reload", "hooks reload"}, d.ran)
			require.NoError(t, d.Apply(t.Context(), d.Removal(t.Context())))
			assert.Equal(t, []string{"keymap reload", "hooks reload", "hooks reload", "keymap reload"}, d.ran)
		})
	}
}

func TestSetup_PlanGoesOnFromHalfAnInstall(t *testing.T) {
	d := newDesk(t)
	d.failing = "plugin install"
	plan, err := d.Plan(t.Context())
	require.NoError(t, err)
	require.Error(t, d.Apply(t.Context(), plan))
	d.failing, d.ran = "", nil
	d.install()
	assert.Equal(t, []string{". plugin marketplace update " + name, ". plugin install " + pluginID}, d.ran)
}

func TestSetup_MarketplaceBehindALinkIsItsOwn(t *testing.T) {
	d := newDesk(t)
	d.install()
	link := filepath.Join(t.TempDir(), "state")
	require.NoError(t, os.Symlink(d.Folder, link))
	assert.False(t, d.foreign(installed{market: true, folder: filepath.Join(link, "plugin")}))
	assert.False(t, d.foreign(installed{market: true}))
	assert.True(t, d.foreign(installed{market: true, folder: d.Home}))
}
