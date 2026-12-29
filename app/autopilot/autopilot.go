// Package autopilot has the rules and the clocks of the answers given without the user. It knows neither agterm nor the
// record.
//
// A question gets the answer its session recommends once the user left it alone until its clock was over, whatever that
// answer does. The user decides which tasks are on autopilot, and nothing here holds an answer back.
package autopilot

import (
	"math"
	"sync"
	"time"
)

const (
	// how long a question can still show after its answer was given
	goneSeconds = 30
	// without a round for so long the Mac slept or the server was held up, and the user had no time to look
	gapSeconds = 10
)

// State is where the question of a task stands.
type State string

// states of a question
const (
	Running State = "running" // its time runs
	Sending State = "sending" // its answer is on its way, or was given and the question still shows
	Waits   State = "waits"   // it is the user's
	Failed  State = "failed"  // its answer could not be given, so it is the user's
)

// Pick gives the places of the options to take, none when the session is to decide by itself. marks says which options the
// session recommends, in its own order, and with several also which ones it ticked.
func Pick(marks []bool, several bool) []int {
	res := []int{}
	for i, mark := range marks {
		if mark && (several || len(res) == 0) {
			res = append(res, i)
		}
	}
	return res
}

// Clock is where the question of one task stands. Until is the wall time in seconds when a running clock ends, or by when
// a given answer has to show.
type Clock struct {
	Key   string // names the question
	State State
	Until float64
}

// Clocks holds the clock of each task on autopilot. Its lock decides who was first, an answer or the user.
type Clocks struct {
	length func() time.Duration

	mu   sync.Mutex
	all  map[int64]*Clock
	last float64
}

// New makes clocks that run for length, which can change between two questions.
func New(length func() time.Duration) *Clocks {
	return &Clocks{length: length, all: map[int64]*Clock{}}
}

// Tick begins a round. After a gap all times start again. now is wall time, since the monotonic one stands still in sleep.
func (c *Clocks) Tick(now float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if gap := now - c.last; c.last != 0 && (gap < 0 || gap > gapSeconds) {
		for _, clock := range c.all {
			switch {
			case clock.State == Running:
				clock.Until = c.end(now)
			case clock.State == Sending && !clock.handing():
				clock.Until = now + goneSeconds
			}
		}
	}
	c.last = now
}

// Keep gives the clock of a task's question after this round, a new one when the question is another one. goes is whether
// a new one may run.
func (c *Clocks) Keep(task int64, key string, goes bool, now float64) Clock {
	c.mu.Lock()
	defer c.mu.Unlock()
	clock := c.all[task]
	switch {
	case clock == nil || clock.Key != key && !clock.handing():
		clock = &Clock{Key: key, State: Waits}
		if goes {
			clock.State, clock.Until = Running, c.end(now)
		}
		c.all[task] = clock
	case clock.State == Sending && now > clock.Until:
		clock.State, clock.Until = Failed, 0
	}
	return *clock
}

// Drop forgets the clock of a task that asks nothing autopilot may answer.
func (c *Clocks) Drop(task int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if clock := c.all[task]; clock != nil && !clock.handing() {
		delete(c.all, task)
	}
}

// Again gives a running clock its full time.
func (c *Clocks) Again(task int64, now float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if clock := c.all[task]; clock != nil && clock.State == Running {
		clock.Until = c.end(now)
	}
}

// Now is the clock of a task as it stands, false without one.
func (c *Clocks) Now(task int64) (Clock, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if clock := c.all[task]; clock != nil {
		return *clock, true
	}
	return Clock{}, false
}

// Sent ends what Send began. A question that is still there some time after its answer was given waits for the user.
func (c *Clocks) Sent(task int64, now float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if clock := c.all[task]; clock != nil && clock.handing() {
		clock.Until = now + goneSeconds
	}
}

// Fail has a question wait for the user whose answer could not be given.
func (c *Clocks) Fail(task int64, key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if clock := c.all[task]; clock != nil && clock.Key == key {
		clock.State, clock.Until = Failed, 0
	}
}

// Decide runs what depends on who was first, an answer or the user, while no clock changes. It must be short, and may only
// use the clocks through turn.
func (c *Clocks) Decide(what func(turn Turn) error) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return what(Turn{clocks: c})
}

// Turn is the clocks inside Decide.
type Turn struct{ clocks *Clocks }

// Handing tells whether an answer to the task is on its way right now.
func (t Turn) Handing(task int64) bool {
	clock := t.clocks.all[task]
	return clock != nil && clock.handing()
}

// Answered tells whether it is too late to take the question of the task over.
func (t Turn) Answered(task int64) bool {
	clock := t.clocks.all[task]
	return clock != nil && clock.State == Sending
}

// GoesOn tells whether the question of the task is to be answered without the user, or just was.
func (t Turn) GoesOn(task int64) bool {
	clock := t.clocks.all[task]
	return clock != nil && (clock.State == Running || clock.State == Sending)
}

// LetGo ends the clock of a question that waits for the user from now on, unless its answer is out.
func (t Turn) LetGo(task int64) {
	if !t.Answered(task) {
		delete(t.clocks.all, task)
	}
}

// Send marks the answer to this very question as on its way, false when its time is not over. The user can have opened
// the task since the round that found it over.
func (t Turn) Send(task int64, key string, now float64) bool {
	clock := t.clocks.all[task]
	if clock == nil || clock.Key != key || clock.State != Running || now < clock.Until {
		return false
	}
	clock.State, clock.Until = Sending, math.Inf(1)
	return true
}

func (c *Clocks) end(now float64) float64 { return now + c.length().Seconds() }

// handing tells whether the answer is on its way and has not arrived.
func (c *Clock) handing() bool { return c.State == Sending && math.IsInf(c.Until, 1) }
