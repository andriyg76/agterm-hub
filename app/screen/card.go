package screen

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	commandHead = "Command"
	endHead     = "End of the command"
	reasonHead  = "Why it asks"
	allowAsk    = "Allow this command?"
)

var (
	cutRow = pattern(`^\s*↑ (\d+) more lines?\s*$`)
	// what the last rows of a prompt say, each hint as it was measured, so that a notice beside them is not taken for one
	hint = `(?:tab to amend|enter to confirm|esc to cancel|press enter to confirm or esc to cancel|ctrl\+x r to report unwanted prompt` +
		`|ctrl\+x ctrl\+k twice to stop background agents|ctrl\+g to edit in [^·]+ · [^\s]+\.md)`
	footRow      = pattern(`(?i)^` + hint + `(?: · ` + hint + `)*$`)
	hookSettings = pattern(`(?m)^( │ Hook \w+:[^\s]+ requires confirmation(?s:.)*?)(?:\n │)? \[settings\]\n settings\.json to update hooks$`)
	barRow       = regexp.MustCompile(`^ │(?: |$)`) // before each row of a reason and of most commands
	menuBar      = regexp.MustCompile(`^ *│(?: |$)`)
	menuStart    = regexp.MustCompile(`^ *│?`)
	reportHint   = pattern(`\s{2,}ctrl\+x r to report unwanted prompt$`)
	bashRow      = regexp.MustCompile(`^ Bash command(?: · (from the .+ agent))?$`)
	blankRows    = regexp.MustCompile(`\n{3,}`)
)

func isBarred(row string) bool { return barRow.MatchString(row) }

// withoutBars is rows of a dialog without the bar or the one space before each.
func withoutBars(rows []string) string {
	res := make([]string, 0, len(rows))
	for _, ln := range rows {
		if isBarred(ln) {
			res = append(res, skip(ln, 3))
			continue
		}
		res = append(res, strings.TrimPrefix(ln, " "))
	}
	return strings.Join(res, "\n")
}

// blockText is the rows of a block between two rules. Claude Code sets the bars before all of its rows or before none,
// also before the only row of some commands.
func blockText(rows []string) string {
	if !slices.ContainsFunc(rows, func(ln string) bool { return !isBarred(ln) }) {
		return withoutBars(rows)
	}
	res := make([]string, 0, len(rows))
	for _, ln := range rows {
		res = append(res, strings.TrimPrefix(ln, " "))
	}
	return strings.Join(res, "\n")
}

// prose is the rows a dialog says in words as one part, none for blank ones.
func prose(rows []string, head string) []CardPart {
	text := strings.Trim(dedent(withoutBars(rows)), "\n")
	if text == "" {
		return nil
	}
	return []CardPart{{Kind: "text", Head: head, Text: text}}
}

// reason is the rows between the block of a dialog and its question, without where a hook that asked is set up.
func reason(rows []string, head string) []CardPart {
	return prose(strings.Split(hookSettings.ReplaceAllString(strings.Join(rows, "\n"), "$1"), "\n"), head)
}

// unwrapped joins the rows of a dialog's own prose that only the width of its pane had cut.
func unwrapped(rows []string, width int) []string {
	var res []string
	before := ""
	for i, row := range rows {
		text := menuBar.ReplaceAllString(row, "")
		// an app of the list is a row of its own
		alike := i > 0 && menuStart.FindString(row) == menuStart.FindString(before) && !strings.HasPrefix(strings.TrimSpace(text), "◉")
		joined := alike && cutByWidth(before, text, width)
		before = row
		if joined {
			res[len(res)-1] += " " + strings.TrimSpace(text)
			continue
		}
		res = append(res, row)
	}
	return res
}

