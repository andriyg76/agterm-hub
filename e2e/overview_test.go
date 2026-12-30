//go:build e2e

package e2e

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/umputun/agterm-hub/app/agterm/agtermtest"
	"github.com/umputun/agterm-hub/app/store"
)

const (
	panesNow = `['tasks', 'talking', 'inspect', 'chat', 'overview'].map((id) => document.getElementById(id)).filter((n) => n.checkVisibility())
  .map((n) => n.id + ' ' + Math.round(n.getBoundingClientRect().width)).join()`
	eventsNow = `[...document.querySelectorAll('#events > *')].map((n) => n.matches('.day') ? n.textContent
  : n.querySelector('i').textContent + ' ' + n.querySelector('h3').textContent).join()`
	overviewHead = "document.querySelector('#overview h2').textContent + ', ' + document.querySelector('#overview .state').textContent"
	resultsNow   = `[...document.querySelectorAll('.came')].map((g) => [g.querySelector('h2').textContent, ...[...g.querySelectorAll('article')].map((n) =>
  [n.querySelector('p').textContent, ...[...n.querySelectorAll('a')].map((a) => a.textContent)].join(' | '))].join(': ')).sort()`
	logTop     = "document.getElementById('events').scrollTop"
	logShows   = "document.getElementById('events').checkVisibility()"
	inspecting = "document.querySelector('#inspect h2')?.textContent"
)

func eventRows(count int) string {
	return fmt.Sprintf("document.querySelectorAll('.event').length === %d", count)
}

// grabs puts the mouse with its button down on the line between the two sides, and gives how far it stands from the left.
func (p *page) grabs() float64 {
	p.t.Helper()
	box, err := p.Locator("#splitter").BoundingBox()
	require.NoError(p.t, err)
	require.NoError(p.t, p.Mouse().Move(box.X+5, 400))
	require.NoError(p.t, p.Mouse().Down())
	return box.X + 5
}

// drags moves the line between the two sides, with the button down over the whole way.
func (p *page) drags(by float64) {
	p.t.Helper()
	at := p.grabs()
	require.NoError(p.t, p.Mouse().Move(at+by/2, 400))
	require.NoError(p.t, p.Mouse().Move(at+by, 420))
	require.NoError(p.t, p.Mouse().Up())
}

// tooltip is that of an element the mouse has just come to.
func (p *page) tooltip(selector string) string {
	p.t.Helper()
	res := ""
	// a row that is drawn anew under a still pointer has none
	p.noNews(func() {
		require.NoError(p.t, p.Mouse().Move(0, 0))
		require.NoError(p.t, p.Locator(selector).Hover())
		res = p.str("document.querySelector(" + quoted(selector) + ").title")
	})
	return res
}

func TestSplit_IsDraggedAndStaysInEveryViewAndAfterARestart(t *testing.T) {
	h := newHub(t)
	h.answered("what runs?", "Nothing.")
	p, _, _, _ := h.three()
	p.openTask("two")
	p.types("half a text")
	p.drags(-110)
	assert.Equal(t, "tasks 440,inspect 660", p.str(panesNow))
	p.types(" and more")
	assert.Equal(t, "half a text and more", p.box())
	p.click("#to-chat")
	p.until(panesNow + " === 'talking 440,overview 660'")
	splits := func(at float64) {
		t.Helper()
		p.savesPlace(func(s *store.Place) { s.View, s.Split = store.ViewChat, at })
	}
	splits(.4)
	h.restart()
	p.reload()
	p.until(panesNow + " === 'talking 440,overview 660'")
	p.drags(-300)
	assert.Equal(t, "talking 360,overview 740", p.str(panesNow))
	p.drags(900)
	assert.Equal(t, "talking 640,overview 460", p.str(panesNow))
	p.size(1800, 760)
	p.until(panesNow + " === 'talking 1047,overview 753'")
	splits(640. / 1100)
	p.size(1100, 760)
	require.NoError(t, p.Locator("#splitter").Dblclick())
	assert.Equal(t, "talking 550,overview 550", p.str(panesNow))
	splits(.5)
	p.size(930, 760)
	p.until("!document.getElementById('splitter').checkVisibility()")
}

