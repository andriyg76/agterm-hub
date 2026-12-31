---
worth: maybe
where: app/sessions/projects.go:ProjectFolder
added: 2026-12-30
---
# "Add a folder…" refuses a folder that an open session makes a project

A folder without git gets tasks once a session is open in it, since `projectOf` takes the folder of the session when
there is no checkout. "Add a folder…" refuses the same folder with "There is no git project in …", and the settings say
that a project is a git checkout.

To decide: either both take such a folder, or the text of the refusal says that a session opened in it works.
