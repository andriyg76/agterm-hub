package config

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad_NeedsNoFolderAndWritesNothing(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "agterm-hub")
	c, err := Load(dir)
	require.NoError(t, err)
	s := c.Settings()
	assert.Equal(t, []string{"claude"}, s.Claude)
	assert.Equal(t, 10, s.AutopilotSeconds)
	assert.True(t, s.Summaries)
	assert.Equal(t, []string{}, s.GithubRepos)
	assert.NoDirExists(t, dir)
}

func TestLoad_RefusesWhatItCannotUse(t *testing.T) {
	tests := []struct{ name, file, err string }{
		{"unknown name", "autopilot = 5", `there is no setting "autopilot"`},
		{"out of range", "autopilot-seconds = 0", "Autopilot waits has to be a number from 3 to 600"},
		{"no number", "file-minutes = soon", "Completed tasks stay has to be a number"},
		{"no switch", "summaries = perhaps", "is either true or false"},
		{"a section", "[page]\nfile-minutes = 9", "take [page] out"},
		{"a backtick", "user-name = a`b", "cannot have a backtick"},
		{"no such choice", "judge = me", "Judge is one of claude, codex, agy, jev, rules"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, File), []byte(tt.file), 0o600))
			_, err := Load(dir)
			require.ErrorContains(t, err, tt.err)
		})
	}
}

func TestReload_KeepsTheOldSettingsOnAnError(t *testing.T) {
	c, err := Load(t.TempDir())
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(c.Dir(), File), []byte("nonsense = 1"), 0o600))
	require.Error(t, c.Reload())
	assert.Equal(t, 10, c.Settings().AutopilotSeconds)
}

func TestSet_ChangesOneLine(t *testing.T) {
	c, err := Load(t.TempDir())
	require.NoError(t, err)
	path := filepath.Join(c.Dir(), File)
	set := func(name, value string) {
		t.Helper()
		require.NoError(t, c.Set(name, &value))
	}

	set("claude", " claude,  work-claude=~/.claude-work ,")
	assert.Equal(t, []string{"claude", "work-claude=~/.claude-work"}, c.Settings().Claude)
	set("user-name", `O'Neil "O" \ Co; # one`)
	again, err := Load(c.Dir())
	require.NoError(t, err)
	assert.Equal(t, `O'Neil "O" \ Co; # one`, again.Settings().UserName)

	require.NoError(t, os.WriteFile(path, []byte("# mine\nfile-minutes = 7\n\n# end\n"), 0o600))
	require.NoError(t, c.Reload())
	set("file-minutes", "9")
	set("autopilot-seconds", "20")
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "# mine\nfile-minutes = 9\n\n# end\nautopilot-seconds = 20\n", string(data))

	require.NoError(t, c.Set("file-minutes", nil))
	assert.Equal(t, 5, c.Settings().FileMinutes)
	bad := "0"
	require.Error(t, c.Set("autopilot-seconds", &bad))
	two := "a\nb"
	require.ErrorContains(t, c.Set("user-name", &two), "one line")
	assert.Equal(t, 20, c.Settings().AutopilotSeconds)
}

func TestSet_PutsAValueUnderItsExplanation(t *testing.T) {
	c, err := Load(t.TempDir())
	require.NoError(t, err)
	value := "codex"
	require.NoError(t, c.Set("judge", &value))
	data, err := os.ReadFile(filepath.Join(c.Dir(), File))
	require.NoError(t, err)
	assert.Contains(t, string(data), "# judge = claude\njudge = codex\n")
	for _, o := range c.Options() {
		assert.Equal(t, o.Name == "judge", o.Own, o.Name)
	}
}

func TestSet_KeepsALinkedFileALink(t *testing.T) {
	c, err := Load(t.TempDir())
	require.NoError(t, err)
	target := filepath.Join(t.TempDir(), "kept")
	require.NoError(t, os.WriteFile(target, nil, 0o600))
	link := filepath.Join(c.Dir(), File)
	require.NoError(t, os.Symlink(target, link))
	value := "9"
	require.NoError(t, c.Set("file-minutes", &value))
	info, err := os.Lstat(link)
	require.NoError(t, err)
	assert.NotZero(t, info.Mode()&os.ModeSymlink)
	data, err := os.ReadFile(target)
	require.NoError(t, err)
	assert.Equal(t, "file-minutes = 9\n", strings.TrimLeft(string(data), "\n"))
}

