package forge

import (
	"context"

	"github.com/umputun/agterm-hub/app/forge/program"
)

//go:generate moq -out mocks/runner.go -pkg mocks -skip-ensure -fmt goimports . Runner

// Runner runs the programs this package reads a forge with, and the agents that judge. A program.Exec is one.
type Runner interface {
	// Run returns what a command printed. A program that is not there is exec.ErrNotFound, one that failed a
	// program.ExitError.
	Run(ctx context.Context, cmd program.Command) ([]byte, error)
}
