//go:build e2e

package e2e

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTasks_StandUnderTheirProjectsInAFixedOrder(t *testing.T) {
	h := newHub(t)
	p, _, _, _ := h.three()
	assert.Equal(t, []string{"app", "web"}, p.texts(".project h2"))
	assert.Equal(t, []string{"one", "three", "two"}, p.titles())
	h.claude("S1").run("stage", "planning", "reading")
	p.until("document.querySelector('.task.new p')?.textContent === 'reading'")
	assert.Equal(t, []string{"one", "three", "two"}, p.titles())
}

func TestTasks_TheArrowsOpenATaskAndEscLeavesIt(t *testing.T) {
	h := newHub(t)
	p, _, _, _ := h.three()
	assert.Equal(t, "box", p.str(focused))
	for _, step := range [][2]string{{"ArrowUp", "two"}, {"ArrowUp", "three"}, {"ArrowDown", "two"}, {"ArrowDown", ""}, {"ArrowUp", "two"}, {"Escape", ""}} {
		p.press(step[0])
		assert.Equal(t, step[1], p.title(), step[0])
	}
	p.press("ArrowUp")
	assert.Equal(t, "To · web · two", p.bound())
}

func TestBox_AnArrowInsideALongerTextStaysInTheText(t *testing.T) {
	h := newHub(t)
	p, _, _, _ := h.three()
	p.types("one")
	p.press("Shift+Enter")
	p.types("two")
	assert.Equal(t, "one\ntwo", p.box())
	p.press("ArrowUp")
	assert.Empty(t, p.title())
	p.press("ArrowUp")
	assert.Equal(t, "two", p.title())
}
