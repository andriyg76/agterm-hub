package agtermtest

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEvents_Cursor(t *testing.T) {
	app := Start(t)
	id := app.AddSession(Session{})
	events := func(args string) map[string]any {
		return done(t, app, "events.read", "", args)["events"].(map[string]any)
	}
	start := events(`{}`)
	run := start["run"].(string)
	for range 3 {
		done(t, app, "session.rename", id, `{"name":"fix"}`)
	}
	from := func(after any) string { return fmt.Sprintf(`"run":%q,"after":"%v"`, run, after) }
	got := events(`{` + from(start["next"]) + `,"limit":2,"kinds":["tree.changed"]}`)
	assert.Len(t, got["items"], 2)
	assert.InDelta(t, start["next"].(float64)+2, got["next"], 0)

	for args, want := range map[string]string{
		`"limit":0`:                         "event limit must be between 1 and 1000",
		`"kinds":["other"]`:                 "invalid event kind: other",
		`"run":"` + run + `"`:               "events.read requires --run and --after together",
		`"run":"R1","after":"1"`:            "invalid event run id",
		from("one"):                         "invalid event cursor",
		`"run":"` + other + `","after":"1"`: "event run changed",
		from(99):                            "event cursor is ahead of the current sequence",
	} {
		_, refused := send(t, app, "events.read", "", `{`+args+`}`)
		assert.Equal(t, want, refused)
	}
	for range keptEvents {
		app.Select(id)
	}
	res, refused := send(t, app, "events.read", "", `{`+from(1)+`}`)
	assert.Equal(t, "event cursor expired", refused)
	assert.Equal(t, run, res["events"].(map[string]any)["run"])
}
