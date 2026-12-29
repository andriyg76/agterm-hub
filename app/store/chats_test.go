package store

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newChat is a chat with one question, and the id of that.
func (e *env) newChat(text string) (chat, entry int64) {
	e.t.Helper()
	entry = e.typedIn(ViewChat, text)
	return e.chatOf(entry), entry
}

func (e *env) chatOf(entry int64) int64 {
	e.t.Helper()
	line, err := e.Entry(e.ctx(), "W1", entry)
	require.NoError(e.t, err)
	return line.Chat
}

func (e *env) chats() []Chat {
	e.t.Helper()
	res, err := e.Chats(e.ctx(), "W1")
	require.NoError(e.t, err)
	return res
}

func TestStore_AChatWithATextOfTheUserIsNotCleared(t *testing.T) {
	e := newEnv(t)
	chat, entry := e.newChat("what runs?")
	clearIt := func() error { return e.ClearChat(e.ctx(), "W1", chat) }
	e.refused(clearIt(), "still on its way")
	mail := e.post(Message{Kind: MailJob, Text: "x", Log: entry})
	e.refused(clearIt(), "still on its way")
	e.mustDeliver(mail)

	e.save(Draft{Window: "W1", View: ViewChat, Text: "/i/a.png", Chat: chat})
	e.refused(clearIt(), "in the box")
	e.save(Draft{Window: "W1", View: ViewChat, Text: " ", Chat: chat})
	_, err := e.write.Exec("INSERT INTO log (window, machine, view, author, kind, text, state, created, chat) VALUES ('W1', '', 'chat', 'user', 'text', 'lost', 'failed', 1, ?)", chat)
	require.NoError(t, err)
	e.refused(clearIt(), "was not sent")
	var lost int64
	require.NoError(t, e.write.Get(&lost, "SELECT id FROM log WHERE text = 'lost'"))
	_, err = e.TakeBack(e.ctx(), "W1", lost, false)
	require.NoError(t, err)
	e.save(Draft{Window: "W1", View: ViewChat, Chat: chat})

	e.refused(e.ClearChat(e.ctx(), "W2", chat), "was cleared")
	e.do(clearIt())
	assert.Empty(t, e.chats())
	assert.Equal(t, []Draft{{Window: "W1", View: ViewChat}}, e.drafts())
}

func TestStore_NothingBringsAClearedChatBack(t *testing.T) {
	e := newEnv(t)
	chat, entry := e.newChat("what runs?")
	other, alone := e.newChat("what waits?")
	for id, line := range map[int64]int64{chat: entry, other: alone} {
		e.mustDeliver(e.post(Message{Kind: MailJob, Text: "x", Log: line}))
		e.do(e.ClearChat(e.ctx(), "W1", id))
	}
	e.refused(e.SaveDraft(e.ctx(), Draft{Window: "W1", View: ViewChat, Text: "late", Chat: chat}), "was cleared")
	_, err := e.Add(e.ctx(), Entry{Window: "W1", View: ViewChat, Author: AuthorUser, Kind: KindText, Text: "late", Chat: chat}, nil)
	e.refused(err, "was cleared")
	e.refused(e.ClearChat(e.ctx(), "W1", chat), "was cleared")
	e.refused(e.KeepAgent(e.ctx(), ChatAgent{Window: "W1", Chat: chat, Conversation: "C0", ID: "a"}), "was cleared")

	e.do(e.AnswerQuestion(e.ctx(), "W1", entry, "Nothing."))
	for _, line := range []int64{entry, alone} {
		_, err = e.FailEntry(e.ctx(), "W1", line, "no")
		require.NoError(t, err)
		_, err = e.TakeBack(e.ctx(), "W1", line, false)
		e.refused(err, "was cleared")
	}
	assert.Empty(t, e.chats())
	assert.Len(t, e.lines(Filter{Chats: []int64{chat}}), 2)
	assert.Empty(t, e.lines(Filter{OpenChats: true}))
}

func TestStore_ATextThatIsAllOfItsChatGoesToTheBoxForANewOne(t *testing.T) {
	e := newEnv(t)
	entry := e.add(Entry{View: ViewChat, Author: AuthorUser, Kind: KindText, Text: "what runs?", State: StateFailed})
	e.save(Draft{Window: "W1", View: ViewChat, Text: "/i/a.png"})
	_, err := e.TakeBack(e.ctx(), "W1", entry, false)
	e.refused(err, "for a new chat holds")
	assert.Equal(t, e.chats()[0].ID, e.chatOf(entry))

	e.save(Draft{Window: "W1", View: ViewChat})
	back, err := e.TakeBack(e.ctx(), "W1", entry, false)
	require.NoError(t, err)
	assert.Zero(t, back.Chat)
	assert.Equal(t, "what runs?", e.draft(Box{View: ViewChat}).Text)
}

func TestStore_AQuestionFromTasksIsAChatOfItsOwn(t *testing.T) {
	e := newEnv(t)
	first, second := e.typed("what runs?"), e.typed("what waits?")
	assert.Empty(t, e.chats())
	for _, a := range []struct {
		entry int64
		text  string
	}{{first, "Looking."}, {second, "One."}, {first, "Nothing."}} {
		e.do(e.AnswerQuestion(e.ctx(), "W1", a.entry, a.text))
	}
	got := make([][]string, 0, 2)
	for _, chat := range e.chats() {
		texts := []string{}
		for _, l := range e.lines(Filter{Chats: []int64{chat.ID}, Views: []string{ViewAsked}}) {
			texts = append(texts, l.Text)
		}
		got = append(got, texts)
	}
	assert.Equal(t, [][]string{{"what runs?", "Looking.", "Nothing."}, {"what waits?", "One."}}, got)
	require.ErrorIs(t, e.AnswerQuestion(e.ctx(), "W1", 99, "x"), ErrNotFound)
}

func TestStore_TheChatsUsedLastKeepTheirSubagent(t *testing.T) {
	e := newEnv(t)
	agent := func(chat int64, conversation string) string {
		res, err := e.AgentOf(e.ctx(), "W1", chat, conversation)
		require.NoError(t, err)
		return res
	}
	chats := make([]int64, 0, agentsMax+2)
	for range agentsMax + 2 {
		chat, entry := e.newChat("what runs?")
		chats = append(chats, chat)
		if len(chats) > 1 {
			_, err := e.SettleEntry(e.ctx(), "W1", entry)
			require.NoError(t, err)
		}
		e.do(e.KeepAgent(e.ctx(), ChatAgent{Window: "W1", Chat: chat, Conversation: "C_", ID: "a"}))
	}
	assert.Equal(t, "a", agent(chats[0], "C_"), "it still works on a text")
	assert.Empty(t, agent(chats[1], "C_"))
	for _, chat := range chats[2:] {
		assert.Equal(t, "a", agent(chat, "C_"))
	}
	assert.Empty(t, agent(chats[2], "C0"))
	assert.Empty(t, agent(99, ""))

	e.do(e.KeepAgent(e.ctx(), ChatAgent{Window: "W1", Chat: chats[2], Conversation: "C0", ID: "b"}))
	assert.Equal(t, "b", agent(chats[2], "C0"))
	assert.Empty(t, agent(chats[3], "C_"), "another conversation has it no more")
}

func TestStore_SeeChat(t *testing.T) {
	e := newEnv(t)
	chat, _ := e.newChat("what runs?")
	for _, line := range []int64{5, 3} {
		e.do(e.SeeChat(e.ctx(), "W1", chat, line))
	}
	assert.Equal(t, int64(5), e.chats()[0].Seen)
}
