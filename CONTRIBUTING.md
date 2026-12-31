# Contributing to agterm-hub

## Before you start

If this is your first pull request here, please write first and wait for a reply before you write code. Some ideas do not
fit where the project goes, and it is cheaper to find that out before the work than after it.

- **A feature, an idea or a question** goes to [Discussions](https://github.com/umputun/agterm-hub/discussions). Say which
  problem you ran into and why what is there does not solve it. A list of flags or settings you would like does not
  answer that.
- **A bug** goes to [Issues](https://github.com/umputun/agterm-hub/issues). Say what you did, what you expected and what
  happened, and add the output of `agterm-hub doctor`. Look through that output first: it names folders of your Mac.

Check that what you want is not there yet. Much of the hub is made to be changed without code:

- [Settings](docs/settings.md) say which agents start, where tasks can run and what needs you.
- [Prompts](docs/texts.md) are all the texts the hub tells the agents. Each one can be replaced by a file of yours.
- [Scripts](docs/programs.md) of your own can bring a task to the front or put a session into the hub.

[docs/backlog](docs/backlog) lists the gaps that are known.

## Is it worth it?

Weigh what a feature adds against the code it brings with it.

- **Does it help most users, or one setup?** Nothing here works for one person's setup only. What differs from person to
  person is a setting with a default that works for a new user, or a prompt that can be replaced.
- **Does it belong in the hub or in agterm?** Terminals, panes, sessions and reviews are agterm's. A problem with one of
  them belongs in [agterm](https://github.com/umputun/agterm/issues), and the hub does not work around it.
- **Does it change what the hub is?** The hub is for one user on one Mac, and it has no service behind it. It gives work
  to agents and shows how far each task is. It is not a terminal, not a project tracker for teams, and not an agent.
- **Is the code proportional to the value?** Several hundred lines for something few people need are hard to accept.

## Development setup

You need macOS, the Go version of [go.mod](go.mod) and
[golangci-lint](https://golangci-lint.run). To try your build by hand you also need agterm and Claude Code.

| Command | What it does |
|---|---|
| `make build` | builds `.bin/agterm-hub` |
| `make test` | unit tests with the race detector |
| `make lint` | the linter |
| `make e2e-install` | needed once before `make e2e`: gets a WebKit for the tests, about 200 MB |
| `make e2e` | tests of the page, against a stand-in for agterm |

`make test`, `make lint` and `make e2e` must pass before you send a pull request. The tests need neither agterm nor
Claude Code and never touch your own tasks or settings.

## The rules of the code

They are short, and they hold for people and agents alike:

- [layout.md](.claude/rules/layout.md) says which package does what and what it may import. Read it before you add a file.
- [go.md](.claude/rules/go.md) says how the Go code and its tests are written.
- [public.md](.claude/rules/public.md) says what may never be in this repo. Test data is always made up: no copy of a
  real transcript, screen or review, and no names from your own work.

A change to a setting, a prompt or a command also changes its page in `docs/`, and the skill in `app/setup/files` when
that names it.

## AI-assisted contributions

They are welcome, and much of the hub is written that way. The same rules hold for them:

- Read your own diff before you send it, whoever wrote it.
- Understand every line and be able to explain it. "The AI wrote it" is no answer in a review.
- Look for security problems. The hub starts programs and answers questions of agents, so a mistake here can run a
  command nobody approved.
- Keep a pull request to one topic and to a size that a person can review. Send unrelated cleanup separately.
- Write commit messages and descriptions that say something specific.

A pull request may be closed without a long discussion when it is unreviewed output, when its tests or the linter fail,
when it ignores the rules after they were pointed out, or when nobody answers the review.

## Issues and pull requests

Each one has to answer two questions:

1. **What is the problem?** Say what exactly is broken, missing or awkward. "It would be nice to have X" is no problem.
2. **How does this solve it?** Say why this is the right fix, and how it reaches the cause.

A pull request that changes the page needs a picture of it, taken with made-up tasks.
