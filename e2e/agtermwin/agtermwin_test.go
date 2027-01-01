//go:build agtermwin

// Package agtermwin drives a real agterm-win with the hub's own client, one check for each command the hub sends. It
// needs an interactive Windows desktop and AGTERM_WIN_APP, the folder of agterm.exe (a portable build unpacked) or
// agterm-win.exe (the output of agterm-win's stage.ps1):
//
//	go test -tags agtermwin -count=1 -v ./e2e/agtermwin/
package agtermwin

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/umputun/agterm-hub/app/agterm"
)

func TestAgtermWin(t *testing.T) { //nolint:gocyclo // one check after another for each command the hub sends
	c, window := start(t)
	ctx := t.Context()

	version, verr := c.Version(ctx)
	if verr != nil || version == "" {
		t.Fatalf("version: %q, %v", version, verr)
	}
	t.Logf("agterm-win %s", version)

	session, serr := c.NewSession(ctx, agterm.NewSession{Window: window, Workspace: "hub", Name: "hub probe", Select: true})
	if serr != nil {
		t.Fatalf("session.new: %v", serr)
	}
	var companion string

	t.Run("tree", func(t *testing.T) {
		if node := find(t, c, window, session); node.Name != "hub probe" || node.Workspace != "hub" {
			t.Errorf("session in the tree: %+v", node)
		}
	})
	t.Run("type and text", func(t *testing.T) {
		if err := c.Type(ctx, agterm.Input{Window: window, Session: session, Text: "echo hub-typed-42\n"}); err != nil {
			t.Fatalf("session.type: %v", err)
		}
		waitText(t, c, window, session, "hub-typed-42")
	})
	t.Run("paste", func(t *testing.T) {
		if err := c.Paste(ctx, agterm.Input{Window: window, Session: session, Text: "echo hub-pasted-42"}); err != nil {
			t.Fatalf("session.paste.text: %v", err)
		}
		if err := c.Type(ctx, agterm.Input{Window: window, Session: session, Text: "\n"}); err != nil {
			t.Fatalf("session.type: %v", err)
		}
		waitText(t, c, window, session, "hub-pasted-42")
	})
	t.Run("rename", func(t *testing.T) {
		if err := c.RenameSession(ctx, window, session, "hub renamed"); err != nil {
			t.Fatalf("session.rename: %v", err)
		}
		if node := find(t, c, window, session); node.Name != "hub renamed" {
			t.Errorf("name after rename: %q", node.Name)
		}
	})
	t.Run("status", func(t *testing.T) {
		if err := c.SetStatus(ctx, agterm.Status{Window: window, Session: session, Status: "active", Blink: true}); err != nil {
			t.Fatalf("session.status: %v", err)
		}
	})
	t.Run("flag", func(t *testing.T) {
		for _, on := range []bool{true, false} {
			if err := c.FlagSession(ctx, window, session, on); err != nil {
				t.Fatalf("session.flag %v: %v", on, err)
			}
		}
	})
	t.Run("snooze", func(t *testing.T) {
		if err := c.Snooze(ctx, window, session, time.Now().Add(time.Hour)); err != nil {
			t.Fatalf("session.snooze: %v", err)
		}
		if err := c.Unsnooze(ctx, window, session); err != nil {
			t.Fatalf("session.unsnooze: %v", err)
		}
	})
	t.Run("hud", func(t *testing.T) {
		if err := c.OpenHUD(ctx, agterm.HUD{Window: window, Session: session, Message: "hub", Detail: "probe"}); err != nil {
			t.Fatalf("session.hud.open: %v", err)
		}
		if err := c.CloseHUD(ctx, window, session); err != nil {
			t.Fatalf("session.hud.close: %v", err)
		}
	})
	t.Run("overlay", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "hub.txt")
		if err := os.WriteFile(file, []byte("hub overlay\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := c.OpenOverlay(ctx, agterm.Overlay{Window: window, Session: session, Text: file}); err != nil {
			t.Fatalf("session.overlay.open: %v", err)
		}
		if err := c.HideOverlay(ctx, window, session, ""); err != nil {
			t.Errorf("session.overlay.hide: %v", err)
		}
		if err := c.ShowOverlay(ctx, window, session, ""); err != nil {
			t.Errorf("session.overlay.show: %v", err)
		}
		if err := c.CloseOverlay(ctx, window, session, ""); err != nil {
			t.Errorf("session.overlay.close: %v", err)
		}
	})
	t.Run("split and focus", func(t *testing.T) {
		if err := c.Split(ctx, window, session); err != nil {
			t.Fatalf("session.split: %v", err)
		}
		if err := c.FocusPane(ctx, window, session, agterm.Right); err != nil {
			t.Fatalf("session.focus: %v", err)
		}
		if node := find(t, c, window, session); !node.HasSplit || !node.SplitFocused {
			t.Errorf("after split and focus: hasSplit %v, splitFocused %v", node.HasSplit, node.SplitFocused)
		}
	})
	t.Run("companion", func(t *testing.T) {
		var err error
		companion, err = c.NewCompanion(ctx, agterm.NewCompanion{Window: window, Parent: session, Name: "hub companion"})
		if err != nil {
			t.Fatalf("session.companion.new: %v", err)
		}
		if node := find(t, c, window, companion); node.Parent != session {
			t.Errorf("companion's parent: %q", node.Parent)
		}
	})
	t.Run("move and select", func(t *testing.T) {
		if err := c.MoveSession(ctx, window, session, "top"); err != nil {
			t.Fatalf("session.move: %v", err)
		}
		if err := c.SelectSession(ctx, window, session); err != nil {
			t.Fatalf("session.select: %v", err)
		}
		if err := c.SelectWindow(ctx, window); err != nil {
			t.Fatalf("window.select: %v", err)
		}
	})
	t.Run("events and restore mode", func(t *testing.T) {
		if _, err := c.Events(ctx, agterm.Cursor{}); err != nil {
			t.Fatalf("events.read: %v", err)
		}
		if _, err := c.Restoring(ctx); err != nil {
			t.Fatalf("restore.mode: %v", err)
		}
	})
	t.Run("review of an unknown id", func(t *testing.T) {
		for cmd, call := range map[string]func() error{
			"review.show":   func() error { _, err := c.Review(ctx, "R1", false); return err },
			"review.answer": func() error { _, err := c.AnswerReview(ctx, "R1", agterm.Answers{}); return err },
			"review.submit": func() error { _, err := c.SubmitReview(ctx, "R1", agterm.Answers{}); return err },
			"review.cancel": func() error { _, err := c.CancelReview(ctx, "R1"); return err },
			"review.move":   func() error { _, err := c.MoveReview(ctx, "R1", session); return err },
			"review.later":  func() error { _, err := c.PutReviewAside(ctx, "R1"); return err },
		} {
			err := call()
			if refused, ok := errors.AsType[*agterm.RefusedError](err); !ok || !strings.Contains(refused.Text, "no such review") {
				t.Errorf("%s: want no such review, got %v", cmd, err)
			}
		}
	})
	t.Run("close checked", func(t *testing.T) {
		if companion == "" {
			t.Skip("no companion")
		}
		if err := c.CloseChecked(ctx, window, session, companion); err != nil {
			t.Fatalf("session.close.checked: %v", err)
		}
		eventually(t, "both gone from the tree", func() bool {
			tree, err := c.Tree(ctx, window)
			return err == nil && !contains(tree, session) && !contains(tree, companion)
		})
	})
}

