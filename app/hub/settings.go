package hub

import (
	"errors"
	"maps"

	"github.com/umputun/agterm-hub/app/config"
	"github.com/umputun/agterm-hub/app/forge"
	"github.com/umputun/agterm-hub/app/words"
)

// preferences are the user's folder as the settings screen writes it: a text with an error in it does not get there.
type preferences struct {
	*config.Config
	words *words.Words
}

// SetText writes a text of the user that has no error, or takes it away.
func (p preferences) SetText(name string, text *string) error {
	if text != nil {
		if err := errors.Join(p.words.Check(name, *text), forge.CheckText(name, *text)); err != nil {
			return err
		}
	}
	return p.Config.SetText(name, text) //nolint:wrapcheck // the user reads it beside the text
}

// Problems are the errors in the user's own texts, which can have been written in an editor.
func (p preferences) Problems() map[string]string {
	res := maps.Clone(p.words.Problems())
	for _, t := range p.Texts() {
		if !t.Own {
			continue
		}
		text, err := p.Text(t.Name)
		if err == nil {
			err = forge.CheckText(t.Name, text)
		}
		if err != nil {
			res[t.Name] = err.Error()
		}
	}
	return res
}
