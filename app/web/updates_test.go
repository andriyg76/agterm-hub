package web

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/umputun/agterm-hub/app/store"
	"github.com/umputun/agterm-hub/app/web/mocks"
)

func TestUpdates_ThePageAsksAndInstalls(t *testing.T) {
	s := newServer(t, &mocks.WindowMock{})
	var refused error
	left := 0
	m := &mocks.UpdatesMock{
		EnterFunc:   func() (func(), bool) { return func() { left++ }, true },
		NewsFunc:    func(string, bool) any { return map[string]string{"version": "1.3.0"} },
		InstallFunc: func() error { return refused },
		KeepFunc:    func() error { return nil },
	}
	s.updates = m
	w := ask(s, http.MethodGet, "/api/update?page=p1&begun=1", "")
	assert.JSONEq(t, `{"version":"1.3.0"}`, w.Body.String())
	assert.True(t, m.NewsCalls()[0].Begun)
	assert.Equal(t, "p1", m.NewsCalls()[0].Page, "a window can have more than one")
	assert.Empty(t, m.EnterCalls(), "a look holds nothing back")

	w = ask(s, http.MethodPost, "/api/update", "{}")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Equal(t, 1, left)
	w = ask(s, http.MethodPost, "/api/update-keep", "{}")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Len(t, m.KeepCalls(), 1)
	assert.Len(t, m.InstallCalls(), 1)
	refused = store.RefusedError("There is nothing to install here")
	w = ask(s, http.MethodPost, "/api/update", "{}")
	assert.NotEqual(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "nothing to install")
}

func TestUpdates_NothingChangesWhileANewVersionTakesOver(t *testing.T) {
	win := &mocks.WindowMock{}
	s := newServer(t, win)
	s.updates = &mocks.UpdatesMock{EnterFunc: func() (func(), bool) { return nil, false }}
	for _, path := range []string{"/api/settings-text", "/api/setting", "/api/update"} {
		w := ask(s, http.MethodPost, path, "{}")
		assert.NotEqual(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "Try again in a moment")
	}
}
