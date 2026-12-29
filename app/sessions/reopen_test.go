package sessions

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/umputun/agterm-hub/app/agterm"
	"github.com/umputun/agterm-hub/app/store"
)

func TestSessions_ReopenKeepsTheAccountOfTheLog(t *testing.T) {
	r := newRig(t)
	app := r.repo(t, "app")
	r.set.Claude = []string{"claude", "claude2=~/.claude2", "fast=~/.claude2"}
	tree := filepath.Join(app, ".claude", "worktrees", "fix")
	file(t, filepath.Join(tree, ".git"), "gitdir: "+app+"/.git/worktrees/fix")
	log := filepath.Join(r.p.Home, ".claude2", "projects", "app", "abab-1.jsonl")
	file(t, log, `{"cwd":"`+app+`"}`+"\n"+`{"cwd":"`+filepath.Join(tree, "docs")+`"}`+"\n")
	empty := filepath.Join(r.p.Home, ".claude", "projects", "app", "abab-2.jsonl")
	file(t, empty, "{}\n")
	for _, tt := range []struct {
		name, log, conversation string
		node                    agterm.Session
		want                    store.Reopen
	}{
		{"its own command", log, "abab-1", agterm.Session{Foreground: []string{"sh", "/opt/fast"}, SplitForeground: []string{"codex", "x"}},
			store.Reopen{Conversation: "abab-1", Launcher: "fast", Peer: "codex", Cwd: tree}},
		{"a command that does not tell its account", log, "abab-1", agterm.Session{Foreground: []string{"claude"}},
			store.Reopen{Conversation: "abab-1", Launcher: "claude2", Cwd: tree}},
		{"a log without a folder", empty, "abab-2", agterm.Session{Cwd: filepath.Join(app, "docs")},
			store.Reopen{Conversation: "abab-2", Launcher: "claude", Cwd: app}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := r.Reopen(tt.node, tt.log, store.Task{Project: app, Conversation: tt.conversation})
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestSessions_ReopenRefusesWhatItCannotFindLater(t *testing.T) {
	r := newRig(t)
	log := filepath.Join(r.p.Home, ".claude", "projects", "app", "abab-1.jsonl")
	file(t, log, "{}\n")
	elsewhere := filepath.Join(r.code, "abab-1.jsonl")
	file(t, elsewhere, "{}\n")
	for name, tt := range map[string][2]string{"another conversation": {log, "abab-2"}, "no account": {elsewhere, "abab-1"}, "no log": {"", ""},
		"a log that is gone": {filepath.Join(filepath.Dir(log), "abab-3.jsonl"), "abab-3"}} {
		_, err := r.Reopen(agterm.Session{}, tt[0], store.Task{Conversation: tt[1]})
		require.EqualError(t, err, "Its conversation cannot be found, so it could not go on later", name)
	}
}