func TestSplit_WhatOnlyFitsWhileTheLineIsHeldDoesNotCountAsRead(t *testing.T) {
	h := newHub(t)
	id := h.work("S1", "one", "app")
	h.claude("S1").run("finish", strings.Repeat("a long result ", 125))
	p := h.open(look{height: 600})
	p.openTask("one")
	p.until("document.querySelector('.turn.result') !== null")
	p.quiet()
	const shown = "document.querySelector('.turn.result').getBoundingClientRect().bottom <= document.getElementById('talk').getBoundingClientRect().bottom"
	require.False(t, p.is(shown))
	seen := h.task(id).Seen
	at := p.grabs()
	require.NoError(t, p.Mouse().Move(at-190, 400))
	require.True(t, p.is(shown))
	h.claude("S1").run("stage", "reviewing", "on")
	p.rounds()
	p.quiet()
	assert.Equal(t, seen, h.task(id).Seen)
	require.NoError(t, p.Mouse().Up())
	h.eventually("the result is read", func() bool { return h.task(id).Seen > seen })
}

func TestTooltip_ATextWithoutRoomIsWholeThere(t *testing.T) {
	const start = "The switch waits for **two** things, one after the other, one after the other, one after the other, one after the other, in this order:\n"
	const list = "- a release with [the reviews](https://example.com/r)\n- a change that reads them\n\n1. first\n2. then"
	whole := strings.NewReplacer("**", "", "[the reviews](https://example.com/r)", "the reviews", "\n\n", "\n").Replace(start + list)
	title := strings.Repeat("a title too long for two lines ", 6)
	h := newHub(t)
	// their sessions stay, so that no row is drawn anew under the pointer
	long, short := h.guest("S1", title, "app"), h.guest("S2", "two", "app")
	h.claude("S1").run("finish", start+list)
	h.claude("S2").run("finish", "done")
	p := h.open(look{width: 1400})
	at := func(task int64, part string) string { return fmt.Sprintf("#board .task[data-id='%d'] %s", task, part) }
	assert.Equal(t, whole, p.tooltip(at(long, ".what p")))
	assert.Equal(t, title, p.tooltip(at(long, "h3")))
	assert.Empty(t, p.tooltip(at(short, "h3")))
	assert.Empty(t, p.tooltip(at(short, ".what p")))
	assert.Zero(t, p.count("#board [title^='The switch']"))
	p.drags(-280)
	assert.Equal(t, title, p.tooltip(at(long, "h3")))
	assert.Empty(t, p.tooltip(at(short, "h3")))
	// a match far into the text brings its end into view, and its start is what the row leaves out
	p.fill("#query", "reads them")
	p.until("document.querySelector(" + quoted(at(long, ".what p")) + ")?.textContent.startsWith('…')")
	assert.Equal(t, whole, p.tooltip(at(long, ".what p")))
}

func TestTooltip_ASnoozedQuestionThatStartsAtItsMatchIsWholeThere(t *testing.T) {
	const asks = "Should the page wait for the release of the library before it goes on with this?"
	h := newHub(t)
	h.work("S1", "one", "app")
	h.claude("S1").run("need", asks)
	h.app.ChangeSession("S1", func(s *agtermtest.Session) { s.SnoozedUntil = store.Now() + 4*3600 })
	p := h.open(look{width: 1800})
	p.click("#statuses .snoozed")
	p.fill("#query", "goes on")
	p.until("document.querySelector('#board .task .what p')?.textContent.startsWith('Asks: …')")
	assert.Equal(t, asks, p.tooltip("#board .task .what p"))
}

func TestTooltip_ThatOfTheBoxGoesWithTheTaskItNames(t *testing.T) {
	h := newHub(t)
	h.guest("S1", strings.Repeat("a long title ", 20), "app")
	h.claude("S1").run("finish", "done")
	p := h.open()
	p.click(".task")
	const names = "document.getElementById('to').textContent.includes('a long title')"
	p.until(names)
	assert.Contains(t, p.tooltip("#to"), "a long title")
	p.press("Control+n")
	p.until("!" + names)
	assert.Empty(t, p.str("document.getElementById('to').title"))
}

