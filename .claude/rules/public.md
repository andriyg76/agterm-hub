# This repo is public

Its history too, from the first commit.

- No person's name, account, machine, address, home folder or project of anyone but this repo itself, not in code, tests,
  comments, docs, pictures or commit messages. The user is "the user" in every text.
- Test data is made up. Never a copy or an edited copy of a real transcript, screen, review or record. Names in it are
  plain: `app`, `site`, `owner/app`, `example.com`, `/home/user/app`.
- Nothing works only for one person's setup. What differs from person to person is a setting with a default that works
  for a new user, or a text that can be replaced.
- Tests never read or write the real folders of the user: every path comes from `t.TempDir()`.
