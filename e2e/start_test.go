//go:build e2e

package e2e

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStart_AutopilotSaysWhatItDoesBeforeTheFirstTime(t *testing.T) {
	h := newHub(t)
	h.itemOf(5, "one")
	h.atForge()
	h.trio()
	h.sql("DELETE FROM marks")
	atItems := func(p *page) { p.click("#to-github"); p.waitFor("#item-list .item") }
	for name, turn := range map[string]func(p *page){
		"the switch":         func(p *page) { p.click("#pilot") },
		"new work":           func(p *page) { p.click("#by-itself") },
		"a task":             func(p *page) { p.openTask("two"); p.click("#inspect .tool.pilot") },
		"the key":            func(p *page) { p.openTask("two"); p.press("Control+o") },
		"the menu":           func(p *page) { p.menu(".task h3"); p.choose("Turn autopilot on") },
		"picked tasks":       func(p *page) { p.click(".task h3", "Meta"); p.press("Control+o") },
		"beside a review":    func(p *page) { atItems(p); p.openItem("one"); p.click("#item-about .tool.pilot") },
		"a review by a menu": func(p *page) { atItems(p); p.menu("#item-list .item"); p.choose("Start a review on autopilot") },
	} {
		t.Run(name, func(t *testing.T) {
			p := h.at(t).open()
			turn(p)
			p.until("document.getElementById('stopping').open")
			assert.Equal(t, "Turn on autopilot?", p.text("#stopping h2"))
			p.press("Escape")
			p.quiet()
			assert.Equal(t, 0, p.count(".tool.pilot[aria-pressed=true], #pilot[aria-pressed=true], #by-itself[aria-pressed=true]"))
		})
	}
	assert.Empty(t, slices.Concat(h.front.posts("/api/autopilot"), h.front.posts("/api/pilot"), h.front.posts("/api/begin"), h.front.posts("/api/autopilot-known")))
}

func TestStart_AutopilotIsConfirmedOnce(t *testing.T) {
	h := newHub(t)
	_, two, _ := h.trio()
	h.sql("DELETE FROM marks")
	p := h.open()
	h.front.stand("/api/autopilot-known", answer(500, map[string]string{"error": "the record is locked"}))
	p.click("#pilot")
	p.press("1")
	p.until("document.querySelector('#stopping .err')?.textContent === 'the record is locked'")
	assert.Empty(t, h.front.posts("/api/autopilot"))
	h.front.stand("/api/autopilot-known", nil)
	p.press("1")
	p.until("document.getElementById('pilot').getAttribute('aria-pressed') === 'true'")
	assert.False(t, p.is("document.getElementById('stopping').open"))
	p.click("#pilot")
	p.until("document.getElementById('pilot').getAttribute('aria-pressed') === 'false'")

	p.quiet()
	h.restart()
	p = h.open()
	p.openTask("two")
	p.press("Control+o")
	p.untilHere("the task is on autopilot", func() bool { return h.task(two).Pilot == 1 })
	assert.Len(t, h.front.posts("/api/autopilot-known"), 2)
}
