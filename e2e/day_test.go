//go:build e2e

package e2e

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/umputun/agterm-hub/app/agterm/agtermtest"
	"github.com/umputun/agterm-hub/app/forge"
	"github.com/umputun/agterm-hub/app/forge/program"
	"github.com/umputun/agterm-hub/app/store"
)

// expressions about the page of an empty list
const (
	boardTop   = "document.getElementById('board').scrollTop"
	dayParts   = "[...document.querySelectorAll('.calm h3')].map((n) => n.firstChild.textContent)"
	itemTold   = "document.getElementById('item-about').textContent"
	taskOpened = "document.querySelector('#inspect:not([hidden]) h2')?.textContent"
)

// dayHub counts at once what changed in the code, for which an empty list waits.
func dayHub(t *testing.T) *hub {
	t.Helper()
	return newHub(t, setup{looks: 10 * time.Millisecond})
}

// zoneAt is a zone in which it is that hour now.
func zoneAt(hour int) string {
	return fmt.Sprintf("Etc/GMT%+d", (time.Now().UTC().Hour()-hour+11+24)%24-11)
}

// commits has git tell what changed in the projects: commits, added and removed lines. No other one has a main branch.
func (h *hub) commits(projects map[string][3]int) {
	h.programs.answer("git ", func(c program.Command) ([]byte, error) {
		own, there := projects[filepath.Base(c.Args[2])]
		if !there {
			return nil, nil
		}
		if c.Args[3] == "for-each-ref" {
			return []byte("refs/heads/master\n"), nil
		}
		return []byte(strings.Repeat("commit\n", own[0]) + fmt.Sprintf("%d\t%d\tmain.go\n", own[1], own[2])), nil
	})
}

// stood takes a part out of the time a task ran, in hours before now.
func (h *hub) stood(task int64, from, to float64) {
	h.t.Helper()
	now := store.Now()
	h.sql("INSERT INTO pauses (task, since, until) VALUES (?, ?, ?)", task, now-from*3600, now-to*3600)
}

// dayPage is the page of an empty list with these tasks of the day, where it is that hour now.
func (h *hub) dayPage(hour int, l look, tasks ...ran) *page {
	h.t.Helper()
	h.commits(nil)
	h.calm(tasks...)
	l.zone = zoneAt(hour)
	p := h.open(l)
	p.waitFor(".calm")
	return p
}

func building(title, project string, from, to float64) ran {
	return ran{title, project, []spent{{from, to, "implementing"}}}
}

func TestDay_TellsWhatWasDone(t *testing.T) {
	h := dayHub(t)
	h.commits(map[string][3]int{"docs": {1, 30, 0}, "old": {9, 900, 900}, "app": {12, 1200, 300}})
	ids := h.calm(ran{"Fix the hook", "app", []spent{{6, 5, "analyzing"}, {5, 2, "implementing"}}}, ran{"Read the docs", "docs", []spent{{2.5, 2, "reviewing"}, {2, 1.5, "waiting"}}},
		building("Draw it", "app", 2.75, 1), ran{"From yesterday", "old", []spent{{20, 19, "planning"}}})
	h.stood(ids[0], 4, 3)
	p := h.open(look{zone: midday()})
	p.waitFor("div.code")
	assert.Equal(t, []string{"3done today", "5h 45mof work", "3h 0mthe longest task", "3at once at most"}, p.texts(".figures div"))
	assert.Equal(t, "the last task ended 1h ago", p.text(".calm > h2 span"))
	assert.Equal(t, []string{"Today", "Where the time went", "What changed in the code", "Tasks by day"}, get[[]string](p, dayParts))
	assert.Equal(t, []string{"app 3 on 1 line", "docs 1 on 1 line"}, p.each(".hours .own",
		"n.querySelector('.place').textContent + ' ' + n.querySelectorAll('.runs i').length + ' on ' + new Set([...n.querySelectorAll('.runs i')].map((i) => i.getBoundingClientRect().top)).size + ' line'"))
	assert.Equal(t, []string{"Analyzing19 %", "Implementing71 %", "In review10 %"}, p.texts(".split.words > span"))
	assert.Equal(t, []string{"app", "12 commits", "added,removed", "+1,200 −300", "docs", "1 commit", "added", "+30 −0"},
		p.each("div.code > *", "n.textContent || [...n.children].map((i) => i.className).join()"))
	const inside = `(() => { const box = document.querySelector('.scale').getBoundingClientRect();
  return [...document.querySelectorAll('.runs i, .scale .now')].every((n) => { const r = n.getBoundingClientRect(); return r.left >= box.left - 1 && r.right <= box.right + 1; }); })()`
	assert.True(t, p.is(inside))

	// the shorter of two that ran at once can be pressed too
	p.click(".runs:last-child i[title^='Fix the hook']:last-of-type, .runs i[title^='Fix the hook']")
	p.until(taskOpened + " === 'Fix the hook'")
	assert.True(t, p.sees(".calm"))
	p.press("Escape")
	p.until("document.getElementById('inspect').hidden")
	p.press("Control+f")
	p.types("nowhere")
	p.until("document.querySelector('#board .empty')?.textContent === 'No task has “nowhere”.'")
	p.press("Escape", "Escape")
	p.waitFor(".calm")

	// the mark of now left the chart in the last seconds of an hour
	p.standsAt(time.Now().Truncate(time.Hour).Add(time.Hour - time.Second))
	p.click("#full")
	p.until("document.querySelector('.scale .now') !== null")
	assert.True(t, p.is(inside))
}

