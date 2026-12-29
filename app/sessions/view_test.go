package sessions

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/umputun/agterm-hub/app/agterm"
	"github.com/umputun/agterm-hub/app/agterm/agtermtest"
)

func TestCenter_ViewTakesThePlaceOfTheLastOne(t *testing.T) {
	r := newRig(t)
	c := r.center(func(s *agtermtest.Session) { s.Overlays = []agtermtest.Overlay{overlay(pageURL, "left")} })
	require.NoError(t, c.OpenView(t.Context(), agterm.Overlay{URL: "https://example.com/", Browse: true, Pane: agterm.Right, SizePercent: 10}))
	require.NoError(t, c.OpenView(t.Context(), agterm.Overlay{Markdown: "/tmp/a.md"}))
	assert.Equal(t, []string{pageURL, "/tmp/a.md"}, r.pages(c))
	s, _ := r.app.Session(c.hub.Session)
	assert.Equal(t, []any{"", 95}, []any{s.Overlays[1].Pane, s.Overlays[1].SizePercent})
	require.NoError(t, c.CloseView(t.Context(), r.node(t, c.hub.Session)))
	require.NoError(t, c.CloseView(t.Context(), r.node(t, c.hub.Session)))
	assert.Equal(t, []string{pageURL}, r.pages(c))
}

func TestCenter_ViewLeavesWhatTheUserOpened(t *testing.T) {
	r := newRig(t)
	c := r.center(func(s *agtermtest.Session) { s.Overlays = []agtermtest.Overlay{{Kind: "text", Source: "/tmp/his.txt"}} })
	require.ErrorContains(t, c.OpenView(t.Context(), agterm.Overlay{URL: "https://example.com/"}), "open it over the page: ")
	assert.Equal(t, []string{"/tmp/his.txt"}, r.pages(c))
}

func TestCenter_RevmuxPageOfAnEarlierServerIsClosed(t *testing.T) {
	r := newRig(t)
	c := r.center(func(s *agtermtest.Session) {
		s.Overlays = []agtermtest.Overlay{overlay("http://127.0.0.1:4200/"+strings.Repeat("A2", 13)+"/", "")}
	})
	r.app.Fail(agtermtest.Fault{Cmd: "session.overlay.close", Refuse: "busy"})
	require.EqualError(t, c.OpenView(t.Context(), agterm.Overlay{Text: "/tmp/a.txt"}), "close the last view: busy")
	require.NoError(t, c.OpenView(t.Context(), agterm.Overlay{Text: "/tmp/a.txt"}))
	assert.Equal(t, []string{"/tmp/a.txt"}, r.pages(c))
	r.app.Close(c.hub.Session)
	require.ErrorIs(t, c.OpenView(t.Context(), agterm.Overlay{Text: "/tmp/a.txt"}), errClosed)
	r.app.Fail(agtermtest.Fault{Cmd: "tree", Refuse: "busy"})
	require.ErrorContains(t, c.OpenView(t.Context(), agterm.Overlay{Text: "/tmp/a.txt"}), "busy")
}
