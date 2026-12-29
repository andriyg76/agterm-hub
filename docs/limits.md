# Weekly limits

The hub does not know how much of its week an account has used. A command of yours can tell it: name it in the setting
`limits-command`. The hub then has a gauge in its bar, and a new task can start on another account once the week of the
first one is full.

## When it runs

- when you open the gauge
- when a new task gets its session, but only with more than one command in `claude` and with `account-full` above 0

It runs in `/bin/sh` and has 10 seconds. Read the numbers from a file when a server takes longer. When it ends with an
error, the gauge shows the last line it wrote to its error output, and a new task starts on the account of its project.

## What it prints

One JSON object:

```json
{
  "accounts": [
    {"name": "claude", "used": 97.5, "resets": 1798909200, "read": 1798545600},
    {"name": "claude2", "used": 12, "resets": 1799082000, "read": 1798545540},
    {"name": "codex", "error": "not logged in"}
  ]
}
```

| Field | Meaning |
|---|---|
| `name` | the account. For Claude Code it is the name of the program in the setting `claude`, without its folder: `claude2` for `/opt/bin/claude2=~/.claude2`. Any other name is only shown |
| `used` | percent of the week that is used, from 0 to 100 |
| `resets` | when the week ends, in seconds since 1970 |
| `read` | when the number was read, in seconds since 1970. Without it the number counts as unknown |
| `error` | why there is no number. It goes into the log of the hub |

Leave out what is not known. The page shows the accounts in the order they are printed.

## Which account a new task gets

It stays on the account of its project while that one is used less than `account-full` percent, and also when nobody
knows its number. Else it gets the first command in `claude` whose number is known and below that. When there is none,
it stays. An account whose week is over counts as unused. A task that goes on after a pause keeps its account, since its
conversation lies there.
