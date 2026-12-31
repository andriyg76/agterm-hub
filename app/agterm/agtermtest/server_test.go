package agtermtest

import (
	"bufio"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// raw sends bytes and gives what comes back until the connection ends.
func raw(t *testing.T, a *App, line string) string {
	t.Helper()
	conn, err := (&net.Dialer{Timeout: time.Second}).DialContext(t.Context(), "unix", a.Socket())
	require.NoError(t, err)
	defer conn.Close()
	_, err = conn.Write([]byte(line))
	require.NoError(t, err)
	// a line that is whole or too long can have its answer already, which ends the connection
	if err = conn.(*net.UnixConn).CloseWrite(); !errors.Is(err, syscall.ENOTCONN) {
		require.NoError(t, err)
	}
	res, _ := bufio.NewReader(conn).ReadString('\n')
	return res
}

// send does a command and gives its result, or the reason of the refusal.
func send(t *testing.T, a *App, cmd, target, args string) (res map[string]any, refused string) {
	t.Helper()
	line, err := json.Marshal(map[string]any{"cmd": cmd, "target": target, "args": json.RawMessage(args)})
	require.NoError(t, err)
	var reply struct {
		OK     bool
		Result map[string]any
		Error  string
	}
	require.NoError(t, json.Unmarshal([]byte(raw(t, a, string(line)+"\n")), &reply))
	assert.Equal(t, reply.OK, reply.Error == "")
	return reply.Result, reply.Error
}

// done is send for a command that has to work.
func done(t *testing.T, a *App, cmd, target, args string) map[string]any {
	t.Helper()
	res, refused := send(t, a, cmd, target, args)
	require.Empty(t, refused, cmd)
	return res
}

func TestApp_RefusesWhatAgtermDoesNotKnow(t *testing.T) {
	app := Start(t)
	id := app.AddSession(Session{})
	for line, want := range map[string]string{
		`{"cmd":"session.clsoe"}`: "invalid request: unknown command session.clsoe",
		`{"cmd":"session.close","target":"` + id + `","args":{"undo":true}}`:                                `invalid request: session.close: unknown argument "undo"`,
		`{"cmd":"session.close","target":"` + id + `","args":{"Undoable":true}}`:                            `invalid request: session.close: unknown argument "Undoable"`,
		`{"cmd":"review.answer","args":{"review":{"id":"V1","answers":{"cards":{"A1":{"pick":["Yes"]}}}}}}`: `invalid request: review.answer: unknown argument "pick"`,
		`{"cmd":"session.companion.new","target":"` + id + `","args":{"tintOn":"icon"}}`:                    "invalid request: session.companion.new: a list was expected",
		`{"cmd":"tree","args":[]}`:                    "invalid request: tree: an object was expected",
		`{"cmd":"session.text","args":{"all":"yes"}}`: "invalid request: session.text: json",
		`{"cmd":"tree","params":{}}`:                  `invalid request: unknown argument "params"`,
		`{"cmd":5}`:                                   "invalid request: json",
		`[1]`:                                         "invalid request: an object was expected",
		"\n":                                          "request too large or read failed",
		`{"cmd":"tree","target":"` + strings.Repeat("a", 1<<20): "request too large or read failed",
	} {
		var reply struct {
			OK    bool
			Error string
		}
		require.NoError(t, json.Unmarshal([]byte(raw(t, app, line)), &reply), line[:min(80, len(line))])
		assert.False(t, reply.OK)
		assert.Contains(t, reply.Error, want)
	}
	_, there := app.Session(id)
	assert.True(t, there)
}

func TestApp_Faults(t *testing.T) {
	app := Start(t)
	id := app.AddSession(Session{Name: "app"})
	rename := func(name string) string {
		return raw(t, app, `{"cmd":"session.rename","target":"`+id+`","args":{"name":"`+name+`"}}`)
	}
	tbl := []struct {
		name  string
		fault Fault
		reply string
		done  bool
	}{
		{"refused", Fault{Refuse: "not now"}, `{"error":"not now","ok":false}` + "\n", false},
		{"the reply is lost", Fault{Drop: true}, "", true},
		{"nothing happened", Fault{Drop: true, Undone: true}, "", false},
		{"another host", Fault{Unanswered: true, Undone: true},
			`{"ok":false,"unanswered":true,"error":"the other host did not answer in time"}` + "\n", false},
		{"for another command", Fault{Cmd: "tree", Refuse: "not now"}, `{"ok":true,"result":{"id":"` + id + `"}}` + "\n", true},
	}
	for _, tt := range tbl {
		t.Run(tt.name, func(t *testing.T) {
			app.Fail(tt.fault)
			assert.Equal(t, tt.reply, rename(tt.name))
			s, _ := app.Session(id)
			assert.Equal(t, tt.done, s.Name == tt.name)
			app.Recover()
		})
	}
	app.Fail(Fault{Half: true})
	half := rename("half")
	assert.True(t, strings.HasPrefix(half, `{"ok":true`) && !strings.HasSuffix(half, "\n"))
	app.Fail(Fault{Refuse: "not now", Times: 2})
	assert.Contains(t, rename("a")+rename("a"), "not now")
	assert.Contains(t, rename("a"), `"ok":true`)
}

func TestApp_QuitEndsWhatIsOnItsWay(t *testing.T) {
	app := Start(t)
	app.Fail(Fault{Before: time.Hour})
	app.Fail(Fault{After: time.Hour})
	replies := make(chan string, 2)
	for range 2 {
		go func() {
			conn, err := net.Dial("unix", app.Socket())
			if err != nil {
				replies <- err.Error()
				return
			}
			_, _ = conn.Write([]byte(`{"cmd":"version"}` + "\n"))
			res, _ := bufio.NewReader(conn).ReadString('\n')
			replies <- res
		}()
	}
	silent, err := net.Dial("unix", app.Socket())
	require.NoError(t, err)
	defer silent.Close()
	require.Eventually(t, func() bool { return len(app.Requests()) == 2 }, 5*time.Second, time.Millisecond)
	app.Quit()
	assert.Empty(t, <-replies+<-replies)
	_, err = net.Dial("unix", app.Socket())
	require.ErrorIs(t, err, os.ErrNotExist)
}

func TestApp_StartsAgain(t *testing.T) {
	app := Start(t)
	id := app.AddSession(Session{Left: Pane{Mail: []Mail{{ID: "M1"}}}})
	require.EqualError(t, app.Listen(app.Socket()), "it listens already")
	app.Crash()
	app.Crash()
	_, err := net.Dial("unix", app.Socket())
	require.ErrorIs(t, err, syscall.ECONNREFUSED)
	require.NoError(t, app.Listen(app.Socket()))
	done(t, app, "version", "", `{}`)
	done(t, app, "restore.mode", "", `{}`)
	s, there := app.Session(id)
	assert.True(t, there)
	assert.Empty(t, s.Left.Mail)
	require.ErrorContains(t, New().Listen(filepath.Join(t.TempDir(), "none", "s")), "listen")
	require.ErrorContains(t, New().Listen(filepath.Dir(app.Socket())), "put the socket in its place")
}

func TestApp_KeepsTheRequests(t *testing.T) {
	app := Start(t)
	id := app.AddSession(Session{})
	done(t, app, "session.rename", id, `{"name":"fix"}`)
	send(t, app, "session.rename", "other", `{"name":"fix"}`)
	done(t, app, "version", "", `null`)
	assert.Equal(t, []Request{{Cmd: "session.rename", Target: id, Args: map[string]any{"name": "fix"}},
		{Cmd: "session.rename", Target: "other", Args: map[string]any{"name": "fix"}}}, app.Requests("session.rename"))
	assert.Len(t, app.Requests(), 3)
	app.ForgetRequests()
	assert.Empty(t, app.Requests())
}
