package setup

import (
	"os"
	"path/filepath"
	"strings"
)

const skillFile = "SKILL.md"

// skillMarker tells the hub's own skill from one of the user with the same name.
const skillMarker = "<!-- written by agterm-hub setup -->"

// agent is one that reads skills from a folder.
type agent struct {
	name string
	home string // there once the agent was started
}

func (a agent) skill() string { return filepath.Join(a.home, "skills", name, skillFile) }

func (s *Setup) agents() []agent {
	return []agent{
		{name: "Codex", home: filepath.Join(s.Home, ".codex")},
		{name: "Antigravity", home: filepath.Join(s.Home, ".gemini", "config")},
	}
}

// foreign says why the skill at a path is not the hub's to change, "" when it is or when none is there.
func foreign(path string) string {
	info, err := os.Lstat(path)
	if err != nil {
		if folder, e := os.Lstat(filepath.Dir(path)); e == nil && !folder.IsDir() {
			return "Something else is in the place of its folder."
		}
		return ""
	}
	if !info.Mode().IsRegular() {
		return "What is there is no plain file, so it is not the hub’s."
	}
	data, err := os.ReadFile(path) //nolint:gosec // a path of the hub's own skill
	if err != nil {
		return "The skill there cannot be read."
	}
	if !strings.Contains(string(data), skillMarker) {
		return "Another skill with this name is there."
	}
	return ""
}

func (s *Setup) planSkills(r *receipt) ([]Change, error) {
	text, err := s.fill(skillFile, "")
	if err != nil {
		return nil, err
	}
	var res []Change
	for _, a := range s.agents() {
		if !isFolder(a.home) {
			continue
		}
		path := a.skill()
		if why := foreign(path); why != "" {
			res = append(res, Change{Kind: Leave, Path: path, About: why})
			continue
		}
		r.file(path)
		if r.edited(path, text) {
			res = append(res, leave(path, editedWhy)...)
			continue
		}
		r.wrote(path, text)
		if old, err := os.ReadFile(path); err == nil && string(old) == text { //nolint:gosec // as above
			continue
		}
		res = append(res, Change{Kind: Write, Path: path, Text: text, About: "The skill with which " + a.name + " looks up tasks of the page."})
	}
	return res, nil
}