func TestLog_TellsWhatHappenedToTheTasks(t *testing.T) {
	h := newHub(t)
	h.checkout("web")
	p, _, two, three := h.three()
	h.claude("S1").run("stage", "planning", "reading")
	h.claude("S1").run("need", "Red?")
	h.claude("S2").run("finish", "All **done**. https://github.com/owner/web/pull/9")
	h.sql("UPDATE tasks SET archived = ? WHERE id = ?", store.Now(), two)
	h.sql("UPDATE tasks SET archived = ?, stage = ? WHERE id = ?", store.Now(), store.StageHalted, three)
	p.until(eventsNow + " === 'Started one,Started two,Asks one,Completed two'")
	assert.Equal(t, "1 needs you · 1 completed", p.text("#overview .state"))
	assert.Equal(t, []string{"one", "two"}, p.texts(".event.new h3"))
	p.quiet()
	assert.Less(t, h.task(two).Seen, h.task(two).Result)
	// an answer typed in the session
	h.claude("S1").adds(prompt("yes", 0))
	p.until(eventsNow + " === 'Started one,Started two,Asked one,Completed two'")
	p.click(".event >> text=All done. #9")
	p.until(inspecting + " === 'two'")
	assert.Equal(t, "box", p.str(focused))
}

func TestLog_AQuestionOfAClosedSessionAsksNoMore(t *testing.T) {
	h := newHub(t)
	h.work("S1", "one", "app")
	h.claude("S1").run("need", "Red?")
	p := h.open()
	p.until(eventsNow + " === 'Started one,Asks one'")
	h.app.Close("S1")
	p.until(eventsNow + " === 'Started one,Asked one'")
}

func TestLog_NamesTheDayOfWhatIsNotFromToday(t *testing.T) {
	h := newHub(t)
	h.guest("S1", "one", "app")
	h.claude("S1").run("finish", "done")
	for _, one := range []struct {
		result time.Time
		want   string
	}{{noon(), "Yesterday,Started one,Today,Completed one"}, {noon(1).Add(time.Minute), "Yesterday,Started one,Completed one"}} {
		at := []float64{float64(noon(1).Unix()), float64(one.result.Unix())}
		h.front.edits(stateAt, func(reply map[string]any) {
			for n, event := range reply["events"].([]any) {
				event.(map[string]any)["at"] = at[n]
			}
		})
		p := h.open()
		p.standsAt(noon())
		p.until(eventsNow + " === " + quoted(one.want))
	}
}

func TestLog_ScrollsByKeyKeepsItsPlaceAndFollowsTheFilter(t *testing.T) {
	h := newHub(t)
	h.manyAtWork(14)
	p := h.open(look{height: 500})
	p.until(eventRows(14))
	assert.True(t, p.is(ends("events")))
	p.press("PageUp")
	const at = "[...document.querySelectorAll('.event')].find((n) => n.textContent.includes('task 3')).getBoundingClientRect().top"
	assert.False(t, p.is(ends("events")))
	before := p.num(at)
	h.claude("S5").run("need", "Red?")
	p.until(eventRows(15))
	assert.InDelta(t, before, p.num(at), .5)
	p.looksFor("task 5")
	p.until(eventsNow + " === 'Started task 5,Asks task 5'")
	assert.Zero(t, p.num(logTop))
	p.types("x")
	p.until("document.querySelector('#events .empty')?.textContent === 'Nothing here has “task 5x”.'")
}

// manyAtWork are that many tasks at work, task 1 in S1 and so on.
func (h *hub) manyAtWork(count int) (ids []int64) {
	h.t.Helper()
	for n := range count {
		ids = append(ids, h.work(fmt.Sprintf("S%d", n+1), fmt.Sprintf("task %d", n+1), "app"))
	}
	return ids
}

