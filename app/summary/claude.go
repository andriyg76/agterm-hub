package summary

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const callTime = 20 * time.Second

// errOff is a call that was not made, since the user turned these texts off meanwhile.
var errOff = errors.New("turned off")

//go:generate moq -out mocks/runner.go -pkg mocks -skip-ensure -fmt goimports . Runner
//go:generate moq -out mocks/texts.go -pkg mocks -skip-ensure -fmt goimports . Texts

// Runner runs a program to its end and gives what it wrote to stdout. One that ends with another code than 0 is an
// error, and so is one the context stops.
//
// It has to start the program in a new, empty folder: Claude Code lists all files of the folder it starts in, which for
// a shared temporary one takes seconds of several cores. It leaves out the variables for which Stray is true.
type Runner interface {
	Run(ctx context.Context, program string, args []string, stdin []byte) ([]byte, error)
}

// Stray tells whether a variable would send a headless Claude to another account than that of its command.
func Stray(name string) bool {
	return strings.HasPrefix(name, "ANTHROPIC_") || name == "CLAUDE_CONFIG_DIR"
}

// claude is a headless Claude that answers one prompt about a payload.
type claude struct {
	runner Runner
	texts  Texts
}

// ask has Claude answer the prompt of that name about an input, in one line of at most size runes.
func (c claude) ask(ctx context.Context, s Settings, name string, input any, size int) (string, error) {
	if !s.On {
		return "", errOff
	}
	prompt, err := c.texts.Text(name)
	if err != nil {
		return "", fmt.Errorf("read the prompt: %w", err)
	}
	if prompt = strings.TrimSpace(prompt); prompt == "" {
		return "", errors.New("the prompt is empty")
	}
	var data bytes.Buffer
	enc := json.NewEncoder(&data)
	enc.SetEscapeHTML(false)
	if err = enc.Encode(input); err != nil {
		return "", fmt.Errorf("encode the input: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, callTime)
	defer cancel()
	out, err := c.runner.Run(ctx, s.Program, headless(prompt, s.Model), data.Bytes())
	if err != nil {
		return "", fmt.Errorf("run claude: %w", err)
	}
	reply, err := replyIn(out)
	if err != nil {
		return "", err
	}
	return cutTo(strings.Join(strings.Fields(strings.ReplaceAll(reply, "`", "")), " "), size), nil
}

// headless is the arguments that have Claude answer one prompt about the text on stdin.
func headless(prompt, model string) []string {
	// safe mode drops hooks, plugins, MCP and CLAUDE.md. Others can have written the text, so there are no tools either
	args := []string{"-p", "--safe-mode", "--effort", "low", "--tools", "", "--no-session-persistence",
		"--system-prompt", prompt, "--output-format", "json"}
	if model != "" {
		args = append(args, "--model", model)
	}
	return args
}

func replyIn(out []byte) (string, error) {
	var reply struct {
		IsError bool    `json:"is_error"`
		Result  *string `json:"result"`
	}
	if err := json.Unmarshal(out, &reply); err != nil {
		return "", fmt.Errorf("read the reply of claude: %w", err)
	}
	if reply.IsError {
		return "", errors.New("claude reported an error")
	}
	if reply.Result == nil {
		return "", errors.New("the reply of claude has no text")
	}
	return *reply.Result, nil
}

// cutTo shortens a text to a number of runes, at the end of a word where it has one.
func cutTo(text string, size int) string {
	if utf8.RuneCountInString(text) <= size {
		return text
	}
	res := head(text, size)
	if i := strings.LastIndexFunc(res, unicode.IsSpace); i >= 0 {
		res = strings.TrimRightFunc(res[:i], unicode.IsSpace)
	}
	return res + "\u2026"
}
