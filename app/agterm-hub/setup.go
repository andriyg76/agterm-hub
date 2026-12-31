package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/umputun/agterm-hub/app/agterm"
	"github.com/umputun/agterm-hub/app/config"
	"github.com/umputun/agterm-hub/app/hub"
	"github.com/umputun/agterm-hub/app/setup"
	"github.com/umputun/agterm-hub/app/updates"
)

func (p place) installer(key string) (*setup.Setup, *config.Config, error) {
	cfg, err := config.Load(p.config)
	if err != nil {
		return nil, nil, err //nolint:wrapcheck // it says what it did
	}
	return p.setupWith(cfg, key, p.socket), cfg, nil
}

func (p place) setupWith(cfg *config.Config, key, socket string) *setup.Setup {
	return setup.New(setup.Params{Folder: p.state, Home: p.home, Version: updates.Release(revision), Program: p.program, Key: key, Socket: socket,
		Settings: cfg.Settings, Agterm: agterm.New(socket)})
}

// setup shows what changes, asks, and then does it.
func (p place) setup(ctx context.Context, key string, yes, remove bool, stdin io.Reader, stdout io.Writer) (string, error) {
	s, _, err := p.installer(key)
	if err != nil {
		return "", err
	}
	var plan []setup.Change
	if remove {
		plan = s.Removal(ctx)
	} else if plan, err = s.Plan(ctx); err != nil {
		if _, ok := errors.AsType[*setup.KeyTakenError](err); ok {
			return "", fmt.Errorf("%w with --key", err)
		}
		return "", err //nolint:wrapcheck // for the user
	}
	changes := 0
	for _, c := range plan {
		if c.Kind != setup.Leave {
			changes++
		}
		_, _ = fmt.Fprintf(stdout, "%s\n    %s\n", c, c.About)
	}
	if !remove {
		for _, c := range s.Doctor(ctx) {
			if c.State == setup.Fail && !c.BySetup() {
				_, _ = fmt.Fprintf(stdout, "still missing: %s: %s\n    %s\n", c.Name, c.Found, c.Do)
			}
		}
	}
	if changes == 0 {
		return "There is nothing to change.", nil
	}
	if !yes {
		_, _ = fmt.Fprint(stdout, "\nGo ahead? [y/N] ")
		answer, _ := bufio.NewReader(stdin).ReadString('\n')
		if answer = strings.ToLower(strings.TrimSpace(answer)); answer != "y" && answer != "yes" {
			return "Nothing was changed.", nil
		}
	}
	if remove {
		if err = hub.Stop(ctx, p.state); err != nil {
			return "", err //nolint:wrapcheck // for the user
		}
		if err = s.Remove(ctx); err != nil {
			return "", err //nolint:wrapcheck // for the user
		}
		return "Done. Your tasks are still in " + p.state + " and your settings in " + p.config + ".", nil
	}
	if err = s.Apply(ctx, plan); err != nil {
		return "", err //nolint:wrapcheck // for the user
	}
	return "Done. Start open Claude sessions again, so that they get the plugin. `agterm-hub doctor` checks all of it.", nil
}

// ownTexts says which texts of the user stand in place of a built-in one that has changed since.
func ownTexts(o *config.Origins) []setup.Check {
	drifts := o.Drifts()
	var res []setup.Check
	for _, t := range o.Texts() {
		if !t.Own {
			continue
		}
		c := setup.Check{Name: "Your " + t.Name, State: setup.OK, Found: "your own one, and the built-in one has not changed since"}
		if d, ok := drifts[t.Name]; ok {
			c.State = setup.Warn
			c.Found = "your own one, and the built-in one has changed since " + time.Unix(int64(d.Since), 0).Format("2 January 2006")
			c.Do = "Take over what you want of it, and save yours in the settings of the page to end this note.\n" + d.Diff
		} else if !o.Known(t.Name) {
			c.Found = "your own one. What it was made from is not known, so changes of the built-in one count from the next start of the server"
		}
		res = append(res, c)
	}
	return res
}

func (p place) doctor(ctx context.Context) (string, error) {
	s, cfg, err := p.installer("")
	if err != nil {
		return "", err
	}
	var res strings.Builder
	failed := 0
	lists, err := p.lists(ctx)
	if err != nil {
		return "", err
	}
	for _, c := range slices.Concat(s.Doctor(ctx), ownTexts(cfg.Origins(filepath.Join(p.state, hub.Origins))), lists) {
		_, _ = fmt.Fprintf(&res, "%-5s %s: %s\n", c.State, c.Name, c.Found)
		if c.Do != "" {
			_, _ = fmt.Fprintf(&res, "      %s\n", strings.ReplaceAll(c.Do, "\n", "\n      "))
		}
		if c.State == setup.Fail {
			failed++
		}
	}
	text := strings.TrimSpace(res.String())
	if failed > 0 {
		return "", fmt.Errorf("%d of the checks failed\n\n%s", failed, text)
	}
	return text, nil
}

// lists says which tabs of forges the page does not have.
func (p place) lists(ctx context.Context) ([]setup.Check, error) {
	params, err := p.params()
	if err != nil {
		return nil, err
	}
	var res []setup.Check
	for _, gap := range hub.NoLists(ctx, params, agterm.New(p.socket), p.caller.Window) {
		res = append(res, setup.Check{Name: "List of " + gap.Host, State: setup.Warn, Found: gap.Why, Do: "The page has no tab for it without that."})
	}
	return res, nil
}