// menuCard is the first row and the other rows of a Claude Code menu, from those above its options. What stands behind
// bars there are the words of the session.
func menuCard(rows []string) *Card {
	tops := edges(rows, "─")
	if len(tops) != 1 {
		return nil
	}
	rows = unwrapped(rows[tops[0]+1:], size(rows[tops[0]]))
	for len(rows) > 0 && blank(rows[0]) {
		rows = rows[1:]
	}
	if len(rows) == 0 || slices.ContainsFunc(rows, func(ln string) bool { return strings.HasPrefix(ln, "╌") }) {
		return nil
	}
	res := &Card{Ask: strings.TrimSpace(rows[0])}
	for i := 1; i < len(rows); {
		said, end := menuBar.MatchString(rows[i]), i
		var block []string
		for ; end < len(rows) && menuBar.MatchString(rows[end]) == said; end++ {
			block = append(block, menuBar.ReplaceAllString(rows[end], ""))
		}
		i = end
		text := strings.Trim(dedent(strings.Join(block, "\n")), "\n")
		if text == "" {
			continue
		}
		if said {
			text = "Claude says: " + text
		} else {
			text = blankRows.ReplaceAllString(text, "\n\n")
		}
		res.Parts = append(res.Parts, CardPart{Kind: "text", Text: text})
	}
	return res
}

// claudeCard is a dialog of Claude Code from its rows above the options, nil for one that cannot be split with
// certainty.
func claudeCard(rows []string, cut bool) *Card {
	asked := len(rows)
	for i, ln := range rows {
		if asksRow.MatchString(ln) {
			asked = i
		}
	}
	asks := make([]string, 0, 1)
	for _, ln := range rows[asked:] {
		asks = append(asks, strings.TrimSpace(ln))
	}
	ask, rows := strings.Join(asks, "\n"), rows[:asked]
	// a plan has one more rule, right above its question
	plan := ask != "" && len(rows) > 0 && isEdge(rows[len(rows)-1], "─")
	if plan {
		rows = rows[:len(rows)-1]
	}
	var warned []CardPart
	if above, ok := strings.CutSuffix(strings.TrimRight(strings.Join(rows, "\n"), "\n"), "\n "+warning); ok {
		warned = []CardPart{{Kind: "warning", Text: strings.Replace(warning, "\n ", "\n", 1)}}
		rows = strings.Split(above, "\n")
	}
	tops := edges(rows, "─")
	if cut {
		if len(tops) > 0 {
			return nil
		}
		return cutCard(rows, ask, warned)
	}
	if len(tops) != 1 {
		return nil
	}
	return wholeCard(rows[tops[0]+1:], ask, plan, warned)
}

// cutCard is a command whose start is out of sight.
func cutCard(rows []string, ask string, warned []CardPart) *Card {
	dashes := edges(rows, "╌")
	if len(dashes) != 1 || ask != permissionAsks {
		return nil
	}
	tail := rows[:dashes[0]]
	if len(tail) == 0 || slices.ContainsFunc(tail, func(ln string) bool { return !isBarred(ln) }) {
		return nil
	}
	parts := []CardPart{{Kind: "command", Head: endHead, Text: withoutBars(tail)}}
	parts = append(parts, reason(rows[dashes[0]+1:], reasonHead)...)
	return &Card{Ask: allowAsk, Parts: append(parts, warned...)}
}

// wholeCard is a dialog from its rows under the first rule: a header, what it is about, a block between two dashed
// rules, and why it asks.
func wholeCard(rows []string, ask string, plan bool, warned []CardPart) *Card {
	dashes := edges(rows, "╌")
	if len(dashes) != 0 && len(dashes) != 2 || !strings.HasSuffix(ask, "?") {
		return nil
	}
	first, last := len(rows), len(rows)
	var block string
	if len(dashes) == 2 {
		first, last = dashes[0], dashes[1]
		block = blockText(rows[first+1 : last])
	}
	if first == 0 {
		return nil
	}
	after := rows[min(last+1, len(rows)):]
	head := reportHint.ReplaceAllString(rows[0], "") // the prompt of a subagent names a key in its header
	about := rows[1:first]
	bash := bashRow.FindStringSubmatch(head)
	if bash == nil {
		parts := prose(append([]string{head}, about...), "")
		if len(dashes) > 0 {
			parts = append(parts, CardPart{Kind: blockKind(head, plan), Text: block})
		}
		parts = append(parts, reason(after, "")...)
		return &Card{Ask: ask, Parts: append(parts, warned...)}
	}
	if len(dashes) == 0 {
		return nil
	}
	if ask == permissionAsks {
		ask = allowAsk
	}
	var parts []CardPart
	if bash[1] != "" {
		parts = append(parts, CardPart{Kind: "text", Text: bash[1]})
	}
	for _, said := range prose(about, "") {
		said.Text = "Claude says: " + said.Text
		parts = append(parts, said)
	}
	parts = append(parts, CardPart{Kind: "command", Head: commandHead, Text: block})
	parts = append(parts, reason(after, reasonHead)...)
	return &Card{Ask: ask, Parts: append(parts, warned...)}
}