// start launches agterm-win on a state folder of its own and gives a client of its socket and the id of its window.
func start(t *testing.T) (*agterm.Client, string) {
	t.Helper()
	app := os.Getenv("AGTERM_WIN_APP")
	if app == "" {
		t.Skip("AGTERM_WIN_APP names no agterm-win folder")
	}
	exe := filepath.Join(app, "agterm-win.exe")
	if _, err := os.Stat(exe); err != nil { //nolint:gosec // the folder the one who runs the test names
		exe = filepath.Join(app, "agterm.exe")
	}
	state := t.TempDir()
	// agterm-win names its socket by a hash of the state folder, in a folder of sockets outside AppData
	sockets := filepath.Join(os.Getenv("USERPROFILE"), ".local", "state", "agterm-win")
	before, _ := filepath.Glob(filepath.Join(sockets, "agterm-*.sock"))
	pid := launch(t, exe, state)
	var socket string
	t.Cleanup(func() {
		if t.Failed() {
			screenshot(t)
			if log, err := os.ReadFile(filepath.Join(state, "agterm-win.log")); err == nil {
				t.Logf("agterm-win.log:\n%s", log)
			}
		}
		_ = exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(pid)).Run() //nolint:gosec // the pid it started
		if socket != "" {
			_ = os.Remove(socket) // a killed window leaves its AF_UNIX socket
		}
	})
	eventually(t, "a new control socket in "+sockets, func() bool {
		now, _ := filepath.Glob(filepath.Join(sockets, "agterm-*.sock"))
		for _, path := range now {
			if !slices.Contains(before, path) {
				socket = path
			}
		}
		return socket != ""
	})
	c := agterm.New(socket)
	var window string
	eventually(t, "a window on the control socket", func() bool {
		windows, err := c.Windows(t.Context())
		for _, w := range windows {
			if w.Active || window == "" {
				window = w.ID
			}
		}
		return err == nil && window != ""
	})
	return c, window
}

