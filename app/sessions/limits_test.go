package sessions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/umputun/agterm-hub/app/agterm/agtermtest"
	"github.com/umputun/agterm-hub/app/config"
)

func TestLaunchers_NewWorkLeavesAnAccountAtItsLimit(t *testing.T) {
	now := float64(time.Now().Unix())
	at := func(used, resets float64) Limit {
		return Limit{Used: new(used), Resets: new(resets), Sampled: new(now - 60)}
	}
	full, some, over, none := at(95, now+60), at(94.9, now+60), at(100, now-1), Limit{}
	tests := []struct {
		name string
		own  string
		rows [3]Limit
		want string
	}{
		{"room", "claude", [3]Limit{some, some, some}, "claude"},
		{"full", "claude", [3]Limit{full, some, some}, "claude2"},
		{"the second is full too", "claude", [3]Limit{full, full, some}, "claude3"},
		{"a later one is full", "claude3", [3]Limit{some, some, full}, "claude"},
		{"all are full", "claude2", [3]Limit{full, full, full}, "claude2"},
		{"no number of its own", "claude", [3]Limit{none, some, some}, "claude"},
		{"no number of another", "claude", [3]Limit{full, none, some}, "claude3"},
		{"no number of any other", "claude", [3]Limit{full, none, none}, "claude"},
		{"its week is over", "claude", [3]Limit{over, some, some}, "claude"},
		{"the week of another is over", "claude", [3]Limit{full, over, some}, "claude2"},
		{"one without an account", "fast", [3]Limit{full, some, some}, "fast"},
		{"a number nobody knows the time of", "claude", [3]Limit{{Used: new(100.0)}, some, some}, "claude"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			all := launchers{claude: []launcher{{name: "claude"}, {name: "claude2"}, {name: "claude3"}, {name: "fast"}}}
			for i := range tt.rows {
				tt.rows[i].Name = all.claude[i].name
			}
			own, ok := all.known(tt.own)
			require.True(t, ok)
			assert.Equal(t, tt.want, all.withRoom(own, usedNow(tt.rows[:]), 95).name)
		})
	}
}

func TestSessions_LimitsForThePage(t *testing.T) {
	r := newRig(t)
	r.set.Claude, r.set.LimitsCommand, r.set.AccountFull = []string{"claude", "claude2=~/.claude2"}, "limits", 95
	r.limits = func() (string, error) {
		return `{"accounts":[{"name":"claude","used":97.5,"resets":4000000000,"read":3000000000},
			{"name":"claude2","used":3,"read":3000000000},{"name":"codex","error":"no login"},{"used":4}]}`, nil
	}
	got, err := r.Limits(t.Context())
	require.NoError(t, err)
	text, err := json.Marshal(got)
	require.NoError(t, err)
	assert.JSONEq(t, `{"rows":[{"name":"claude","used":97.5,"resets":4000000000,"sampled":3000000000},
		{"name":"claude2","used":3,"resets":null,"sampled":3000000000},{"name":"codex","used":null,"resets":null,"sampled":null}],
		"full":95,"instead":{"claude":"claude2"}}`, string(text))
	r.set.AccountFull = 0
	r.limits = func() (string, error) { return `{}`, nil }
	got, err = r.Limits(t.Context())
	require.NoError(t, err)
	assert.Equal(t, Limits{Rows: []Limit{}, Full: 100, Instead: map[string]string{}}, got)
	r.set.AccountFull, r.set.Claude = 90, nil
	got, err = r.Limits(t.Context())
	require.NoError(t, err)
	assert.Equal(t, Limits{Rows: []Limit{}, Full: 90, Instead: map[string]string{}}, got)
}

func TestSessions_LimitsThatCannotBeReadSayWhy(t *testing.T) {
	r := newRig(t)
	_, err := r.Limits(t.Context())
	require.EqualError(t, err, "The limits cannot be read: the settings have no command for them")
	r.set.LimitsCommand = "limits"
	r.limits = func() (string, error) { return "", errors.New("exit status 1, no key") }
	_, err = r.Limits(t.Context())
	require.EqualError(t, err, "The limits cannot be read: the command failed: exit status 1, no key")
	r.limits = func() (string, error) { return "97%", nil }
	_, err = r.Limits(t.Context())
	require.ErrorContains(t, err, "The limits cannot be read: the command did not print what docs/limits.md says")
}

func TestSessions_LimitsThatHangAreGivenUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New(Params{Settings: func() config.Settings { return config.Settings{LimitsCommand: "limits"} },
			Run: func(ctx context.Context, _ string) ([]byte, error) { <-ctx.Done(); return nil, ctx.Err() }})
		_, err := s.Limits(t.Context())
		require.EqualError(t, err, "The limits cannot be read: the command took over 10 seconds: context deadline exceeded")
	})
}

func TestSessions_NewTaskStartsOnTheAccountWithRoom(t *testing.T) {
	r := newRig(t)
	app := r.repo(t, "app")
	r.app.AddSession(agtermtest.Session{Cwd: app})
	r.set.Claude, r.set.LimitsCommand = []string{"claude", "claude2=~/.claude2"}, "limits"
	asked := 0
	r.limits = func() (string, error) {
		asked++
		return fmt.Sprintf(`{"accounts":[{"name":"claude","used":99,"read":%d},{"name":"claude2","used":1,"read":1}]}`, time.Now().Unix()), nil
	}
	open := func() string {
		got, err := r.Open(t.Context(), Opening{Place: r.at(), Project: app, Title: "Fix"})
		require.NoError(t, err)
		s, _ := r.app.Session(got.Session)
		return s.Left.Foreground[0]
	}
	assert.Equal(t, "claude", open())
	assert.Zero(t, asked, "never switches")
	r.set.AccountFull = 95
	assert.Equal(t, "claude2", open())
	r.limits = func() (string, error) { return "", errors.New("away") }
	assert.Equal(t, "claude", open())
}
