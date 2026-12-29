package screen

import (
	"strings"
	"time"
)

// warning is what Claude Code says of a prompt that blocks itself, without the time left.
const warning = "⚠ Claude Code will automatically block this request,\n to avoid holding up an unattended session"

// countdownSlack is how far two reads of one countdown can differ. With more, the next prompt could pass for this one.
const countdownSlack = 2 * time.Second

var (
	countdownText = pattern(`(?m)^( *)⚠\s` + strings.NewReplacer(" ", `\s+`, "TIME", `(?:(\d+)[:m]\s*)?(\d+)s?`).Replace(
		"Claude Code will automatically block this request in TIME, to avoid holding up an unattended session"))
	asksNext  = pattern(`^\s+Do you want to `)
	asksLater = pattern(`\n *Do you want to `)
)

// countdown finds the warning of Claude Code itself in a screen: the one right over the last question, since one in a
// command is not its own. It gives the places of the match and its groups, nil for none.
func (v view) countdown() []int {
	screen := string(v)
	for _, at := range countdownText.FindAllStringSubmatchIndex(screen, -1) {
		rest := screen[at[1]:]
		if next := asksNext.FindStringIndex(rest); len(next) > 0 && !asksLater.MatchString(rest[next[1]:]) {
			return at
		}
	}
	return nil
}

// timeLeft is how long a prompt still waits before it blocks itself, false for one that waits for good.
func (v view) timeLeft() (time.Duration, bool) {
	at := v.countdown()
	if at == nil {
		return 0, false
	}
	var res time.Duration
	if at[4] >= 0 {
		res = seconds(string(v[at[4]:at[5]])) * 60
	}
	return res + seconds(string(v[at[6]:at[7]])), true
}

func seconds(digits string) time.Duration {
	res, err := time.ParseDuration(digits + "s")
	if err != nil {
		return 0
	}
	return res
}

// uncounted is a Claude's screen without the time left, which changes each second.
func (v view) uncounted() view {
	at := v.countdown()
	if at == nil {
		return v
	}
	return v[:at[3]] + warning + v[at[1]:]
}

// dialog is what of a Claude's screen is its dialog, and whether all of it is there.
//
// It starts at the first rule in the first column. Of one taller than its pane that rule is out of sight, and a plan
// has another right over its question, which is no start: what stands over that one is the plan.
func (v view) dialog() (dialog view, whole bool) {
	lines := v.rows()
	tops := edges(lines, "─")
	if len(tops) == 0 {
		return v, false
	}
	top := tops[0]
	if top+1 < len(lines) && strings.TrimSpace(lines[top+1]) == planAsks {
		return v, false
	}
	return view(strings.Join(lines[top:], "\n")), true
}

// waiting is what of a screen of this agent stays the same while its prompt waits: over a Claude's dialog the conversation goes
// on, such as the seconds of a call that runs.
func (a Agent) waiting(v view) view {
	if a.claude() {
		dialog, _ := v.dialog()
		v = dialog.uncounted()
	}
	return view(strings.Trim(string(v), "\n"))
}