func TestTexts_TheUsersOwnComesFirst(t *testing.T) {
	c, err := Load(t.TempDir())
	require.NoError(t, err)
	texts := c.Texts()
	require.NotEmpty(t, texts)
	name := texts[0].Name
	builtin, err := c.Text(name)
	require.NoError(t, err)

	mine := "my own words"
	require.NoError(t, c.SetText(name, &mine))
	got, err := c.Text(name)
	require.NoError(t, err)
	assert.Equal(t, mine, got)
	assert.True(t, c.Texts()[0].Own)

	require.NoError(t, c.SetText(name, nil))
	require.NoError(t, c.SetText(name, nil))
	got, err = c.Text(name)
	require.NoError(t, err)
	assert.Equal(t, builtin, got)

	_, err = c.Text("../secret")
	require.Error(t, err)
	require.Error(t, c.SetText("../secret", &mine))
}

func TestExport_LeavesFilesThatAreThere(t *testing.T) {
	c, err := Load(t.TempDir())
	require.NoError(t, err)
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, File), []byte("file-minutes = 9"), 0o600))
	written, err := c.Export(dir)
	require.NoError(t, err)
	assert.Len(t, written, len(c.Texts()))
	exported, err := Load(dir)
	require.NoError(t, err)
	assert.Equal(t, 9, exported.Settings().FileMinutes)
}

func TestOptions_EachIsComplete(t *testing.T) {
	seen := map[string]bool{}
	for _, o := range options() {
		assert.NotEmpty(t, o.Name)
		assert.False(t, seen[o.Name], o.Name)
		seen[o.Name] = true
		assert.NotEmpty(t, o.Group, o.Name)
		assert.NotEmpty(t, o.Title, o.Name)
		assert.NotEmpty(t, o.About, o.Name)
		cleaned, err := o.clean(o.Default)
		require.NoError(t, err, o.Name)
		assert.Equal(t, o.Default, cleaned, o.Name)
	}
}

func TestTexts_AreAllThereAreInTheOrderOfTheirPage(t *testing.T) {
	c, err := Load(t.TempDir())
	require.NoError(t, err)
	listed, rows := make([]string, 0, len(c.Texts())), make([]string, 0, len(c.Texts()))
	for _, text := range c.Texts() {
		listed, rows = append(listed, text.Name), append(rows, text.Group+" | "+text.Name+" | "+text.About)
	}
	built := []string{}
	require.NoError(t, fs.WalkDir(defaults, "defaults", func(path string, d fs.DirEntry, err error) error {
		if !d.IsDir() {
			built = append(built, strings.TrimPrefix(path, "defaults/"))
		}
		return err
	}))
	assert.ElementsMatch(t, built, listed)

	page, err := os.ReadFile("../../docs/texts.md")
	require.NoError(t, err)
	group, documented := "", []string{}
	for line := range strings.Lines(string(page)) {
		line = strings.TrimSpace(line)
		if title, ok := strings.CutPrefix(line, "## "); ok {
			group = title
		}
		if cells := strings.Split(line, "|"); len(cells) == 4 && strings.HasPrefix(cells[1], " `") && !strings.Contains(cells[1], "{{") {
			documented = append(documented, group+" | texts/"+strings.Trim(cells[1], " `")+" | "+strings.TrimSpace(cells[2]))
		}
	}
	assert.Equal(t, documented, rows)
}

func TestOptions_StandOnTheirPage(t *testing.T) {
	page, err := os.ReadFile("../../docs/settings.md")
	require.NoError(t, err)
	group, documented := "", []string{}
	for line := range strings.Lines(string(page)) {
		line = strings.TrimSpace(line)
		if title, ok := strings.CutPrefix(line, "### "); ok {
			group = title
		}
		if group != "" && strings.HasPrefix(line, "| `") {
			documented = append(documented, group+" "+line)
		}
	}
	rows := make([]string, 0, len(options()))
	for _, o := range options() {
		rows = append(rows, o.Group+" "+documentedRow(o))
	}
	assert.Equal(t, strings.Join(rows, "\n"), strings.Join(documented, "\n"))
}

func documentedRow(o Option) string {
	takes := map[string]string{"text": "text", "list": "list", "switch": "`true`, `false`"}[o.Kind]
	switch o.Kind {
	case "number":
		takes = strings.TrimSpace(fmt.Sprintf("%d to %d %s", o.Min, o.Max, o.Unit))
	case "choice":
		takes = "`" + strings.Join(o.Choices, "`, `") + "`"
	}
	builtin := ""
	if o.Default != "" {
		builtin = "`" + o.Default + "`"
	}
	return "| `" + o.Name + "` | " + takes + " | " + builtin + " | " + o.About + " |"
}
