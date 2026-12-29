package sessions

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/umputun/agterm-hub/app/agterm"
)

const (
	claudeName = "claude"
	codexName  = "codex"
	agyName    = "agy"
	ownMode    = "own" // the permission mode of the user's Claude settings
)

var (
	errNoClaude = refused("no command for Claude Code is set. Name the one that starts it in the settings of the hub, such as claude")

	shells   = []string{"sh", "bash", "zsh", "dash", "ksh", "fish"}
	assigned = regexp.MustCompile(`^[A-Za-z_]\w*=`)
	account  = regexp.MustCompile(`^(.*\S)\s*=\s*([/~].*)$`) // a flag can have an equals sign too, but no path behind it
	plain    = regexp.MustCompile(`^[\w@%+=:,./-]+$`)
)

// launcher is a command line that starts Claude Code.
type launcher struct {
	line   string
	name   string // of its program, which is also that of its account
	folder string // config folder of the account
}

// launchers are the commands of the settings that start agents.
type launchers struct {
	claude     []launcher // never empty
	supervisor string     // name of the program of its own command, "" without one
	codex, agy string
	mode       string
}

func (s *Sessions) launchers() (launchers, error) {
	set := s.p.Settings()
	res := launchers{codex: set.Codex, agy: set.Agy, mode: set.PermissionMode, supervisor: nameOf(set.SupervisorCommand)}
	for _, entry := range set.Claude {
		line, folder := entry, "~/.claude"
		if m := account.FindStringSubmatch(entry); m != nil {
			line, folder = m[1], m[2]
		}
		if name := nameOf(line); name != "" {
			res.claude = append(res.claude, launcher{line: line, name: name, folder: s.path(folder)})
		}
	}
	if len(res.claude) == 0 {
		return launchers{}, errNoClaude
	}
	return res, nil
}

// known finds the command of a program. A plain claude can be the program behind any of them and counts as the first.
func (l launchers) known(program string) (launcher, bool) {
	if i := slices.IndexFunc(l.claude, func(own launcher) bool { return own.name == program }); i >= 0 {
		return l.claude[i], true
	}
	return l.claude[0], program == claudeName
}

// isClaude tells whether a program is one of the commands that start Claude Code.
func (l launchers) isClaude(program string) bool {
	_, ok := l.known(program)
	return ok || program != "" && program == l.supervisor
}

// fresh is the Claude command of a session's left pane, the first one when it runs none.
func (l launchers) fresh(node agterm.Session) launcher {
	own, _ := l.known(program(node.Program(agterm.Left)))
	return own
}

// peer is the command that starts the agent of the right pane again, "" when none runs there.
func (l launchers) peer(node agterm.Session) string {
	switch name := program(node.Program(agterm.Right)); {
	case name == "":
		return ""
	case name == codexName || name == nameOf(l.codex):
		return l.codex
	case name == agyName || name == nameOf(l.agy):
		return l.agy
	default:
		if own, ok := l.known(name); ok {
			return l.moded(own.line)
		}
		return ""
	}
}

// moded is a command that starts a Claude in the permission mode of the settings.
func (l launchers) moded(line string) string {
	if l.mode == "" || l.mode == ownMode {
		return line
	}
	return line + " --permission-mode " + quoted(l.mode)
}

// program names what runs in a pane: the program, or the script behind its shell. No other argument counts, since a
// prompt or a path can name an agent too.
func program(args []string) string {
	if len(args) == 0 {
		return ""
	}
	head := filepath.Base(args[0])
	if !slices.Contains(shells, head) || len(args) < 2 {
		return head
	}
	if args[1] == "-c" && len(args) > 2 {
		return nameOf(args[2])
	}
	return filepath.Base(args[1])
}

// nameOf is the program that a command line starts, past what only prepares it, "" for none.
func nameOf(line string) string {
	for word := range strings.FieldsSeq(line) {
		base := filepath.Base(strings.Trim(word, `'"`))
		if base != "env" && base != "exec" && !assigned.MatchString(word) {
			return base
		}
	}
	return ""
}

// quoted makes one word of a text for a shell.
func quoted(text string) string {
	if plain.MatchString(text) {
		return text
	}
	return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'"
}