func TestDay_ABusyOneFitsTheListAtAnyHeight(t *testing.T) {
	h := dayHub(t)
	h.atForge()
	for number := 1; number <= 6; number++ {
		h.found(item{number: number, at: store.Now() - float64(3600*(20-number))})
	}
	h.commits(map[string][3]int{"p0": {3, 100, 20}})
	var tasks []ran
	for project := range 7 {
		count := 2
		if project == 0 {
			count = 9
		}
		for n := range count {
			tasks = append(tasks, building(fmt.Sprintf("Task %d %d", project, n), fmt.Sprintf("p%d", project), 3, 2))
		}
	}
	h.calm(tasks...)
	p := h.open(look{width: 1700, zone: midday()})
	p.until("document.querySelectorAll('.offer').length === 6")
	const seen = `[[...document.querySelectorAll('.offer')].filter((n) => n.checkVisibility()).map((n) => n.querySelector('b').textContent.split('#')[1]).join(''),
  ((b) => b.scrollHeight - b.clientHeight)(document.getElementById('board')), ...['.split', 'div.code', '.year'].map((name) => document.querySelector(name).checkVisibility())]`
	for _, one := range []struct {
		height            int
		offers            string
		split, code, year bool
	}{
		{1060, "123456", true, true, true}, {905, "3456", true, true, true}, {790, "56", false, true, true}, {710, "56", false, false, true},
		{620, "56", false, true, false}, {530, "56", false, false, false}, {1060, "123456", true, true, true},
	} {
		p.size(1700, one.height)
		p.until(fmt.Sprintf("JSON.stringify(%s) === JSON.stringify([%q, 0, %t, %t, %t])", seen, one.offers, one.split, one.code, one.year))
	}
	assert.True(t, p.is("[...document.querySelectorAll('.hours .own')].map((n) => n.getBoundingClientRect()).every((r, i, all) => r.height >= 13 && (!i || r.top >= all[i - 1].bottom))"))
}

func TestDay_DrawsTheTenProjectsWithTheMostWork(t *testing.T) {
	h := dayHub(t)
	tasks, want := []ran{building("Early", "early", 33, 32.99)}, []string{}
	for n := range 10 {
		tasks = append(tasks, building(fmt.Sprintf("Task %d", n), fmt.Sprintf("p%d", n), 27, 26.9-float64(n)/25))
		want = append(want, fmt.Sprintf("p%d", 9-n))
	}
	p := h.dayPage(15, look{}, append(tasks, building("Late", "late", 18, 17.99))...)
	assert.Equal(t, want, p.texts(".hours .place"))
	assert.Equal(t, "12", p.text(".figures b"))
	assert.Equal(t, "the 10 most active of 12 projects", p.text(".calm h3 span"))
	// the hours are those of the drawn ones
	hours := p.texts(".scale span")
	assert.Equal(t, "12:00", hours[0])
	assert.LessOrEqual(t, hours[len(hours)-1], "14:00")
}

