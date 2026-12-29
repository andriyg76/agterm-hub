// Package main is agterm-hub: the server of the page, and the command that sessions and their hooks run.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/jessevdk/go-flags"
)

var revision = "unknown"

type options struct {
	Version bool `short:"V" long:"version" description:"show the version"`
}

func main() {
	var opts options
	parser := flags.NewParser(&opts, flags.HelpFlag|flags.PassDoubleDash)
	if _, err := parser.Parse(); err != nil {
		if help := (&flags.Error{}); errors.As(err, &help) && help.Type == flags.ErrHelp {
			fmt.Println(err)
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if opts.Version {
		fmt.Println("agterm-hub", revision)
	}
}