func TestLog_StaysAtItsEndUntilTheUserScrollsUp(t *testing.T) {
	h := newHub(t)
	first := fmt.Sprintf(".task[data-id='%d']", h.manyAtWork(14)[0])
	p := h.open(look{height: 500})
	p.until(eventRows(14) + " && " + ends("events"))
	h.claude("S5").run("need", "Red?")
	p.until(eventRows(15) + " && " + ends("events"))
	p.press("Shift+Enter", "a", "Shift+Enter", "Shift+Enter")
	p.until(ends("events"))
	p.press("Control+u")
	p.click("#to-done")
	p.until("document.querySelectorAll('#events .event').length === 0")
	p.click("#to-tasks")
	p.until(eventRows(15) + " && " + ends("events"))
	p.click(first)
	p.until("!" + logShows)
	p.press("Escape")
	p.until(eventRows(15) + " && " + ends("events"))
	p.size(700, 500)
	p.until("!" + logShows)
	p.size(1100, 500)
	p.until(ends("events"))
	// webkit gives the log its old place back a frame before the page takes note of it
	p.eval("new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done)))")
	p.scrollsBy("document.getElementById('events')", -80)
	p.quiet()
	top := p.num(logTop)
	require.Positive(t, top)
	p.click(first)
	p.until("!" + logShows)
	p.press("Escape")
	p.until(logShows)
	p.quiet()
	assert.InDelta(t, top, p.num(logTop), 0)
	p.size(700, 500)
	p.until("!" + logShows)
	h.claude("S6").run("stage", "planning", "reading")
	p.until("document.getElementById('board').textContent.includes('reading')")
	p.size(1100, 500)
	p.until(logShows)
	p.quiet()
	assert.InDelta(t, top, p.num(logTop), 0)
}

func TestLog_StaysAtItsEndAsTheBoxIsRenewed(t *testing.T) {
	// webkit laid the page out while the box was gone, and the log lost its last pixels and followed no more
	h := newHub(t)
	h.manyAtWork(14)
	h.failed("lost", 0)
	h.sql("UPDATE log SET view = ? WHERE text = 'lost'", store.ViewTasks)
	p := h.open(look{height: 500})
	p.until(eventRows(14) + " && " + ends("events"))
	p.click("#board >> text=Put in the box")
	p.until("document.getElementById('box').value === 'lost'")
	p.quiet()
	assert.True(t, p.is(ends("events")))
	h.claude("S5").run("need", "Red?")
	p.until(eventRows(15) + " && " + ends("events"))
}

// scrollsBy moves a text and waits until the page was told so, which comes with a frame.
func (p *page) scrollsBy(at string, by int) {
	p.t.Helper()
	p.eval(fmt.Sprintf("new Promise((done) => { %[1]s.addEventListener('scroll', () => requestAnimationFrame(done), { once: true }); %[1]s.scrollTop += %[2]d; })", at, by))
}

func TestLog_KeepsThePlaceOfAUserWhoLeavesWhileItStillScrolls(t *testing.T) {
	// the end of the scroll was told once the log was hidden, and what has no height counted as at its end
	const log = "document.getElementById('events')"
	h := newHub(t)
	h.manyAtWork(14)
	chat := h.answered("what runs?", "Nothing.")
	p := h.open(look{height: 500})
	// an open chat hides the log
	p.readsChat(chat)
	p.click("#to-tasks")
	p.until(eventRows(14) + " && " + ends("events"))
	p.quiet()
	p.scrollsBy(log, -60)
	top := p.num(logTop) - 10
	p.eval("() => { " + log + ".scrollTop -= 10; document.getElementById('to-chat').click(); }")
	p.until("!" + logShows)
	p.quiet()
	p.click("#to-tasks")
	p.until(logShows)
	p.quiet()
	assert.InDelta(t, top, p.num(logTop), 0)
}

