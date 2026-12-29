# Updates

Once a day the hub asks GitHub for its latest release, and an hour later again when it could not be reached. A dot on
the settings button of the page then says that there is one, and a press there, or ⌃I, shows what is new. ⌃, still
opens the settings at once.

- **Installed with Homebrew**: Update runs `brew update` and `brew upgrade --cask umputun/apps/agterm-hub`.
- **Installed in another way**: the page shows the command that puts the new program in the place of the old one.
- `look-for-updates = false` in the [settings](settings.md) switches the look off. The request holds nothing of you or
  this Mac: it is the public address of the latest release, as anybody can open it.
- A build of your own, which has no release number, never looks and never replaces itself.

## The new version takes over by itself

It does not matter how the new program got there: `brew upgrade` in a terminal does the same. The hub sees that the
program at its path is a newer release and waits until nothing is on its way: a text, an answer being typed into a
session, a session that is being opened, a card on the page you have begun to fill in, an open dialog, a text in the
settings you did not save. It also waits for a minute after you typed something, and while the settings file has an error,
with which the new version could not start. Then it goes on as the new version, in a second or two.

Your tasks and their sessions go on, and so do the supervisor and the questions that wait for you. The page is loaded
anew where you were. A supervisor that is at work at that moment keeps its rules until you press the key of the hub the
next time.

The key of the hub starts the new version at once, unless something is on its way. An older version, or a build that is
no release, never takes over by itself. `agterm-hub restart` starts what is there in any case.

## The plugin and the skills

After an update the hub renews what `agterm-hub setup` installed: its plugin for Claude Code and its skills for the other
agents. Open sessions get the new plugin once they are started again. It adds nothing you took out, and it does not touch
the key and the start hook in the files of agterm.

A file you have changed stays as you made it, and the page and `agterm-hub doctor` say so when the hub has a newer one.
Keep mine ends that note until the next change. To get the new one, delete yours and run `agterm-hub setup`. Only
`plugin.json` and `marketplace.json` are written each time, since they have the version by which Claude Code takes the others.

A [text](texts.md) of your own stays in use too, and the page shows what is new in the built-in one.
