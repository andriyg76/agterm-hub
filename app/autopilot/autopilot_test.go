package autopilot

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const length = 10

func newClocks() *Clocks { return New(func() time.Duration { return length * time.Second }) }

func running(t *testing.T, c *Clocks, now float64) {
	t.Helper()
	assert.Equal(t, Clock{"q", Running, now + length}, c.Keep(1, "q", true, now))
}

func ask(c *Clocks, what func(turn Turn) bool) (res bool) {
	_ = c.Decide(func(turn Turn) error { res = what(turn); return nil })
	return res
}

func send(c *Clocks, key string, now float64) bool {
	return ask(c, func(turn Turn) bool { return turn.Send(1, key, now) })
}

func answered(c *Clocks) bool { return ask(c, func(turn Turn) bool { return turn.Answered(1) }) }

func TestPick(t *testing.T) {
	tests := []struct {
		name    string
		marks   []bool
		several bool
		want    []int
	}{
		{"the first one is recommended", []bool{true, false}, false, []int{0}},
		{"a later one is", []bool{false, true}, false, []int{1}},
		{"two are", []bool{true, true}, false, []int{0}},
		{"none is", []bool{false, false}, false, []int{}},
		{"no options", nil, false, []int{}},
		{"ticked ones of several", []bool{false, true, true}, true, []int{1, 2}},
		{"nothing ticked of several", []bool{false, false}, true, []int{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, Pick(tt.marks, tt.several)) })
	}
}

func TestClocks_TheTimeStartsOnce(t *testing.T) {
	c := newClocks()
	running(t, c, 100)
	assert.InDelta(t, 100+length, c.Keep(1, "q", true, 105).Until, 0)
}

func TestClocks_AQuestionOfTheUserGetsNoTime(t *testing.T) {
	c := newClocks()
	assert.Equal(t, Clock{"q", Waits, 0}, c.Keep(1, "q", false, 100))
	assert.False(t, send(c, "q", 200))
}

func TestClocks_AnotherQuestionStartsAnew(t *testing.T) {
	c := newClocks()
	running(t, c, 100)
	assert.Equal(t, Clock{"next", Running, 105 + length}, c.Keep(1, "next", true, 105))
	assert.False(t, send(c, "q", 200))
}

func TestClocks_AGapStartsTheTimeAgain(t *testing.T) {
	tests := []struct {
		name      string
		now, want float64
	}{
		{"the next round", 101.5, 100}, {"a slow one", 100 + gapSeconds, 100}, {"after sleep", 500, 500}, {"the time was set back", 50, 50},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newClocks()
			c.Tick(100)
			running(t, c, 100)
			c.Tick(tt.now)
			clock, ok := c.Now(1)
			require.True(t, ok)
			assert.InDelta(t, tt.want+length, clock.Until, 0)
		})
	}
}

func TestClocks_AgainGivesTheFullTime(t *testing.T) {
	c := newClocks()
	c.Again(1, 100)
	_, ok := c.Now(1)
	assert.False(t, ok)
	running(t, c, 100)
	c.Again(1, 105)
	assert.False(t, send(c, "q", 104+length))
	assert.True(t, send(c, "q", 105+length))
}

func TestClocks_AnAnsweredQuestionCannotBeTakenOver(t *testing.T) {
	c := newClocks()
	running(t, c, 100)
	assert.False(t, answered(c))
	require.True(t, send(c, "q", 100+length))
	assert.True(t, answered(c))
	_ = c.Decide(func(turn Turn) error { turn.LetGo(1); return nil })
	assert.True(t, ask(c, func(turn Turn) bool { return turn.Handing(1) }))
	c.Sent(1, 131)
	assert.True(t, answered(c))
	assert.False(t, ask(c, func(turn Turn) bool { return turn.Handing(1) }))
	c.Keep(1, "q", true, 132+goneSeconds)
	assert.False(t, answered(c))
}

func TestClocks_AGivenAnswerDoesNotWaitForATimeThatWasSetBack(t *testing.T) {
	c := newClocks()
	c.Tick(5000)
	running(t, c, 5000)
	require.True(t, send(c, "q", 5030))
	c.Sent(1, 5030)
	c.Tick(100)
	assert.Equal(t, Clock{"q", Failed, 0}, c.Keep(1, "q", true, 101+goneSeconds))
}

func TestClocks_GoesOnOnlyWhileItRuns(t *testing.T) {
	for _, goes := range []bool{true, false} {
		c := newClocks()
		assert.False(t, ask(c, func(turn Turn) bool { return turn.GoesOn(1) }))
		c.Keep(1, "q", goes, 100)
		assert.Equal(t, goes, ask(c, func(turn Turn) bool { return turn.GoesOn(1) }))
		_ = c.Decide(func(turn Turn) error { turn.LetGo(1); return nil })
		_, ok := c.Now(1)
		assert.False(t, ok)
	}
}

func TestClocks_OneAnswerGoesOutOnce(t *testing.T) {
	c := newClocks()
	running(t, c, 100)
	assert.False(t, send(c, "other", 200))
	assert.True(t, send(c, "q", 200))
	assert.False(t, send(c, "q", 200))
}

func TestClocks_AnAnswerOnItsWayIsNotForgotten(t *testing.T) {
	c := newClocks()
	c.Tick(100)
	running(t, c, 100)
	require.True(t, send(c, "q", 200))
	c.Drop(1)
	c.Tick(900)
	assert.Equal(t, Clock{"q", Sending, math.Inf(1)}, c.Keep(1, "next", true, 900))
}

func TestClocks_AfterTheAnswer(t *testing.T) {
	tests := []struct {
		name  string
		given bool
		key   string
		now   float64
		want  State
	}{
		{"it shows as sent until the question is gone", true, "q", 140 + goneSeconds, Sending},
		{"one that does not go away waits for the user", true, "q", 141 + goneSeconds, Failed},
		{"the next question has a clock of its own", true, "next", 141, Running},
		{"a failed one waits for the user", false, "q", 141, Failed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newClocks()
			running(t, c, 100)
			require.True(t, send(c, "q", 120))
			if tt.given {
				c.Sent(1, 140)
			} else {
				c.Fail(1, "q")
			}
			assert.Equal(t, tt.want, c.Keep(1, tt.key, true, tt.now).State)
		})
	}
}

func TestClocks_AFailedAnswerGetsNoSecondTry(t *testing.T) {
	c := newClocks()
	running(t, c, 100)
	require.True(t, send(c, "q", 120))
	c.Fail(1, "another")
	assert.True(t, answered(c))
	c.Fail(1, "q")
	assert.Equal(t, Clock{"q", Failed, 0}, c.Keep(1, "q", true, 145))
	assert.False(t, send(c, "q", 300))
	c.Drop(1)
	_, ok := c.Now(1)
	assert.False(t, ok)
}