// launch starts agterm-win through Start-Process and gives its pid. Started by exec, the app inherits this process's
// redirected std handles, and a shell of a session it opens then exits at once.
func launch(t *testing.T, exe, state string) int {
	t.Helper()
	script := "$env:AGTERM_STATE_DIR = '" + state + "'; (Start-Process -FilePath '" + exe + "' -PassThru).Id"
	out, err := exec.Command("powershell", "-NoProfile", "-Command", script).Output() //nolint:gosec // paths of the test
	if err != nil {
		t.Fatalf("start agterm-win: %v", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil {
		t.Fatalf("pid of agterm-win: %q", out)
	}
	return pid
}

// screenshot saves the desktop to AGTERM_WIN_SHOTS, else the current folder.
func screenshot(t *testing.T) {
	dir := os.Getenv("AGTERM_WIN_SHOTS")
	if dir == "" {
		dir = "."
	}
	file, _ := filepath.Abs(filepath.Join(dir, "agtermwin-failed.png"))
	script := `Add-Type -AssemblyName System.Windows.Forms,System.Drawing
$b = [System.Windows.Forms.SystemInformation]::VirtualScreen
$bmp = New-Object System.Drawing.Bitmap $b.Width, $b.Height
[System.Drawing.Graphics]::FromImage($bmp).CopyFromScreen($b.Left, $b.Top, 0, 0, $bmp.Size)
$bmp.Save('` + file + `')`
	if out, err := exec.Command("powershell", "-NoProfile", "-Command", script).CombinedOutput(); err != nil { //nolint:gosec // a path of the test
		t.Logf("screenshot: %v %s", err, out)
		return
	}
	t.Logf("screenshot: %s", file)
}

// waitText waits for a typed echo to show twice, as the command and as its output, and logs the screen when it does not.
func waitText(t *testing.T, c *agterm.Client, window, session, word string) {
	t.Helper()
	var text string
	var err error
	for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline); time.Sleep(300 * time.Millisecond) {
		text, err = c.Text(t.Context(), agterm.TextRequest{Window: window, Session: session, Lines: 50})
		if err == nil && strings.Count(text, word) >= 2 {
			return
		}
	}
	t.Fatalf("no %s echoed in session.text (err %v):\n%s", word, err, text)
}

func find(t *testing.T, c *agterm.Client, window, session string) agterm.Session {
	t.Helper()
	tree, err := c.Tree(t.Context(), window)
	if err != nil {
		t.Fatalf("tree: %v", err)
	}
	for _, w := range tree.Workspaces {
		for _, s := range w.Sessions {
			if s.ID == session {
				s.Workspace = w.Name
				return s
			}
		}
	}
	t.Fatalf("session %s is not in the tree", session)
	return agterm.Session{}
}

func contains(tree agterm.Tree, session string) bool {
	for _, w := range tree.Workspaces {
		if slices.ContainsFunc(w.Sessions, func(s agterm.Session) bool { return s.ID == session }) {
			return true
		}
	}
	return false
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline); time.Sleep(300 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s", what)
}
