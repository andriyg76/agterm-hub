package screen

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

const (
	emptyBoxColumn = 2 // the chevron and a space, the same in Claude Code and codex
	surveyLines    = 10
	boxLines       = 40
	foldedPaste    = "[Pasted text #"
)

var (
	// agy asks this in place of its box, so no rule of a box is under it
	agySurvey = regexp.MustCompile(`(?m)^ *\[1\] Good +\[2\] Fine +\[3\] Bad +\[0\] Skip *\n[^─]*\z`)
	boxStart  = pattern(`^\s*❯\s*(.*?)\s*$`)
	boxEnd    = pattern(`^\s*[─—-]{10,}\s*$`)
)

// Typing is whether the box of an agent holds a text that was not sent: its caret is past where an empty box has it, or
// a long paste is folded into one mark. A pane with no program in it is not to be asked about.
func (d *Driver) Typing(ctx context.Context, p Pane, agent Agent) (bool, error) {
	caret, err := d.term.Caret(ctx, p)
	if err != nil {
		return false, fmt.Errorf("read the caret: %w", err)
	}
	if caret != emptyBoxColumn {
		if agent != Agy {
			return true, nil
		}
		// the view can be scrolled up to a survey in the conversation, over a box with a text in it
		tail, tailErr := d.term.Tail(ctx, p, surveyLines)
		if tailErr != nil {
			return false, fmt.Errorf("read the end of the pane: %w", tailErr)
		}
		return !agySurvey.MatchString(tail), nil
	}
	v, err := d.view(ctx, p)
	if err != nil {
		return false, err
	}
	return strings.Contains(v.boxed(), foldedPaste), nil
}

// boxed is what stands in the box at the end of a screen.
func (v view) boxed() string {
	rows := v.rows()
	rows = rows[max(0, len(rows)-boxLines):]
	for i, row := range slices.Backward(rows) {
		m := boxStart.FindStringSubmatch(row)
		if m == nil {
			continue
		}
		parts := []string{m[1]}
		for _, ln := range rows[i+1:] {
			if boxEnd.MatchString(ln) {
				break
			}
			parts = append(parts, strings.TrimSpace(ln))
		}
		return words(strings.Join(parts, " "))
	}
	return ""
}
