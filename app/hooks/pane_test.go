package hooks

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/umputun/agterm-hub/app/store"
	"github.com/umputun/agterm-hub/app/transcript"
)

func (e *env) busy() float64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	if p := e.panes["P1"]; p != nil {
		return p.Busy
	}
	return 0
}

func TestBroker_ATurnIsMarkedFromItsPromptToItsEnd(t *testing.T) {
	now := store.Now()
	tests := []struct {
		name string
		ev   Event
		busy bool
	}{
		{"stop", event(Stop, now, nil), false},
		{"a waiter of the stop alone", event(Wait, now, fields{"hook_event_name": "Stop"}), false},
		{"startup", event(SessionStart, now, fields{"source": "startup"}), false},
		{"clear", event(SessionStart, now, fields{"source": "clear", "session_id": "C2"}), false},
		{"resume", event(SessionStart, now, fields{"source": "resume"}), false},
		{"compaction in the middle of a turn", event(SessionStart, now, fields{"source": "compact"}), true},
		{"a waiter of a compaction", event(Wait, now, fields{"hook_event_name": "SessionStart", "source": "compact"}), true},
		{"a tool call", event(ToolDone, now, nil), true},
		{"an interrupt", event(Interrupt, now, nil), true},
		{"the end of a subagent", event(Stop, now, fields{"agent_id": "a1"}), true},
		{"a stop from before the prompt", event(Stop, now-20, nil), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newEnv(t)
			e.tell(event(Prompt, now-10, nil))
			require.InDelta(t, now-10, e.busy(), 0.001)
			l := e.open(tt.ev)
			defer l.Close()
			if tt.ev.Hook == Wait {
				e.listens(true)
			} else {
				l.reply()
			}
			assert.Equal(t, tt.busy, e.busy() != 0)
		})
	}
}

func TestBroker_AToolCallMarksATurnWhosePromptWasMissed(t *testing.T) {
	e := newEnv(t)
	e.tell(event(ToolDone, 0, nil))
	assert.NotZero(t, e.busy())
}

func TestBroker_AClockSetBackDoesNotHoldATurnForGood(t *testing.T) {
	e := newEnv(t)
	now := store.Now()
	e.tell(event(Prompt, now+3600, nil))
	e.tell(event(Stop, now, nil))
	assert.Zero(t, e.busy())
}

func TestBroker_AClearedConversationIsLeftAtOnce(t *testing.T) {
	e := newEnv(t)
	now := store.Now()
	e.tell(event(Prompt, now-10, nil))
	e.tell(event(SessionStart, now, fields{"source": "clear", "session_id": "C2"}))
	assert.Equal(t, "/logs/C2.jsonl", e.Log("P1"))
	e.tell(event(Stop, now-5, nil))
	assert.Equal(t, "/logs/C2.jsonl", e.Log("P1"), "that event is older")
	e.tell(event(ToolDone, now+1, fields{"agent_id": "a1"}))
	assert.Equal(t, "/logs/C2.jsonl", e.Log("P1"), "a subagent outlives its conversation")
	e.tell(event(Prompt, now+2, fields{"session_id": "C2", "transcript_path": "/logs/worktree/C2.jsonl"}))
	assert.Equal(t, "/logs/worktree/C2.jsonl", e.Log("P1"))
	assert.Empty(t, e.Log("P9"))
}

func TestBroker_Takes(t *testing.T) {
	now := store.Now()
	ended := func(at float64) transcript.Turn { return transcript.Turn{State: transcript.Ended, Ended: at} }
	tests := []struct {
		name    string
		listens bool
		prompt  float64
		turn    transcript.Turn
		want    bool
	}{
		{"a turn that runs, without a waiter", false, 0, transcript.Turn{State: transcript.Running}, true},
		{"an idle session that listens", true, 0, ended(now - 60), true},
		{"an idle session that does not listen", false, 0, ended(now - 60), false},
		{"a turn that is not in the log yet", false, now - 3, ended(now - 60), true},
		{"the same one beside a waiter", true, now - 3, ended(now - 60), true},
		{"a mark of the turn that was cut off", true, now - 20, transcript.Turn{State: transcript.Stopped, Ended: now - 5}, false},
		{"a turn that never came into the log", true, now - 40, ended(now - 60), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newEnv(t)
			e.tell(event(Stop, now-60, nil))
			if tt.prompt != 0 {
				e.tell(event(Prompt, tt.prompt, nil))
			}
			if tt.listens {
				defer e.waits(now - 60).Close()
			}
			assert.Equal(t, tt.want, e.Takes("P1", tt.turn))
		})
	}
	e := newEnv(t)
	assert.False(t, e.Takes("P1", ended(1)))
	assert.True(t, e.Takes("P1", transcript.Turn{State: transcript.Running}))
}