func TestDay_EachPressOnBarsThatOverlapOpensTheNextTask(t *testing.T) {
	t.Run("one wholly behind others", func(t *testing.T) {
		for _, width := range []int{1700, 800} {
			t.Run(fmt.Sprint(width), func(t *testing.T) {
				h := dayHub(t)
				p := h.dayPage(15, look{width: width}, building("Task 0", "app", 3, 2), building("Task 1", "app", 3, 2), building("Task 2", "app", 3, 2))
				opened := []string{""}
				for range 3 {
					p.click(".hours .runs i:last-child")
					p.until(fmt.Sprintf("![undefined, %s].includes(%s)", quoted(opened[len(opened)-1]), taskOpened))
					opened = append(opened, p.text("#inspect h2"))
					if width == 800 {
						p.press("Escape")
						p.waitFor(".hours .runs i")
					}
				}
				require.NoError(t, p.Locator(".hours .runs i:last-child").Hover())
				p.until("document.querySelector('.hours .runs i:last-child').title.split('\\n').length === 3")
				slices.Sort(opened)
				assert.Equal(t, []string{"", "Task 0", "Task 1", "Task 2"}, opened)
			})
		}
	})
	t.Run("two of one task over a longer one", func(t *testing.T) {
		h := dayHub(t)
		h.commits(nil)
		ids := h.calm(building("Short", "app", 3, 2.985), building("Long", "app", 4, 2))
		h.stood(ids[0], 2.995, 2.99)
		p := h.open(look{zone: midday()})
		p.waitFor(".calm")
		for _, name := range []string{"Short", "Long", "Short"} {
			p.click(".hours .runs i:last-child")
			p.until(taskOpened + " === " + quoted(name))
		}
	})
}

func TestDay_TheYearHasASquareForEachDay(t *testing.T) {
	h := dayHub(t)
	// a week in which the summer time begins is as long as the others
	h.front.edits("/api/state", func(reply map[string]any) {
		if day, ok := reply["day"].(map[string]any); ok {
			day["year"] = map[string]any{"first": "2026-03-01", "done": []int{0, 1, 2, 3, 4, 1, 1, 0, 90}}
		}
	})
	p := h.dayPage(15, look{}, building("Fix the hook", "app", 3, 2))
	assert.Equal(t, []string{"", "35%", "55%", "77%", "100%", "35%", "35%", "", "100%"}, p.each(".year i", "n.style.getPropertyValue('--share')"))
	cells := p.each(".year i", "n.style.gridArea + ' ' + n.title")
	assert.Equal(t, []string{"2 / 1 Mon, Mar 2: 1 task done", "2 / 2 Mon, Mar 9: 90 tasks done"}, []string{cells[1], cells[8]})
	assert.Equal(t, "102 done in the last year", p.text(".days span"))
}

func TestDay_StartsAtItsTopAfterAScrolledList(t *testing.T) {
	h := dayHub(t)
	h.commits(nil)
	for n := range 9 {
		h.work(fmt.Sprintf("S%d", n), fmt.Sprintf("Task %d", n), "app")
	}
	p := h.open(look{height: 180})
	p.eval("() => { document.getElementById('board').scrollTop = 1e4; }")
	assert.Greater(t, p.num(boardTop), 100.0)
	for n := range 9 {
		h.claude(fmt.Sprintf("S%d", n)).run("finish", "done")
	}
	h.sql("UPDATE tasks SET archived = ?", store.Now())
	p.until("document.querySelector('.calm') !== null")
	assert.Greater(t, p.num("((b) => b.scrollHeight - b.clientHeight)(document.getElementById('board'))"), 50.0)
	assert.Zero(t, p.num(boardTop))
}

