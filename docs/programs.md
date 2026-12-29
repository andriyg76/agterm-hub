# Other programs

A program on your Mac can open a task on the page, for example a dictation tool that then types into its box.

## Find the page

`agtermctl tree --json` lists the open pages of each session in `htmlOverlays`. That of the hub has the title
`agterm-hub` and an address at `http://127.0.0.1`. The part `t=` of this address is a secret, and each window of agterm
has its own. Keep the host, the port and `t`, and change the path. The address is a new one after each start of the hub.

## Open a task

```sh
curl -s -X POST -H 'Content-Type: application/json' -d '{"task": 12}' 'http://127.0.0.1:PORT/api/open-task?t=SECRET'
```

`task` is the number the page shows beside the title. The answer comes once the task is open and its box can take a
text, after 3 seconds at most. The request carries no text.

With `"front": false` nothing is selected in agterm, and the request is refused unless the page is in front already.

| Status | Meaning |
|---|---|
| 200 | the task is open and the cursor is in its box |
| 404 | no list of this window has a task with this number |
| 409 | the task cannot be shown now. `error` says why |