func TestBroker_ATextTypedAfterATurnWasCutOffWakesTheSession(t *testing.T) {
	now := store.Now()
	cut := transcript.Turn{State: transcript.Stopped, Ended: now - 5}
	e := newEnv(t)
	e.tell(event(Prompt, now-20, nil))
	assert.False(t, e.CutOff("P1", cut, now), "nothing listens")
	l := e.waits(now - 21)
	defer l.Close()

	assert.False(t, e.CutOff("P1", cut, now-6), "it was typed before")
	assert.False(t, e.CutOff("P1", transcript.Turn{State: transcript.Ended, Ended: now - 5}, now))
	assert.False(t, e.CutOff("P1", transcript.Turn{State: transcript.Stopped, Ended: now - 30}, now), "the mark is that of a newer turn")
	assert.False(t, e.CutOff("P9", cut, now))
	e.Deliver("P1", true)
	e.Deliver("P9", true)
	assert.NotZero(t, e.busy(), "nothing was found to be cut off")

	require.True(t, e.CutOff("P1", cut, now))
	e.post("by itself")
	assert.NotZero(t, e.busy(), "other mail starts nothing")
	e.Deliver("P1", true)
	assert.Contains(t, l.reply().Stderr, "by itself")
	l.got()
	assert.Greater(t, e.busy(), now-1, "the turn it wakes is marked")
}

func TestBroker_AWakeLeavesATurnThatBeganMeanwhile(t *testing.T) {
	now := store.Now()
	e := newEnv(t)
	e.tell(event(Prompt, now-20, nil))
	defer e.waits(now - 21).Close()
	require.True(t, e.CutOff("P1", transcript.Turn{State: transcript.Stopped, Ended: now - 5}, now))
	e.tell(event(Prompt, now, nil))
	e.Deliver("P1", true)
	assert.NotZero(t, e.busy())
}

func TestBroker_Status(t *testing.T) {
	now := store.Now()
	bash := func(hook string, more fields) Event { return bash(hook, now, "make", more) }
	agent := fields{"agent_id": "a1"}
	tests := []struct {
		name   string
		events []Event
		want   string
	}{
		{"unknown", nil, ""},
		{"started", []Event{event(SessionStart, now, fields{"source": "startup"})}, statusIdle},
		{"at work", []Event{event(Prompt, now, nil)}, statusActive},
		{"done", []Event{event(Prompt, now, nil), event(Stop, now, nil)}, statusCompleted},
		{"done while a subagent works", []Event{event(Stop, now, fields{"background_tasks": []fields{{"id": "a1"}}})}, statusActive},
		{"compacted", []Event{event(Prompt, now, nil), event(SessionStart, now, fields{"source": "compact"})}, statusActive},
		{"interrupted", []Event{event(Prompt, now, nil), event(Interrupt, now, nil)}, statusIdle},
		{"asks", []Event{event(Prompt, now, nil), bash(Permission, nil)}, statusBlocked},
		{"allowed", []Event{bash(Permission, nil), bash(ToolDone, nil)}, statusActive},
		{"refused", []Event{bash(Permission, nil), bash(ToolFailed, nil)}, statusActive},
		{"a subagent works beside its question", []Event{bash(Permission, nil), bash(ToolDone, agent)}, statusBlocked},
		{"a subagent asks", []Event{event(Stop, now, nil), bash(Permission, agent)}, statusBlocked},
		{"a subagent was allowed", []Event{event(Stop, now, nil), bash(Permission, agent), bash(ToolDone, agent)}, statusActive},
		{"a subagent wakes an idle one", []Event{event(SessionStart, now, nil), bash(ToolDone, agent)}, statusActive},
		{"a subagent of a finished turn", []Event{event(Stop, now, nil), bash(ToolDone, agent)}, statusCompleted},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newEnv(t)
			for _, ev := range tt.events {
				e.tell(ev)
			}
			right := event(Prompt, now, fields{"session_id": "C9"})
			right.PaneID, right.Slot = "P9", "right"
			e.tell(right)
			assert.Equal(t, tt.want, e.Status("S1"))
			assert.Empty(t, e.Status("S9"))
		})
	}
}