func TestDay_IsThatOfTheNewestResult(t *testing.T) {
	yesterday := []string{"Yesterday", "Where the time went", "Tasks by day"}
	t.Run("the day after it", func(t *testing.T) {
		p := dayHub(t).dayPage(15, look{}, building("Fix the hook", "app", 20, 19))
		assert.Equal(t, "1done yesterday", p.texts(".figures div")[0])
		assert.Equal(t, yesterday, get[[]string](p, dayParts))
		assert.Zero(t, p.count(".scale .now"))
	})
	t.Run("after midnight", func(t *testing.T) {
		p := dayHub(t).dayPage(0, look{}, building("Fix the hook", "app", 16, 1))
		assert.Equal(t, "1done yesterday", p.texts(".figures div")[0])
		assert.Equal(t, yesterday, get[[]string](p, dayParts))
		assert.Zero(t, p.count(".scale .now"))
	})
	t.Run("without what ran after it", func(t *testing.T) {
		h := dayHub(t)
		h.commits(nil)
		ids := h.calm(building("Fix the hook", "app", 20, 0.1))
		h.stood(ids[0], 19, 0.2)
		h.sql("UPDATE tasks SET reported = ? WHERE id = ?", store.Now()-19*3600, ids[0])
		p := h.open(look{zone: midday()})
		p.waitFor(".calm")
		assert.Equal(t, []string{"1done yesterday", "1h 0mof work", "1h 0mthe longest task", "1at once at most"}, p.texts(".figures div"))
		assert.Equal(t, "the last task ended 19h ago", p.text(".calm > h2 span"))
		assert.Equal(t, 1, p.count(".runs i"))
	})
	t.Run("without what ran before its midnight", func(t *testing.T) {
		p := dayHub(t).dayPage(1, look{}, building("Late", "late", 3, 0.5), ran{"Early", "early", []spent{{0.9, 0.7, "planning"}}})
		now := time.Now()
		late := time.Hour + now.Sub(now.Truncate(time.Hour)) - 30*time.Minute
		told := func(d time.Duration) string {
			if d >= time.Hour {
				return fmt.Sprintf("%dh %dm", int(d.Hours()), int(d.Minutes())%60)
			}
			return fmt.Sprintf("%dm", int(d.Minutes()))
		}
		figures := p.texts(".figures b")
		assert.Equal(t, "2", figures[0])
		// a minute can end between the two clocks
		assert.Contains(t, []string{told(late + 12*time.Minute), told(late + 11*time.Minute)}, figures[1])
		assert.Contains(t, []string{told(late), told(late - time.Minute)}, figures[2])
		assert.Equal(t, "00:00", p.texts(".scale span")[0])
		assert.Equal(t, []string{"late", "early"}, p.texts(".hours .place"))
	})
}

func TestDay_ATaskFiledLongAgoOpensAndLeavesNoRowInCompleted(t *testing.T) {
	h := dayHub(t)
	p := h.dayPage(15, look{}, building("Fix the hook", "app", 50, 49))
	assert.Equal(t, "1", p.text(".figures b"))
	p.click(".runs i")
	p.until(taskOpened + " === 'Fix the hook'")
	p.rounds()
	assert.True(t, p.sees("#inspect"))
	p.press("Escape")
	p.until("document.getElementById('inspect').hidden")
	// both within one round, so that the server is never asked for the task
	p.eval(`() => { document.querySelector('.runs i').click(); document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true })); }`)
	p.until("document.getElementById('inspect').hidden")
	p.quiet()
	p.click("#to-done")
	p.until("document.querySelector('#board .empty')?.textContent === 'Nothing completed in the last 24 hours.'")
}

func TestDay_OffersTheNewestItemsOfBothForges(t *testing.T) {
	h := dayHub(t)
	h.session(agtermtest.Session{ID: "W", Name: "web", Cwd: h.checkout("web", gitlabHost)})
	h.session(agtermtest.Session{ID: "G", Name: "app", Cwd: h.checkout("app")})
	for number := 1; number <= 4; number++ {
		h.found(item{number: number, title: fmt.Sprintf("a pull %d", number), at: store.Now() - float64(3600*(20-2*number))})
		h.found(item{number: number, title: fmt.Sprintf("an issue %d", number), forge: forge.GitLab, repo: "owner/web", kind: "issue", at: store.Now() - float64(3600*(21-2*number))})
	}
	h.found(item{number: 9, title: "for others", section: "waiting"})
	p := h.open()
	p.until("document.querySelectorAll('.offer').length === 6")
	assert.Equal(t, []string{"an issue 2", "a pull 2", "an issue 3", "a pull 3", "an issue 4", "a pull 4"}, p.texts(".offer p"))
	assert.Equal(t, "newest from GitHub and GitLab", p.text(".offers h3 span"))
	p.click(".offer:nth-child(6)")
	p.until(itemTold + ".includes('an issue 4')")
	assert.Contains(t, p.attr("#to-gitlab", "class"), "on")
	p.press("Escape", "Escape")
	p.until("document.querySelector('.calm') !== null && !document.getElementById('tasks').hidden")
	p.press("ArrowUp")
	p.until(itemTold + ".includes('a pull 4')")
}

func TestDay_ATaskBringsTheListBack(t *testing.T) {
	h := dayHub(t)
	p := h.open()
	assert.True(t, p.sees(".calm"))
	h.work("S1", "one", "app")
	p.until("document.querySelectorAll('#board .task').length === 1 && !document.querySelector('.calm')")
}
