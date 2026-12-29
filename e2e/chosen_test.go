//go:build e2e

package e2e

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// pickedTasks are the titles of the picked tasks and what the bar over the list says of them.
func (p *page) pickedTasks() (titles []string, bar string) {
	p.t.Helper()
	if p.sees("#chosen") {
		bar = p.text("#chosen b")
	}
	return p.texts("#board .task.picked h3"), bar
}

func TestChosen_TasksArePickedByTheKeysOfAMac(t *testing.T) {
	h := newHub(t)
	p, _, _, _ := h.three()
	h.claude("S2").run("stage", "reviewing", "reading")
	p.waitFor("#statuses .status")
	are := func(bar string, titles ...string) {
		t.Helper()
		picked, said := p.pickedTasks()
		assert.Equal(t, bar, said)
		assert.ElementsMatch(t, titles, picked)
	}
	const top = "document.getElementById('board').getBoundingClientRect().top"
	p.press("Control+s")
	p.until("document.querySelectorAll('#board > .task').length === 3")
	p.openTask("one")
	before := p.num(top)
	p.click("#board >> text=three", "Shift")
	assert.InDelta(t, before, p.num(top), 0)
	are("3 picked", "one", "two", "three")
	assert.Equal(t, []string{"", "one"}, []string{p.str("String(getSelection())"), p.title()})
	assert.False(t, p.sees("#statuses"))
	// the next one from there takes the place of the last
	p.click("#board >> text=two", "Shift")
	are("2 picked", "one", "two")
	p.click("#board >> text=one", "Meta")
	p.types("later")
	are("1 picked", "two")
	assert.Equal(t, "later", p.box())
	p.press("Escape")
	are("")
	assert.Equal(t, "one", p.title())
	assert.True(t, p.sees("#statuses"))
	p.press("Control+u", "Space")
	p.click("#board .task:has(h3:text-is('three')) .check")
	are("2 picked", "one", "three")
	assert.Empty(t, p.box())
	p.click("#to-done")
	p.click("#to-tasks")
	are("")
}