func TestResults_AnItemsTitleFollowsTheResultAndItsOwnNameIsNoMessage(t *testing.T) {
	const own = "fix: keep the <b>page</b>"
	h := newHub(t, setup{looks: time.Millisecond})
	h.programs.answer("gh api repos/owner/app/issues/7", says(`{"title": "`+own+`"}`))
	h.session(agtermtest.Session{ID: "S1", Name: "review", Cwd: h.checkout("app")})
	c := h.claude("S1")
	c.talk(prompt("/rr"))
	c.run("add", "Review PR 7")
	c.run("finish", "Approved and merged.")
	p := h.open(look{width: 1500})
	p.until(inTheList + " === " + quoted("Review PR 7: "+own))
	p.click(".task")
	p.until(inspecting + " === " + quoted("Review PR 7: "+own))
	p.until("document.getElementById('lines').textContent.includes('Approved and merged')")
	assert.NotContains(t, p.text("#lines"), "Review PR 7")
	p.press("Escape")
	p.click("#to-done")
	p.until("document.querySelector('.came p')?.textContent === " + quoted("Review PR 7: Approved and merged "+own))
	assert.Equal(t, own, p.text(".came .named"))
}

func TestResults_StandByProjectWithTheirLinks(t *testing.T) {
	h := newHub(t)
	h.checkout("app")
	h.guest("S1", "PR #7", "app")
	h.guest("S2", "two", "web")
	old := h.guest("S3", "three", "app")
	h.claude("S1").run("finish", "Approved and merged. Next is https://github.com/owner/app/pull/8 and [this](https://github.com/owner/app/pull/8).")
	h.claude("S2").run("finish", "- Merged https://git.example.com/u/web/pulls/9: it is live\n- More")
	h.claude("S3").run("finish", "Older.")
	p := h.open(look{width: 1500})
	p.standsAt(noon())
	today := float64(noon().Unix())
	h.sql("UPDATE tasks SET reported = ? WHERE title <> 'three'", today-60)
	h.sql("UPDATE tasks SET reported = ? WHERE id = ?", today-24*3600, old)
	p.click("#to-done")
	p.until("document.querySelectorAll('.came').length === 2 && document.querySelectorAll('.came article').length === 2")
	assert.Equal(t, []string{"app1 completed: PR #7: Approved and merged | #8", "web1 completed: Merged git.example.com/u/web#9: it is live | git.example.com/u/web#9"},
		get[[]string](p, resultsNow))
	assert.Equal(t, "What came out today, 2 completed in 2 projects", p.str(overviewHead))
	assert.Equal(t, "https://github.com/owner/app/pull/8", p.asks("/api/web", func() { p.click(".came a >> text=#8") })["url"])
	assert.True(t, p.sees("#overview"))
	p.standsAt(noon(-1))
	p.until(overviewHead + " === 'What came out yesterday, 2 completed in 2 projects'")
	p.click(".came >> text=PR #7")
	p.until(inspecting + " === 'PR #7'")
}

func TestResults_RunDownToTheNewestOneAndItsProject(t *testing.T) {
	h := newHub(t)
	ids := map[string]string{}
	for n, one := range []struct {
		title, project string
		minutes        int64
	}{{"one", "app", 30}, {"two", "web", 10}, {"three", "app", 20}, {"four", "web", 40}} {
		session := fmt.Sprintf("S%d", n+1)
		id := h.guest(session, one.title, one.project)
		h.claude(session).run("finish", "done")
		h.sql("UPDATE tasks SET reported = ? WHERE id = ?", noon().Unix()-60*one.minutes, id)
		ids[one.title] = strconv.FormatInt(id, 10)
	}
	h.sql("UPDATE tasks SET archived = reported WHERE title = 'two'")
	p := h.open()
	p.standsAt(noon())
	p.click("#to-done")
	p.until("document.querySelectorAll('.came article').length === 4")
	assert.Equal(t, []string{"app", "web"}, p.each(".came h2", "n.firstChild.textContent"))
	assert.Equal(t, []string{ids["one"], ids["three"], ids["four"], ids["two"]}, p.each(".came article", "n.dataset.id"))
}

