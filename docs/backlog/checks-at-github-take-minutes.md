---
worth: yes
where: .github/workflows/ci.yml
added: 2026-12-30
---
# the checks at GitHub take minutes, the page tests most of all

The goal on the slow runners is about a minute for the unit tests and less than three minutes for the page tests.

| Part | At GitHub | On a fast Mac |
|---|---|---|
| unit tests, with the race detector and the build | 135 s | 40 s |
| of these `app/board`, the slowest package | 110 s | 37 s |
| page tests | 303 s | 38 s |

The packages run side by side, so the unit tests cannot end before `app/board` does.

To look at:

- what in `app/board` and in the page tests waits, and what computes. The page tests run 14 at once in 4 browsers
  (`-pages`, `-browsers`) on every machine, also on a runner with 3 cores
- the page tests split over several jobs
- which jobs a push has to start at all, since the tests pass on a Mac before each commit. In agterm the pushes of the
  owner and changes that do not touch a part skip its jobs, and a run each night catches up. Pull requests of others
  need all of them
- the runs that check one commit twice: a push to a branch with an open pull request, and a tag

No test is dropped or made weaker for it.
