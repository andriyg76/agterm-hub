//go:build e2e

package e2e

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

// repo is a project as git makes one, which is found without a session in it.
func (h *hub) repo(name string) string {
	h.t.Helper()
	folder := h.project(name)
	require.NoError(h.t, os.WriteFile(filepath.Join(folder, ".git", "HEAD"), []byte("ref: refs/heads/master\n"), 0o600))
	return folder
}

func TestStart_AWindowWithoutAProjectGetsOneFromTheDialogOfTheMac(t *testing.T) {
	h := newHub(t)
	folder := h.repo("app")
	picks := make(chan string, 1)
	h.params.Pick = func(context.Context) (string, error) { return <-picks, nil }
	h.restart()
	p := h.open()
	button := "#board >> text=Add a folder…"
	p.waitFor(".no-project")
	p.click(button)
	picks <- h.root
	p.until("document.getElementById('said').matches('.err')")
	assert.Contains(t, p.said(), "home folder")
	p.click(button)
	picks <- ""
	p.until("document.getElementById('said').textContent === ''")
	assert.Empty(t, h.config.Settings().ProjectFolders)

	p.click(button)
	picks <- folder + "/"
	p.until("document.querySelector('.no-project') === null")
	assert.Equal(t, []string{folder}, h.config.Settings().ProjectFolders)
	assert.Contains(t, p.text("#board"), "It can work in one project")
	for _, sent := range h.front.posts("/api/pick-folder") {
		assert.Empty(t, sent)
	}
}

func TestStart_AFolderIsAddedAtItsSetting(t *testing.T) {
	h := newHub(t)
	app, web := h.repo("app"), h.repo("web")
	require.NoError(t, h.config.Set("project-folders", &app))
	var failed error
	h.params.Pick = func(context.Context) (string, error) { return web, failed }
	h.restart()
	p := h.open()
	p.settings("Projects")
	field, button := "document.getElementById('set-project-folders').value", ".setting >> text=Add a folder…"
	p.fill("#set-project-folders", app+", ~/dev")
	p.click(button)
	p.until(field + " === " + quoted(app+", ~/dev, "+web))
	assert.Equal(t, []string{app, "~/dev", web}, h.config.Settings().ProjectFolders)
	failed = errors.New("no dialog here")
	p.click(button)
	p.until("document.querySelector('.setting .err')?.textContent === 'no dialog here'")
	assert.Equal(t, []string{app, "~/dev", web}, h.config.Settings().ProjectFolders)
}
