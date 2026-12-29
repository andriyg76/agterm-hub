//go:build e2e

package e2e

import (
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/umputun/agterm-hub/app/agterm/agtermtest"
	"github.com/umputun/agterm-hub/app/store"
)

// typesInto is the id of what has the keyboard.
const typesInto = "document.activeElement.id"

// searchesFor puts words into the search with its key.
func (p *page) searchesFor(words string) {
	p.t.Helper()
	p.press("Control+f")
	p.types(words)
	p.until("document.getElementById('query').value === " + quoted(words))
}

// searchWords are the words of the search.
func (p *page) searchWords() string {
	p.t.Helper()
	return p.str("document.getElementById('query').value")
}

func TestBar_TheTasksButtonHasTheNumberOfAllTasksWhateverIsShown(t *testing.T) {
	h := newHub(t)
	p := h.open()
	assert.Empty(t, p.text("#tasks-count"))
	h.trio()
	done := h.work("S4", "four", "app")
	h.claude("S4").run("finish", "done")
	h.sql("UPDATE tasks SET archived = ? WHERE id = ?", store.Now(), done)
	p.until("document.getElementById('tasks-count').textContent === '3' && document.getElementById('done-count').textContent === '1'")
	assert.Len(t, p.titles(), 3)
	p.searchesFor("two")
	p.until("document.querySelectorAll('.task').length === 1")
	assert.Equal(t, "3", p.text("#tasks-count"))
	p.press("Escape")
	for _, tab := range []string{"#to-done", "#to-tasks", "#to-chat"} {
		p.click(tab)
		assert.Equal(t, "3", p.text("#tasks-count"), tab)
	}
}

func TestBar_TheViewsFitANarrowOne(t *testing.T) {
	h := newHub(t)
	p, _, _, _ := h.three()
	h.claude("S3").run("need", "Push it?")
	p.waitFor("#attention")
	p.noNews(func() {
		for _, width := range []int{360, 400, 401, 407, 410, 411, 490, 491, 530, 531} {
			p.size(width, 700)
			assert.LessOrEqual(t, p.num(`(() => {
  for (const [id, n] of [['tasks-count', 47], ['done-count', 100], ['new-count', 10]]) document.getElementById(id).textContent = n;
  return document.documentElement.scrollWidth; })()`), float64(width))
		}
	})
}

func TestBar_WhatNeedsTheUserCoversNothingInANarrowOne(t *testing.T) {
	h := newHub(t)
	h.atForge()
	p, _, _, _ := h.three()
	h.claude("S2").run("need", "Push it?")
	p.openTask("one")
	p.waitFor("#attention")
	p.waitFor("#about .tool")
	const views = "document.querySelector('.views').getBoundingClientRect().left"
	p.noNews(func() {
		for _, width := range []int{521, 480, 360} {
			p.size(width, 700)
			assert.Empty(t, get[[]string](p, `(() => {
  const [name, needs, views] = ['header h1', '#attention', '.views'].map((at) => document.querySelector(at)), r = (n) => n.getBoundingClientRect();
  return Object.entries({ cut: needs.scrollWidth > needs.clientWidth, name: r(name).right >= r(needs).left, needs: r(needs).right >= r(views).left, views: r(views).right > innerWidth - 10 })
    .filter(([, wrong]) => wrong).map(([what]) => what); })()`), "%d", width)
			at := p.num(views)
			p.eval("() => { document.getElementById('attention').firstChild.textContent = '10'; }")
			assert.InDelta(t, at, p.num(views), 0)
			p.eval("() => { document.getElementById('attention').firstChild.textContent = '1'; }")
		}
	})
	for range 3 {
		p.press("Tab")
		p.until(openTitle + " === 'two'")
	}
}

func TestChat_IsASeparatePlace(t *testing.T) {
	h := newHub(t)
	p := h.open()
	p.types("half a task")
	p.press("Control+j")
	assert.Equal(t, []string{"", "Chat"}, []string{p.box(), p.text("#name")})
	p.types("what runs?")
	p.press("Enter")
	p.until("document.querySelector('.pending')?.textContent.startsWith('Looking')")
	entry := h.newest(store.AuthorUser)
	assert.Equal(t, store.ViewChat, entry.View)
	h.tells("say", entry, "**Nothing** <b id=raw>x</b>")
	h.boss.run("done", strconv.FormatInt(entry.ID, 10))
	p.until("document.querySelector('.reply strong')?.textContent === 'Nothing' && !document.querySelector('.pending')")
	assert.Zero(t, p.count("#raw"))
	p.press("Escape")
	assert.Equal(t, []string{"Chat", "New chat"}, []string{p.text("#name"), p.bound()})
	assert.False(t, p.sees("#chat"))
	p.press("Escape")
	assert.Equal(t, "half a task", p.box())
	assert.True(t, p.sees("#board .calm"))
}

func TestChat_NamesWhomItWaitsForWithoutTheWorkspaceWhileThatIsHidden(t *testing.T) {
	h := newHub(t)
	h.session(agtermtest.Session{ID: "S9", Name: "repo", Workspace: "general", Cwd: h.project("repo")})
	h.claude("S9").listen()
	e := h.asked("done?", -1)
	h.boss.run("ask", strconv.FormatInt(e.ID, 10), idOf("S9"), "Done?")
	p := h.open()
	p.toFirstChat()
	p.until("document.querySelector('.chat-row .phase').innerText.trim() === 'Waiting for general > repo'")
	p.click("#to-tasks")
	p.click("#full")
	p.click("#to-chat")
	p.until("document.querySelector('.pending')?.textContent.startsWith('Waiting for repo')")
	assert.Equal(t, "Waiting for repo", p.text(".chat-row .phase"))
}

