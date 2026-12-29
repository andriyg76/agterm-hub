package hub

import (
	"context"
	"errors"
	"net"

	"github.com/jessevdk/go-flags"

	"github.com/umputun/agterm-hub/app/board"
	"github.com/umputun/agterm-hub/app/ctl"
	"github.com/umputun/agterm-hub/app/hooks"
	"github.com/umputun/agterm-hub/app/store"
)

// The commands of a request beside those of the sessions, which board.Commands lists.
const (
	Open    = "open"    // makes or shows the hub of the window
	Restore = "restore" // puts the pages back after a start of agterm
	Add     = "add"     // puts a session on the page
	Asks    = "asks"    // the question that is open in the calling session
	version = "version" // that of the server
	stop    = "stop"    // ends the server
)

const errNoHub = store.RefusedError("This window has no agterm-hub")

// adding is the command line of add.
type adding struct {
	Source  string `long:"from" value-name:"PROGRAM" description:"the program that opened the session. Its task stays out of sight until it needs the user"`
	Session string `long:"session" value-name:"ID" description:"the session in agterm, the calling one by default"`
	Handoff bool   `long:"handoff" description:"the session is a companion made for this work just now, and closes after its result"`
	Args    struct {
		Title string `positional-arg-name:"TITLE" description:"a short name of the work"`
	} `positional-args:"yes" required:"yes"`
}

// Serve answers a hook of a session.
func (s *Server) Serve(ctx context.Context, conn net.Conn, e hooks.Event) {
	s.broker.Serve(ctx, conn, e)
}

// Command runs what a terminal asks for.
func (s *Server) Command(ctx context.Context, r ctl.Request) (string, error) {
	switch r.Name {
	case Open:
		return "", s.show(ctx, r.Caller.Window, r.Socket, r.Caller.Session)
	case Restore:
		return "", s.restore(ctx, r.Socket)
	case Add:
		return s.add(ctx, r)
	case Asks:
		w := s.at(r.Caller.Window)
		if w == nil {
			return "", nil
		}
		return w.Asks(ctx, r.Caller) //nolint:wrapcheck // it says what it did
	case version:
		return s.Version, nil
	case stop:
		s.stop()
		return "", nil
	}
	w := s.at(r.Caller.Window)
	if w == nil {
		return "", errNoHub
	}
	return w.Command(ctx, board.Call{Name: r.Name, Args: r.Args, Caller: r.Caller, Entrypoint: r.Entrypoint}) //nolint:wrapcheck // for the caller
}

// add finds the window that has a session. With none that has a hub it says nothing, so that the programs which call it
// work without the hub too.
func (s *Server) add(ctx context.Context, r ctl.Request) (string, error) {
	var opts adding
	parser := flags.NewNamedParser("agterm-hub", flags.HelpFlag|flags.PassDoubleDash)
	command, err := parser.AddCommand(Add, "Put a session on the page as a task", "", &opts)
	if err != nil {
		return "", err //nolint:wrapcheck // the tags are fixed
	}
	command.ArgsRequired = true
	if _, err = parser.ParseArgs(append([]string{Add}, r.Args...)); err != nil {
		return "", store.RefusedError(err.Error())
	}
	a := board.Adding{Title: opts.Args.Title, Source: opts.Source, Session: opts.Session, Handoff: opts.Handoff, Caller: r.Caller}
	if err = a.Check(); err != nil {
		return "", err //nolint:wrapcheck // for the caller
	}
	var unread error
	for _, w := range s.all() {
		said, here, err := w.Add(ctx, a)
		switch {
		case here:
			return said, err //nolint:wrapcheck // for the caller
		case err != nil:
			unread = errors.Join(unread, err)
		}
	}
	return "", unread
}