func blockKind(head string, plan bool) string {
	switch {
	case plan:
		return "plan"
	case head == " Edit file":
		return "edit"
	}
	return "command"
}

// codexCard is a command codex asks for. An edit has its lines in the conversation above and gets none.
func codexCard(rows []string) *Card {
	ask, run := -1, -1
	for i, ln := range rows {
		switch {
		case asksRow.MatchString(ln):
			if ask >= 0 {
				return nil
			}
			ask = i
		case ask >= 0 && strings.HasPrefix(ln, "  $ "):
			if run >= 0 {
				return nil
			}
			run = i
		}
	}
	if run < 0 || strings.TrimSpace(rows[ask]) != codexRuns {
		return nil
	}
	command := make([]string, 0, len(rows)-run)
	for _, ln := range rows[run:] {
		command = append(command, strings.TrimPrefix(ln, "  "))
	}
	parts := prose(rows[ask+1:run], "")
	return &Card{Ask: codexRuns, Parts: append(parts, CardPart{Kind: "command", Head: commandHead, Text: strings.Join(command, "\n")})}
}

// card is the screen of a prompt of this agent as the parts the page shows, nil for one it cannot split with certainty.
//
// Rows are joined only in the prose of a menu: a wrap looks like a line end.
func (a Agent) card(v view, offered []choice) *Card {
	lines := rowsOf(strings.Trim(string(v), "\n"))
	first := firstOption(lines)
	menu := offered[0].key == toMark
	if _, err := strconv.Atoi(offered[0].key); first < 0 || !menu && err != nil {
		return nil
	}
	labels, end, ok := labelsOf(lines, first, offered, menu)
	if !ok {
		return nil
	}
	foot := make([]string, 0, 3)
	for _, ln := range lines[end:] {
		if !blank(ln) {
			foot = append(foot, strings.TrimSpace(ln))
		}
	}
	hidden, foot := hiddenRows(foot)
	if !footRow.MatchString(strings.Join(foot, " ")) {
		return nil
	}
	above := make([]string, 0, first)
	for _, ln := range lines[:first] {
		above = append(above, trimRight(ln))
	}
	for len(above) > 0 && above[len(above)-1] == "" {
		above = above[:len(above)-1]
	}
	var res *Card
	switch {
	case menu && hidden == 0 && a.claude():
		res = menuCard(above)
	case !menu && a.claude():
		res = claudeCard(above, hidden > 0)
	case !menu:
		res = codexCard(above)
	}
	if res == nil {
		return nil
	}
	res.Labels, res.Hidden = labels, hidden
	if res.Parts == nil {
		res.Parts = []CardPart{}
	}
	return res
}

// hiddenRows takes the row that says how much of a prompt its pane hides off the ones under its options.
func hiddenRows(foot []string) (hidden int, rest []string) {
	if len(foot) == 0 {
		return 0, foot
	}
	m := cutRow.FindStringSubmatch(foot[0])
	if m == nil {
		return 0, foot
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return 0, foot
	}
	return n, foot[1:]
}

// labelsOf are the options, the wrapped ones whole, and the row after the last one. It is false when something else
// stands between them.
func labelsOf(lines []string, first int, offered []choice, menu bool) (labels []string, end int, ok bool) {
	labels = make([]string, 0, len(offered))
	for _, o := range offered {
		labels = append(labels, o.label)
	}
	if menu {
		return labels, first + len(offered) - 1, true
	}
	top, _ := numberedOf(lines[first])
	end = first
	n := 0
	for i := first; i < len(lines); i++ {
		row, isNumbered := numberedOf(lines[i])
		if !isNumbered || row.at != top.at {
			continue
		}
		if i != end || n == len(labels) {
			return nil, 0, false
		}
		// the rest of a wrapped option starts under its first word
		for end = i + 1; end < len(lines) && !blank(lines[end]) && indentOf(lines[end]) == row.textAt; end++ {
			labels[n] += "\n" + strings.TrimSpace(lines[end])
		}
		n++
	}
	return labels, end, true
}
