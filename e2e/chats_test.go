//go:build e2e

package e2e

import (
	"strconv"

	"github.com/stretchr/testify/require"

	"github.com/umputun/agterm-hub/app/store"
)

// asked is a text the user sent in Tasks or, with a chat or -1 for a new one, in Chat.
func (h *hub) asked(text string, chat ...int64) store.Entry {
	h.t.Helper()
	view, at := store.ViewTasks, int64(0)
	if len(chat) > 0 {
		view, at = store.ViewChat, max(0, chat[0])
	}
	_, reply := h.post("/api/send", map[string]any{"view": view, "chat": at, "task": 0, "text": text})
	require.NotContains(h.t, reply, "error")
	return h.newest(store.AuthorUser)
}

// answered is a question in Chat that has its answer, in a new chat or in that one.
func (h *hub) answered(question, answer string, chat ...int64) int64 {
	h.t.Helper()
	at := int64(-1)
	if len(chat) > 0 {
		at = chat[0]
	}
	e := h.asked(question, at)
	entry := strconv.FormatInt(e.ID, 10)
	h.boss.run("answer", entry, answer)
	h.boss.run("done", entry)
	return e.Chat
}
