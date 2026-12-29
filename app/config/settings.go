package config

import (
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Settings are the values of the settings file, with the built-in one for each that it does not have.
//
// The tags are all there is to a setting: the file, its template and the settings screen are made from them. `set` is
// the name in the file, `kind` how the screen asks for it (text, number, switch, list, choice), `of` the choices.
type Settings struct {
	UserName  string   `set:"user-name" group:"You" title:"Your name" about:"How the texts for the agents call you. Empty for “the user”."`
	OwnOwners []string `set:"own-owners" group:"You" title:"Your accounts" about:"Owners left out of the short name of a repo, such as your GitHub account."`

	Claude           []string `set:"claude" group:"Agents" title:"Claude Code" default:"claude" about:"Commands that start Claude Code. The first one is for new tasks. Add COMMAND=FOLDER when one uses another config folder than ~/.claude, in quotes when it has a space."`
	Codex            string   `set:"codex" group:"Agents" title:"Codex" default:"codex" about:"Command that starts Codex."`
	Agy              string   `set:"agy" group:"Agents" title:"Antigravity" default:"agy" about:"Command that starts the Antigravity CLI."`
	PeerAgent        bool     `set:"peer-agent" group:"Agents" title:"Second agent" default:"false" about:"A new task gets the agent that runs beside Claude in the project’s own session."`
	PermissionMode   string   `set:"permission-mode" group:"Agents" title:"Permission mode" kind:"choice" of:"own,default,acceptEdits,plan,auto" default:"own" about:"The mode a new Claude session starts in. Own is the one of your Claude settings."`
	LimitsCommand    string   `set:"limits-command" group:"Agents" title:"Weekly limits" about:"A command that prints how much of its week each account has used, as docs/limits.md says. Empty for no limits on the page."`
	DeliveredCommand string   `set:"delivered-command" group:"Agents" title:"After a delivery" about:"A command that runs after a session took a text from the page, as docs/programs.md says. Empty for none."`
	AccountFull      int      `set:"account-full" group:"Agents" title:"Switch accounts at" default:"0" min:"0" max:"100" unit:"%" about:"A new task starts on the next Claude command once the week of the first one is used this far. 0 never switches."`

	SupervisorCommand string `set:"supervisor-command" group:"Supervisor" title:"Command" about:"Command that starts the Claude under the page. Empty for that of the session you press the key in, else the first one of Claude Code."`
	SupervisorModel   string `set:"supervisor-model" group:"Supervisor" title:"Model" default:"opus" about:"Model of that Claude. Sonnet takes its place while it cannot be used. Empty for the default of the command."`
	SupervisorEffort  string `set:"supervisor-effort" group:"Supervisor" title:"Effort" kind:"choice" of:"low,medium,high" default:"low" about:"How much it thinks. Low is enough to sort what you type and to answer from looks."`

	NewProjects    string   `set:"new-projects" group:"Projects" title:"Workspace for new sessions" default:"hub" about:"The workspace in agterm where a project without a session gets one."`
	SkipWorkspaces []string `set:"skip-workspaces" group:"Projects" title:"Workspaces to leave out" about:"Sessions there get no tasks and give no project its name."`
	ProjectFolders []string `set:"project-folders" group:"Projects" title:"More folders" about:"Git projects, or folders with some in them, that can get tasks too, beside those with an open session."`
	ShownSources   []string `set:"shown-sources" group:"Projects" title:"Sources shown at once" about:"Tasks other programs add stay out of sight until they need you. Those of these sources show from their start."`

	AutopilotSeconds int `set:"autopilot-seconds" group:"Tasks" title:"Autopilot waits" default:"10" min:"3" max:"600" unit:"s" about:"How long a question of a task on autopilot stays open before it gets the recommended answer."`
	FileMinutes      int `set:"file-minutes" group:"Tasks" title:"Completed tasks stay" default:"5" min:"1" max:"1440" unit:"min" about:"How long a completed task you have not opened stays in the list of tasks."`
	CompletedHours   int `set:"completed-hours" group:"Tasks" title:"Completed goes back" default:"24" min:"1" max:"720" unit:"h" about:"How far back Completed lists tasks. A button shows all of them."`
	ChatAgents       int `set:"chat-agents" group:"Tasks" title:"Chats kept in mind" default:"8" min:"1" max:"30" about:"How many chats keep the agent that answered them, by when you last wrote there."`

	GithubRepos     []string `set:"github-repos" group:"GitHub and GitLab" title:"GitHub repos" about:"Repos to look at, as owner/name. Empty for those of the open sessions."`
	GitlabHosts     []string `set:"gitlab-hosts" group:"GitHub and GitLab" title:"GitLab hosts" default:"gitlab.com" about:"Hosts that run GitLab."`
	GiteaHosts      []string `set:"gitea-hosts" group:"GitHub and GitLab" title:"Gitea hosts" about:"Hosts that run Gitea or Forgejo."`
	CheckoutFolders []string `set:"checkout-folders" group:"GitHub and GitLab" title:"Look for checkouts in" about:"Folders with git checkouts, also some levels down. An item whose checkout is there can be started with no session open near it. They are not offered for other tasks."`
	ForgeMinutes    int      `set:"forge-minutes" group:"GitHub and GitLab" title:"Look every" default:"10" min:"2" max:"1440" unit:"min" about:"How often they are read. A press on the time of the last look reads them at once."`
	Judge           string   `set:"judge" group:"GitHub and GitLab" title:"Judge" kind:"choice" of:"claude,codex,agy,jev,rules" default:"claude" about:"Who decides whether an item of a public repo at GitHub needs you. The agents read its thread on your subscription, jev is a service of typesafe.ai that needs a key, and rules go by who wrote last and send nothing anywhere."`
	JudgePrivate    string   `set:"judge-private" group:"GitHub and GitLab" title:"Judge of private repos" kind:"choice" of:"same,claude,codex,agy,jev,rules" default:"same" about:"The same for private repos at GitHub. With jev as the judge, same is claude, so private threads go to jev only when you choose it here."`
	JudgeGitlab     string   `set:"judge-gitlab" group:"GitHub and GitLab" title:"Judge of GitLab issues" kind:"choice" of:"same,claude,codex,agy,jev,rules" default:"same" about:"The same for GitLab. With jev as the judge, same is claude."`
	JudgeModels     []string `set:"judge-models" group:"GitHub and GitLab" title:"Models of the judges" default:"claude=haiku" about:"AGENT=MODEL for each agent that shall not judge with its default model."`
	JevKeyFile      string   `set:"jev-key-file" group:"GitHub and GitLab" title:"Key for jev" about:"Path of a file that holds a key from typesafe.ai and nothing else. jev can be chosen as a judge once the file is there."`
	HiddenFolder    string   `set:"hidden-folder" group:"GitHub and GitLab" title:"Hidden items in" about:"Path of a folder where what you hide at GitHub is kept, one file for each repo, shared with other tools. Empty to keep it in the hub."`

	LookForUpdates bool `set:"look-for-updates" group:"Updates" title:"Look for a new version" default:"true" about:"Asks GitHub once a day for the latest release of agterm-hub. The request says nothing of you or this Mac."`

	Summaries    bool   `set:"summaries" group:"Reviews" title:"Say what a review is about" default:"true" about:"A Claude without tools writes one or two sentences on the card of a review and of a long command. A draft can only be approved on its card with them."`
	SummaryModel string `set:"summary-model" group:"Reviews" title:"Model" default:"sonnet" about:"Model that writes them. Empty for the default of the command."`
}

// Option is one setting as the settings screen shows it.
type Option struct {
	Name    string   `json:"name"`
	Group   string   `json:"group"`
	Title   string   `json:"title"`
	About   string   `json:"about"`
	Kind    string   `json:"kind"`
	Unit    string   `json:"unit"`
	Choices []string `json:"choices"`
	Min     int      `json:"min"`
	Max     int      `json:"max"`
	Default string   `json:"default"`
	Value   string   `json:"value"`
	Own     bool     `json:"own"` // it is in the settings file
}

// options are all settings in the order of the struct, with their built-in values.
func options() []Option {
	t := reflect.TypeFor[Settings]()
	res := make([]Option, 0, t.NumField())
	for f := range t.Fields() {
		o := Option{Name: f.Tag.Get("set"), Group: f.Tag.Get("group"), Title: f.Tag.Get("title"), About: f.Tag.Get("about"),
			Kind: f.Tag.Get("kind"), Unit: f.Tag.Get("unit"), Default: f.Tag.Get("default"), Choices: split(f.Tag.Get("of"))}
		if o.Kind == "" {
			o.Kind = map[reflect.Kind]string{reflect.Int: "number", reflect.Bool: "switch", reflect.Slice: "list"}[f.Type.Kind()]
		}
		if o.Kind == "" {
			o.Kind = "text"
		}
		o.Min, _ = strconv.Atoi(f.Tag.Get("min"))
		o.Max, _ = strconv.Atoi(f.Tag.Get("max"))
		o.Value = o.Default
		res = append(res, o)
	}
	return res
}

// clean checks a value and gives it the form the file has.
func (o Option) clean(value string) (string, error) {
	value = strings.TrimSpace(value)
	if strings.ContainsFunc(value, func(r rune) bool { return r < ' ' || r == 0x7f }) {
		return "", fmt.Errorf("%s has to be one line", o.Title)
	}
	// both would begin a value of several lines in the file, and no setting needs one
	if strings.Contains(value, "`") || strings.HasPrefix(value, `"""`) {
		return "", fmt.Errorf(`%s cannot have a backtick in it or begin with """`, o.Title)
	}
	switch o.Kind {
	case "number":
		n, err := strconv.Atoi(value)
		if err != nil || n < o.Min || n > o.Max {
			return "", fmt.Errorf("%s has to be a number from %d to %d", o.Title, o.Min, o.Max)
		}
		return strconv.Itoa(n), nil
	case "switch":
		b, err := strconv.ParseBool(value)
		if err != nil {
			return "", fmt.Errorf("%s is either true or false", o.Title)
		}
		return strconv.FormatBool(b), nil
	case "choice":
		if !slices.Contains(o.Choices, value) {
			return "", fmt.Errorf("%s is one of %s", o.Title, strings.Join(o.Choices, ", "))
		}
	case "list":
		entries := split(value)
		for _, entry := range entries {
			if err := o.takes(entry); err != nil {
				return "", err
			}
		}
		return strings.Join(entries, ", "), nil
	}
	if value == "" {
		return "", nil
	}
	return value, o.takes(value)
}

var (
	repoEntry = regexp.MustCompile(`^\.*[\w-][\w.-]*/\.*[\w-][\w.-]*$`)
	hostEntry = regexp.MustCompile(`^[\w.-]+$`)
)

// takes says what is wrong with a text, or with one entry of a list, that nothing could use.
func (o Option) takes(entry string) error {
	switch o.Name {
	case "claude":
		if line, _ := takeFolder(entry); len(Command(line)) == 0 {
			return fmt.Errorf("%s: no shell can start %q", o.Title, entry)
		}
	case "project-folders", "checkout-folders", "jev-key-file", "hidden-folder":
		if !isFolder(entry) {
			return fmt.Errorf("%s: %q does not begin with / or ~/", o.Title, entry)
		}
	case "github-repos":
		if !repoEntry.MatchString(entry) {
			return fmt.Errorf("%s: %q is no owner/name", o.Title, entry)
		}
	case "gitlab-hosts", "gitea-hosts":
		if !hostEntry.MatchString(entry) {
			return fmt.Errorf("%s: %q is no host such as git.example.com", o.Title, entry)
		}
	}
	return nil
}

// settingsOf puts checked values into a Settings.
func settingsOf(opts []Option) Settings {
	var res Settings
	v := reflect.ValueOf(&res).Elem()
	for i, o := range opts {
		switch f := v.Field(i); f.Kind() {
		case reflect.Int:
			n, _ := strconv.Atoi(o.Value)
			f.SetInt(int64(n))
		case reflect.Bool:
			f.SetBool(o.Value == "true")
		case reflect.Slice:
			f.Set(reflect.ValueOf(split(o.Value)))
		default:
			f.SetString(o.Value)
		}
	}
	return res
}

// split takes a comma separated list apart, without empty parts, never nil.
func split(s string) []string {
	res := []string{}
	for part := range strings.SplitSeq(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			res = append(res, part)
		}
	}
	return res
}