func TestChat_TheKeysGoThroughTheList(t *testing.T) {
	h := newHub(t)
	first, second := h.answered("what runs?", "Nothing."), h.answered("what waits?\nand why", "Two reviews.")
	p := h.open()
	p.press("Control+j")
	p.until("document.querySelectorAll('.chat-row').length === 2")
	assert.Equal(t, []string{"what runs?", "what waits?"}, p.texts(".chat-row h3"))
	assert.Equal(t, []string{"Nothing.", "Two reviews."}, p.each(".chat-row p", "n.textContent"))
	for _, step := range [][2]string{{"ArrowDown", ""}, {"ArrowUp", "what waits?"}, {"ArrowUp", "what runs?"}, {"ArrowUp", "what runs?"}, {"ArrowDown", "what waits?"}, {"ArrowDown", ""},
		{"ArrowUp", "what waits?"}, {"Escape", ""}, {"ArrowUp", "what waits?"}, {"Control+n", ""}} {
		p.press(step[0])
		bound := "New chat"
		if step[1] != "" {
			bound = "To · " + step[1]
		}
		assert.Equal(t, []string{step[1], bound}, []string{p.title(), p.bound()}, step[0])
	}
	p.press("ArrowUp")
	p.until("document.querySelector('.reply')?.textContent.trim() === 'Two reviews.'")
	p.press("Control+j")
	assert.False(t, p.sees("#chat"))
	p.press("Control+j")
	assert.Equal(t, "what waits?", p.title())
	assert.True(t, p.sees("#chat"))
	p.types("since when?")
	p.press("Enter")
	p.until("document.getElementById('box').value === '' && document.querySelectorAll('.mine').length === 2")
	assert.Equal(t, second, h.newest(store.AuthorUser).Chat)
	p.quiet()
	p.press("Control+n")
	p.types("what failed?")
	p.press("Enter")
	p.until("(" + openTitle + ") === 'what failed?' && [...document.querySelectorAll('.mine')].map((m) => m.textContent).join() === 'what failed?'")
	assert.NotContains(t, []int64{0, first, second}, h.newest(store.AuthorUser).Chat)
	assert.Equal(t, []string{"what runs?", "what waits?", "what failed?"}, p.texts(".chat-row h3"))
}

func TestSearch_FiltersTasksAndCompletedByWhatTheirRowsSay(t *testing.T) {
	h := newHub(t)
	h.work("S1", "Fix the hook", "app")
	h.work("S2", "two", "web")
	three := h.work("S3", "three", "app")
	h.claude("S2").run("stage", "planning", "reading the **Hook** docs")
	h.claude("S3").run("finish", strings.Repeat("Long ", 30)+"and the hook works.")
	h.sql("UPDATE tasks SET archived = ? WHERE id = ?", store.Now(), three)
	p := h.open()
	p.until("document.querySelectorAll('.task').length === 2")
	for _, one := range []struct {
		words       string
		tasks, done []string
	}{{"hook", []string{"Fix the hook", "two"}, []string{"three"}}, {"HOOK app", []string{"Fix the hook"}, []string{"three"}}, {"web", []string{"two"}, []string{}},
		{"ho.k", []string{}, []string{}}, {"[", []string{}, []string{}}} {
		p.searchesFor(one.words)
		assert.Equal(t, one.tasks, p.titles(), one.words)
		p.click("#to-done")
		assert.Equal(t, one.words, p.searchWords())
		assert.Equal(t, one.done, p.titles(), one.words)
		if len(one.done) > 0 {
			assert.Regexp(t, "^….*hook works", p.text(".task p"))
		} else {
			assert.Equal(t, "No completed task has “"+one.words+"”.", p.text("#board"))
		}
		p.click("#to-tasks")
	}
	p.click("#find .tool")
	assert.Equal(t, []string{"", "box"}, []string{p.searchWords(), p.str(typesInto)})
	assert.Len(t, p.titles(), 2)
}

// webkit gave the keyboard to the copy of a box with autofocus
func TestSearch_BegunAsThePageLoadsKeepsTheKeyboard(t *testing.T) {
	h := newHub(t)
	p, _, _, _ := h.three()
	p.press("Control+f")
	for _, letter := range "three" {
		p.types(string(letter))
		p.rounds(1)
	}
	assert.Equal(t, []string{"three", "query", ""}, []string{p.searchWords(), p.str(typesInto), p.box()})
}

func TestSearch_ItsKeysLeadToTheMatchesAndBackToTheBox(t *testing.T) {
	h := newHub(t)
	p, _, _, _ := h.three()
	p.types("half a text")
	p.searchesFor("app")
	assert.Equal(t, []string{"one", "three"}, p.titles())
	assert.Equal(t, "half a text", p.box())
	p.press("Control+u")
	assert.Equal(t, []string{"", "half a text", "query"}, []string{p.searchWords(), p.box(), p.str(typesInto)})
	p.types("app")
	p.press("Tab")
	assert.Equal(t, "box", p.str(typesInto))
	assert.Len(t, p.titles(), 2)
	p.press("Control+u", "Control+f", "ArrowDown")
	assert.Equal(t, []string{"one", "box"}, []string{p.title(), p.str(typesInto)})
	p.press("ArrowDown")
	assert.Equal(t, "three", p.title())
	assert.Equal(t, []string{"one", "three"}, p.titles())
	p.press("ArrowDown")
	assert.Empty(t, p.title())
	p.press("Control+f", "Escape")
	assert.Equal(t, []string{"", "box"}, []string{p.searchWords(), p.str(typesInto)})
	assert.Len(t, p.titles(), 3)
}
