package setup

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
)

// receipt is what setup may have written where, so that a removal finds all of it when the settings are others by then
// or agterm does not run.
type receipt struct {
	Configs []string `json:"configs"` // config folders of Claude Code, empty for the one it takes by itself
	Files   []string `json:"files"`   // of the user, with a line of the hub, and skills
	Made    []string `json:"made"`    // files and folders that were not there before, the outermost first
}

func (s *Setup) receiptPath() string { return filepath.Join(s.Folder, "setup.json") }

// receipt is empty when setup never ran or the file is broken, which costs no more than what it remembers.
func (s *Setup) receipt() receipt {
	var res receipt
	data, err := os.ReadFile(s.receiptPath())
	if err != nil || json.Unmarshal(data, &res) != nil {
		return receipt{}
	}
	return res
}

func (r *receipt) config(dir string) {
	if !slices.Contains(r.Configs, dir) {
		r.Configs = append(r.Configs, dir)
	}
}

// file notes a file that is about to be written.
func (r *receipt) file(path string) {
	if !slices.Contains(r.Files, path) {
		r.Files = append(r.Files, path)
	}
	made := missing(path)
	if !isThere(path) {
		made = append(made, path)
	}
	for _, m := range made {
		if !slices.Contains(r.Made, m) {
			r.Made = append(r.Made, m)
		}
	}
}

func (r *receipt) made(path string) bool { return slices.Contains(r.Made, path) }

func (r *receipt) text() string {
	data, _ := json.MarshalIndent(r, "", "  ") //nolint:errchkjson // lists of strings always encode
	return string(data) + "\n"
}