func TestLinks_AShortOneSaysWhenItLeadsElsewhereAndLeavesRoomForTheResult(t *testing.T) {
	const merged = "All of the parts of the work are merged now: "
	h := newHub(t)
	h.checkout("app")
	h.checkout("web")
	for n, one := range [][2]string{
		{"app", merged + "https://github.com/owner/web/pull/8 https://github.com/other/app/pull/8 https://github.com/owner/app/commit/" + strings.Repeat("ab", 20)},
		{"web", "Read https://github.com/owner/web and https://docs.example.org/a/long/library/sqlite3-with-a-long-name.html"},
		{"cli", merged + "https://git.test/g/cli/commit/" + strings.Repeat("cd", 20)},
	} {
		session := fmt.Sprintf("S%d", n+1)
		h.guest(session, session, one[0])
		h.claude(session).run("finish", one[1])
	}
	p := h.open(look{width: 1000})
	p.click("#to-done")
	p.until("document.querySelectorAll('.came').length === 3")
	assert.ElementsMatch(t, []string{"commit/abababa", "docs.example.org/library/sqlite3-with-a-long-name.html", "git.test/commit/cdcdcdc", "other/app#8", "web", "web#8"},
		p.texts(".came a"))
	const fits = "[n.clientHeight < 30, n.scrollWidth <= n.clientWidth, n.querySelector('p').clientWidth > 90].join()"
	assert.Equal(t, []string{"true,true,true", "true,true,true", "true,true,true"}, p.each(".came article", fits))
	assert.Equal(t, []string{"true"}, p.each(".came a[href*='git.test']", "n.scrollWidth <= n.clientWidth"))
}

func TestLinks_ARowNamesAnItemByItsNumberAndNeverByItsAddress(t *testing.T) {
	h := newHub(t, setup{settings: map[string]string{"gitea-hosts": "gitea.example.com", "github-repos": "owner/web, group/rest, one/twin, two/twin"}})
	h.checkout("app")
	h.session(agtermtest.Session{ID: "T", Name: "tool", Cwd: h.checkout("g/tool", "git.example.com")})
	says := [][2]string{
		{"Approved and merged https://github.com/owner/app/pull/1345#pullrequestreview-9.", "Approved and merged #1345."},
		{"Merged https://gitea.example.com/owner/app/pulls/61 and https://github.com/owner/web/pull/7/files", "Merged owner/app#61 and web#7"},
		{"Fixed https://github.com/group/rest/pull/4", "Fixed rest#4"},
		{"Fixed https://github.com/one/twin/pull/4 and https://github.com/two/twin/pull/4", "Fixed one/twin#4 and two/twin#4"},
		{"Merged https://git.example.com/g/tool/-/merge_requests/3", "Merged tool!3"},
		{"Answered https://github.com/stranger/app/discussions/5", "Answered stranger/app#5"},
		{"See https://git.example.com/g/app/-/merge_requests/3 for https://git.example.com/g/app/-/work_items/256", "See git.example.com/g/app!3 for git.example.com/g/app#256"},
		{"Wrote https://github.com/owner/app/blob/main/docs/issues/7/README.md", "Wrote 7/README.md"},
		{"Wrote https://git.example.com/g/app/-/blob/main/docs/issues/8/README.md", "Wrote git.example.com/g/app/8/README.md"},
		{"Pushed https://git.example.com/stranger/app/-/commit/abc1234", "Pushed git.example.com/stranger/app/commit/abc1234"},
		{"Read [the plan](https://github.com/owner/app/pull/8)", "Read the plan"},
	}
	want := []string{}
	for n, one := range says {
		session := fmt.Sprintf("S%d", n+1)
		h.work(session, session, "app")
		h.claude(session).run("finish", one[0])
		want = append(want, one[1])
	}
	p := h.open(look{width: 1500})
	const rows = ".task .what p"
	p.until(fmt.Sprintf("document.querySelectorAll('%s').length === %d", rows, len(says)))
	assert.ElementsMatch(t, want, p.texts(rows))
	p.fill("#query", "pull/1345")
	p.until("document.querySelectorAll('.task').length === 1")
	// the address in a row that shows no report of its session was lost to the search
	h.work("S9", "nine", "app")
	h.claude("S9").adds(said("Opened https://github.com/owner/app/pull/77", 0))
	p.fill("#query", "pull/77")
	p.until("[...document.querySelectorAll('" + rows + "')].map((n) => n.textContent).join() === 'Opened #77'")
}
