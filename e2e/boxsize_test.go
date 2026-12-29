//go:build e2e

package e2e

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/umputun/agterm-hub/app/agterm/agtermtest"
	"github.com/umputun/agterm-hub/app/store"
)

const chatAtEnd = "((n) => n.scrollHeight - n.scrollTop - n.clientHeight < 2)(document.getElementById('dialogue'))"

type edges struct {
	Left, Top, Right, Bottom, Height float64
}

// placesOf are where the box, what stands around it and the list are, nil for what is out of sight.
func (p *page) placesOf() map[string]*edges {
	p.t.Helper()
	return get[map[string]*edges](p, `Object.fromEntries(['#field', '#box', '.wipe', '#send', '#fresh', '#board'].map((at) => {
  const n = document.querySelector(at), r = n?.checkVisibility() ? n.getBoundingClientRect() : null;
  return [at, r && { Left: r.left, Top: r.top, Right: r.right, Bottom: r.bottom, Height: r.height }]; }))`)
}

func TestBox_IsOneRowAndGrowsByItsLinesWhileTheListStays(t *testing.T) {
	h := newHub(t)
	p, _, _, _ := h.three()
	p.openTask("one")
	p.waitFor("#lines .you")
	rest := p.placesOf()
	assert.Nil(t, rest["#send"])
	assert.Nil(t, rest[".wipe"])
	p.types("a")
	one := p.placesOf()
	assert.Equal(t, rest["#field"], one["#field"])
	assert.Equal(t, rest["#box"].Top, one["#box"].Top) //nolint:testifylint // the same place to the pixel
	assert.Nil(t, one["#fresh"])
	assert.LessOrEqual(t, one[".wipe"].Right, one["#send"].Left)
	height := one["#field"].Height
	for range 4 {
		p.press("Shift+Enter")
		p.types("b")
		now := p.placesOf()
		assert.Greater(t, now["#field"].Height, height)
		height = now["#field"].Height
		assert.Equal(t, rest["#board"], now["#board"])
		assert.Equal(t, []float64{now["#send"].Right, rest["#field"].Bottom}, []float64{now[".wipe"].Right, now["#field"].Bottom})
		assert.LessOrEqual(t, now[".wipe"].Bottom, now["#send"].Top)
		assert.LessOrEqual(t, now["#box"].Right, now["#send"].Left)
	}
	p.press("Enter")
	p.until(boxSent)
	assert.Equal(t, rest["#field"], p.placesOf()["#field"])
}

func TestBox_FitsItsTextAfterTheWindowChanged(t *testing.T) {
	h := newHub(t)
	p := h.open(look{width: 1500})
	height := p.num("document.getElementById('field').offsetHeight")
	p.types(strings.Repeat("a text of some words ", 3))
	for _, width := range []int{940, 420, 1500} {
		p.size(width, 700)
		p.until("((b) => b.scrollHeight <= b.clientHeight)(document.getElementById('box'))")
	}
	p.untilHere("it is one row again", func() bool { return p.num("document.getElementById('field').offsetHeight") == height })
}

func TestBox_ShowsWhetherATextStartsSomethingNewAlsoWhileItIsEmpty(t *testing.T) {
	const starts = "document.getElementById('field').classList.contains('starts')"
	h := newHub(t)
	h.work("S1", "one", "app")
	h.answered("what runs?", "Nothing.")
	p := h.open()
	assert.True(t, p.is(starts))
	p.openTask("one")
	p.until("!" + starts)
	p.press("Control+n")
	p.until(starts)
	p.press("Control+j")
	p.until("document.querySelector('.chat-row') !== null && " + starts)
	p.click(".chat-row")
	p.until("!" + starts)
}

func TestBox_ACompletedTaskWithItsSessionOpenKeepsTheButtonForSeparateWork(t *testing.T) {
	h := newHub(t)
	h.session(agtermtest.Session{ID: "S1", Name: "one", Cwd: h.project("app")})
	c := h.claude("S1")
	c.talk(prompt("go"))
	c.run("add", "one")
	c.run("finish", "done")
	p := h.open()
	p.until("document.getElementById('done-count').textContent === '1'")
	p.openTask("one")
	p.types("one more")
	p.click("#fresh")
	p.types("and something else")
	p.press("Enter")
	p.until(boxSent)
	sent := h.newest(store.AuthorUser)
	assert.Equal(t, []string{"and something else", store.ContextSeparate}, []string{sent.Text, sent.Context})
}

func TestBox_AnOpenChatStaysAtItsEndAsTheBoxGrowsOrTheWindowGetsShorter(t *testing.T) {
	h := newHub(t)
	h.answered("what runs?", strings.Repeat("- one\n", 60))
	p := h.open()
	p.press("Control+j")
	p.click(".chat-row")
	p.until("document.querySelectorAll('.reply li').length === 60")
	p.quiet()
	h.front.stand("/api/state", func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) })
	p.until("document.getElementById('said').textContent.startsWith('Cannot refresh') && " + chatAtEnd)
	h.front.stand("/api/state", nil)
	for _, word := range []string{"one", "two", "three"} {
		p.types(word)
		p.press("Shift+Enter")
	}
	p.quiet()
	require.True(t, p.is(chatAtEnd))
	for less := 10; less < 60; less += 10 {
		p.size(1100, 760-less)
		p.eval("new Promise((done) => frame(() => frame(done)))")
	}
	p.until(chatAtEnd)
}

func TestPage_FitsANarrowWindow(t *testing.T) {
	h := newHub(t)
	p, _, _, _ := h.three()
	for _, width := range []int{420, 620, 900, 1400} {
		p.size(width, 700)
		for step, keys := range [][]string{{}, {"ArrowUp"}, {"Escape", "Control+j"}, {"Escape"}} {
			p.press(keys...)
			p.eval("new Promise((done) => frame(() => frame(done)))")
			if step == 0 {
				assert.Equal(t, width > 930, p.sees("#overview"), width)
			}
			assert.True(t, p.is("document.documentElement.scrollWidth <= innerWidth && document.querySelector('footer').getBoundingClientRect().bottom <= innerHeight"), "%d %v", width, keys)
		}
	}
}
