# agterm-hub

An [agterm](https://github.com/umputun/agterm) companion for working with high-level tasks.

You type what you want done on one page. Each task gets a terminal session of its own with Claude Code in it, and the
page shows what every one of them does, asks and has done. You answer questions, permissions and reviews right there,
and open a session only when you want to see it at work.

- **Tasks.** Write “the search in app is slow, find out why”. A supervisor, itself a Claude, finds the project, starts
  the task there or passes the text on to the task it belongs to. A text typed in an open task goes to that task.
- **Questions in one place.** A question dialog, a permission, a plan to approve or a review in agterm shows as a card
  with its answers. “1 needs you” leads from one to the next.
- **Chats.** Ask about your projects or tasks, and get an answer without starting work.
- **Autopilot.** For one task or all of them: a question gets the answer the agent recommends after ten seconds, unless
  you touch it first.
- **GitHub and GitLab.** The PRs, issues and discussions that need you, each one press away from a task about it.
- **A record.** What was asked, decided and done in each task stays searchable, for you and for your agents.

Everything runs on your Mac. The page is served to this Mac only, and nothing is sent anywhere but by the agents you
already use. Once a day the hub asks GitHub whether there is a new version of it, which a [setting](docs/updates.md)
switches off.

## What you need

- macOS with [agterm](https://github.com/umputun/agterm) 0.50.0 or later
- [Claude Code](https://claude.com/claude-code), logged in. Codex and the Antigravity CLI can work beside it
- `gh` or `glab`, logged in, only for the lists of GitHub and GitLab, whose tabs are not there without them

## Install

```sh
brew install umputun/apps/agterm-hub
agterm-hub open
```

Run `open` in a terminal of agterm. The page says what is missing and what setup adds, and changes nothing before you
press the button. `agterm-hub setup` does the same in the terminal. Setup is a plugin for Claude Code, a skill for
Codex and Antigravity where these are installed, and in agterm a key and a hook that brings the page back after a
restart. Sessions of Claude that are open have to be started again, or they do not get the plugin.

Without Homebrew, take the binary from the [releases](https://github.com/umputun/agterm-hub/releases) or build it with
`make build`, and put it into a folder of your `PATH` before you run `open`.

After that ⌘⇧H in agterm opens the page. Another key is `agterm-hub setup --key ctrl+a>h`. When something
does not work, `agterm-hub doctor` checks all that the hub needs and says what to do.

## The first task

1. Open a session in agterm in a project of yours, a git checkout, or add its folder on the page.
2. Press ⌘⇧H and type what you want done, with the name of the project. Enter sends it.
3. The task shows in the list with its stage, its steps and the time it takes. Click it to read along or to write to it.
4. Its result stays on the page. Read it, and the task moves to Done.

A new task runs in a companion, a session under that of its project, which closes by itself after the result. All
approvals stay yours: the agents ask before what your own rules or settings make them ask for.

| Key | What it does |
|---|---|
| ↑ ↓, ← → | with an empty box: from task to task, from view to view |
| Tab | the next task that waits for you |
| ⌃N | a new task, or a new chat |
| ⌃F | search |
| ⌃O | autopilot for the open task |
| ⌃C | pause, stop or remove it |
| ⌃Z | snooze it |
| ⌃, | settings |

## Settings

⌃, opens them all: which commands start your agents, which model the supervisor has, how long autopilot waits, which
repos to look at, and every text the hub tells the agents. They are kept as plain files in `~/.config/agterm-hub`, see
[settings](docs/settings.md), [texts](docs/texts.md), [updates](docs/updates.md) and
[GitHub and GitLab](docs/forges.md). You can leave it to an agent too: with the skill that setup installs it can
explain each setting, change it and check the result. Another program can [open a task](docs/programs.md) on the page.

## Good to know

- The supervisor and each task are Claude Code sessions on your subscription. The supervisor thinks little by default
  and only sorts what you type. Whether a PR or an issue needs you is judged by a small model, or by plain rules that
  ask nobody: the setting `judge`. Nothing is read at GitHub or GitLab before you open its tab for the first time.
- **Autopilot takes whatever the agent recommends**, also a merge, a push or a delete that it asks you about. It never
  answers a permission prompt. It is off until you switch it on.
- The page is reached with a secret in its address, on `127.0.0.1` only. A program that runs as you could read it, as it
  could read everything else of yours.
- The tasks are kept in `~/Library/Application Support/agterm-hub`.

## Remove it

```sh
agterm-hub setup remove
brew uninstall agterm-hub
```

Your tasks and settings stay in the two folders above until you delete them.

## For developers

`make test`, `make lint`, `make e2e` and `make build`. The rules of the code are in `.claude/rules`.

## License

MIT
