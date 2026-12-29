# Settings

The settings screen has all of them: the button at the right end of the bar, or ⌃, on the page. Each change is saved as
you make it and counts at once. A new supervisor or a new session takes what is about it at its start.

They are kept in `~/.config/agterm-hub/config`, one `name = value` on a line, and only those that differ from what is
built in. You can change that file in an editor as well. The hub reads it again within seconds, and one with an error
leaves the settings as they were: the log says what is wrong with it.

```ini
user-name = Ann
claude = claude, claude-work=~/.claude-work
file-minutes = 15
```

- A list has commas between its values.
- A value stands as it is, with no quotes around it. Quotes in a command are for the shell that runs it.
- A line that starts with `#` is a comment. The settings screen leaves your comments and the order of your lines alone.
- `agterm-hub export FOLDER` writes a settings file with every setting and its built-in value commented out, and all
  texts, for you to read or to copy from.
- `AGTERM_HUB_CONFIG` names another folder than `~/.config/agterm-hub`.
- A project has no settings of its own: a repo you cloned could then change how the hub judges and acts.

What the hub tells the agents can be changed too, see [texts](texts.md).

## All settings

### You

| Setting | Takes | Built in | What it is for |
|---|---|---|---|
| `user-name` | text |  | How the texts for the agents call you. Empty for “the user”. |
| `own-owners` | list |  | Owners left out of the short name of a repo, such as your GitHub account. |

### Agents

| Setting | Takes | Built in | What it is for |
|---|---|---|---|
| `claude` | list | `claude` | Commands that start Claude Code. The first one is for new tasks. Add COMMAND=FOLDER when one uses another config folder than ~/.claude, in quotes when it has a space. |
| `codex` | text | `codex` | Command that starts Codex. |
| `agy` | text | `agy` | Command that starts the Antigravity CLI. |
| `peer-agent` | `true`, `false` | `false` | A new task gets the agent that runs beside Claude in the project’s own session. |
| `permission-mode` | `own`, `default`, `acceptEdits`, `plan`, `auto` | `own` | The mode a new Claude session starts in. Own is the one of your Claude settings. |
| `limits-command` | text |  | A command that prints how much of its week each account has used, as docs/limits.md says. Empty for no limits on the page. |
| `delivered-command` | text |  | A command that runs after a session took a text from the page, as docs/programs.md says. Empty for none. |
| `account-full` | 0 to 100 % | `0` | A new task starts on the next Claude command once the week of the first one is used this far. 0 never switches. |

### Supervisor

| Setting | Takes | Built in | What it is for |
|---|---|---|---|
| `supervisor-command` | text |  | Command that starts the Claude under the page. Empty for that of the session you press the key in, else the first one of Claude Code. |
| `supervisor-model` | text | `opus` | Model of that Claude. Sonnet takes its place while it cannot be used. Empty for the default of the command. |
| `supervisor-effort` | `low`, `medium`, `high` | `low` | How much it thinks. Low is enough to sort what you type and to answer from looks. |

### Projects

| Setting | Takes | Built in | What it is for |
|---|---|---|---|
| `new-projects` | text | `hub` | The workspace in agterm where a project without a session gets one. |
| `skip-workspaces` | list |  | Sessions there get no tasks and give no project its name. |
| `project-folders` | list |  | Git projects, or folders with some in them, that can get tasks too, beside those with an open session. |
| `shown-sources` | list |  | Tasks other programs add stay out of sight until they need you. Those of these sources show from their start. |

### Tasks

| Setting | Takes | Built in | What it is for |
|---|---|---|---|
| `autopilot-seconds` | 3 to 600 s | `10` | How long a question of a task on autopilot stays open before it gets the recommended answer. |
| `file-minutes` | 1 to 1440 min | `5` | How long a completed task you have not opened stays in the list of tasks. |
| `completed-hours` | 1 to 720 h | `24` | How far back Completed lists tasks. A button shows all of them. |
| `chat-agents` | 1 to 30 | `8` | How many chats keep the agent that answered them, by when you last wrote there. |

### GitHub and GitLab

| Setting | Takes | Built in | What it is for |
|---|---|---|---|
| `github-repos` | list |  | Repos to look at, as owner/name. Empty for those of the open sessions. |
| `gitlab-hosts` | list | `gitlab.com` | Hosts that run GitLab. |
| `gitea-hosts` | list |  | Hosts that run Gitea or Forgejo. |
| `checkout-folders` | list |  | Folders with git checkouts, also some levels down. An item whose checkout is there can be started with no session open near it. They are not offered for other tasks. |
| `forge-minutes` | 2 to 1440 min | `10` | How often they are read. A press on the time of the last look reads them at once. |
| `judge` | `claude`, `codex`, `agy`, `jev`, `rules` | `claude` | Who decides whether an item of a public repo at GitHub needs you. The agents read its thread on your subscription, jev is a service of typesafe.ai that needs a key, and rules go by who wrote last and send nothing anywhere. |
| `judge-private` | `same`, `claude`, `codex`, `agy`, `jev`, `rules` | `same` | The same for private repos at GitHub. With jev as the judge, same is claude, so private threads go to jev only when you choose it here. |
| `judge-gitlab` | `same`, `claude`, `codex`, `agy`, `jev`, `rules` | `same` | The same for GitLab. With jev as the judge, same is claude. |
| `judge-models` | list | `claude=haiku` | AGENT=MODEL for each agent that shall not judge with its default model. |
| `jev-key-file` | text |  | Path of a file that holds a key from typesafe.ai and nothing else. jev can be chosen as a judge once the file is there. |
| `hidden-folder` | text |  | Path of a folder where what you hide at GitHub is kept, one file for each repo, shared with other tools. Empty to keep it in the hub. |

With `hidden-folder` the file of a repo is `github.com/OWNER/REPO.json` in that folder. Its object `hidden` has what is
hidden there, and the hub leaves everything else in the file as it is:

```json
{
  "hidden": {
    "issue:12": {
      "hiddenAt": "2026-01-02T15:04:05Z"
    }
  }
}
```

The kinds are `pr`, `issue` and `discussion`, and the time is that of the last change of the item as you saw it. An item
that changed later shows again. The files alone count then: what you hid at GitHub before you named the folder shows
again. What you hide at GitLab always stays in the hub.

### Updates

| Setting | Takes | Built in | What it is for |
|---|---|---|---|
| `look-for-updates` | `true`, `false` | `true` | Asks GitHub once a day for the latest release of agterm-hub. The request says nothing of you or this Mac. |

### Reviews

| Setting | Takes | Built in | What it is for |
|---|---|---|---|
| `summaries` | `true`, `false` | `true` | A Claude without tools writes one or two sentences on the card of a review and of a long command. A draft can only be approved on its card with them. |
| `summary-model` | text | `sonnet` | Model that writes them. Empty for the default of the command. |
