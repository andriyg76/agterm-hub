//go:build e2e

package e2e

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/umputun/agterm-hub/app/forge/program"
)

func signedOut(program.Command) ([]byte, error) {
	return nil, &program.ExitError{Code: 1, Errors: "You are not logged into any GitHub hosts. To log in, run: gh auth login"}
}

func TestForgeTabs_OneComesOnceItsToolWorks(t *testing.T) {
	h := newHub(t)
	h.atForge()
	h.found(item{number: 5, title: "a new one"})
	h.programs.answer("gh auth status", signedOut)
	h.restart()
	p := h.open()
	p.quiet()
	assert.False(t, p.sees("#to-github"))
	assert.True(t, p.sees("#to-chat"))
	h.programs.answer("gh auth status", says(""))
	h.restart()
	p.reload()
	p.click("#to-github")
	p.until("document.querySelectorAll('#item-list .item').length === 1")
}

func TestForgeTabs_OneGoesWithItsTool(t *testing.T) {
	h := newHub(t, setup{looks: time.Millisecond})
	h.programs.answer("gh auth status", signedOut)
	p := h.open()
	h.atForge()
	p.untilHere("nobody is logged in", func() bool { return len(h.programs.ran("gh auth status")) == 1 })
	p.until("document.getElementById('to-github').hidden")
	assert.True(t, p.sees("#tasks"))
}

func TestForgeTabs_NamedReposNeedNoSession(t *testing.T) {
	h := newHub(t, setup{settings: map[string]string{"github-repos": "owner/app"}})
	h.found(item{number: 5, title: "a new one"})
	p := h.open()
	assert.False(t, p.sees("#to-gitlab"))
	p.click("#to-github")
	p.until("document.querySelectorAll('#item-list .item').length === 1")
}
