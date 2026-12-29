package images

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/umputun/agterm-hub/app/store"
)

const (
	png = "\x89PNG\r\n\x1a\n"
	jpg = "\xff\xd8\xff"
)

// newImages has root as its only temporary folder.
func newImages(t *testing.T) (im *Images, root string) {
	t.Helper()
	root = t.TempDir()
	im = New(filepath.Join(t.TempDir(), "W1"), "/home/me")
	im.temps = []string{root + "/"}
	return im, root
}

func picture(t *testing.T, folder, name, data string) string {
	t.Helper()
	path := filepath.Join(folder, name)
	require.NoError(t, os.WriteFile(path, []byte(data), 0o600))
	return path
}

func named(id int64, text string) store.Entry {
	return store.Entry{ID: id, Text: text, Created: float64(time.Now().Add(time.Second).UnixNano()) / 1e9}
}

func shown(t *testing.T, im *Images, line int64) []string {
	t.Helper()
	names := im.Copies(line)
	res := make([]string, 0, len(names))
	for _, name := range names {
		data, _, ok := im.Read(name)
		require.True(t, ok, name)
		res = append(res, string(data))
	}
	return res
}

func TestImages_SaveChoosesTheName(t *testing.T) {
	im, _ := newImages(t)
	for data, kind := range map[string]string{png + "1": "png", jpg + "2": "jpg"} {
		path, err := im.Save([]byte(data))
		require.NoError(t, err)
		assert.Equal(t, im.Dir(), filepath.Dir(path))
		assert.Regexp(t, `^[0-9a-f]{32}\.`+kind+`$`, filepath.Base(path))
		info, err := os.Stat(path)
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
		got, mime, ok := im.Read(filepath.Base(path))
		assert.True(t, ok)
		assert.Equal(t, data, string(got))
		assert.Equal(t, map[string]string{"png": "image/png", "jpg": "image/jpeg"}[kind], mime)
	}
}

func TestImages_SaveTakesNothingElse(t *testing.T) {
	im, _ := newImages(t)
	for _, data := range []string{"GIF89a", "<svg onload=x>", "x" + png, ""} {
		_, err := im.Save([]byte(data))
		require.ErrorIs(t, err, errKind)
	}
	assert.NoDirExists(t, im.Dir())
}

func TestImages_ReadGoesByTheNameAlone(t *testing.T) {
	im, root := newImages(t)
	path, err := im.Save([]byte(png))
	require.NoError(t, err)
	picture(t, im.Dir(), "notes.png", png)
	for _, name := range []string{path, "../W1/" + filepath.Base(path), "notes.png", filepath.Join(root, "a.png"), "", "1-0.png", filepath.Base(path) + "\n"} {
		_, _, ok := im.Read(name)
		assert.False(t, ok, name)
		assert.Empty(t, im.Path(name))
	}
	assert.Equal(t, path, im.Path(filepath.Base(path)))
}

func TestImages_SplitTakesWholeLinesAtTheEnd(t *testing.T) {
	im, _ := newImages(t)
	name, other := strings.Repeat("a", 32)+".png", strings.Repeat("b", 32)+".jpg"
	path := im.Dir() + "/" + name
	type split struct {
		text, words string
		names       []string
	}
	whole := []string{"do not delete " + path, path + ".bak", path + "\nand more", path + "\n", filepath.Dir(im.Dir()) + "/W2/" + name, im.Dir() + "/../W1/" + name, name, ""}
	tests := make([]split, 0, len(whole)+3)
	tests = append(tests,
		split{"see\n" + path + "\n" + im.Dir() + "/" + other, "see", []string{name, other}},
		split{path, "", []string{name}},
		split{"see \n\n" + path, "see \n", []string{name}},
	)
	for _, text := range whole {
		tests = append(tests, split{text, text, []string{}})
	}
	for _, tt := range tests {
		words, names := im.Split(tt.text)
		assert.Equal(t, tt.words, words, tt.text)
		assert.Equal(t, tt.names, names, tt.text)
	}
}

func TestImages_TidyKeepsWhatIsStillNamed(t *testing.T) {
	im, _ := newImages(t)
	sent, err := im.Save([]byte(png))
	require.NoError(t, err)
	fresh, err := im.Save([]byte(png))
	require.NoError(t, err)
	draft := "again\n" + sent + "\n" + fresh
	assert.True(t, im.Drops(draft, "again"))
	assert.False(t, im.Drops("again", "again"))
	assert.False(t, im.Drops("again\n"+sent, draft))

	require.NoError(t, im.Tidy([]string{sent, draft}, []string{sent, "again"}))
	assert.FileExists(t, sent)
	assert.NoFileExists(t, fresh)
	require.NoError(t, im.Tidy([]string{fresh}, nil))
}

func TestImages_KeepShowsWhatALineNamed(t *testing.T) {
	im, root := newImages(t)
	one, two := picture(t, root, "one.png", png+"1"), picture(t, root, "two.JPG", jpg+"2")
	im.Keep(named(1, two+" and "+one+" and "+one), "")
	assert.Equal(t, []string{jpg + "2", png + "1"}, shown(t, im, 1))
	assert.Equal(t, []string{"1-0.jpg", "1-1.png"}, im.Copies(1))
	assert.Equal(t, []string{}, im.Copies(2))

	picture(t, root, "one.png", png+"changed")
	require.NoError(t, os.Remove(two))
	again := New(im.Dir(), "/home/me")
	again.temps = im.temps
	again.Keep(named(1, two+" and "+one), "")
	assert.Equal(t, []string{jpg + "2", png + "1"}, shown(t, again, 1))
}

func TestImages_KeepLooksIntoFewFolders(t *testing.T) {
	im, root := newImages(t)
	im.temps = nil
	require.NoError(t, os.Mkdir(filepath.Join(root, "app"), 0o700))
	path := picture(t, root, "shot.png", png)
	tests := []struct {
		name, home, project, text string
		want                      int
	}{
		{"no project", "/home/me", "", path, 0},
		{"the project", "/home/me", root, path, 1},
		{"out of the project", "/home/me", root + "/app", root + "/app/../shot.png", 0},
		{"a project of a like name", "/home/me", root + "/sho", path, 0},
		{"the home folder", root, root, path, 0},
		{"over the home folder", root + "/app", root, path, 0},
		{"the root", root, "/", path, 0},
	}
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			im.home = tt.home
			im.Keep(named(int64(i+1), "see "+tt.text), tt.project)
			assert.Len(t, im.Copies(int64(i+1)), tt.want)
		})
	}
}

func TestImages_KeepLeavesOutWhatIsNoPicture(t *testing.T) {
	im, root := newImages(t)
	require.NoError(t, syscall.Mkfifo(filepath.Join(root, "pipe.png"), 0o600))
	require.NoError(t, os.Mkdir(filepath.Join(root, "folder.png"), 0o700))
	picture(t, root, "page.png", "<html>")
	large := picture(t, root, "large.png", png)
	require.NoError(t, os.Truncate(large, sizeMax+1))
	later := picture(t, root, "later.png", png)
	require.NoError(t, os.Chtimes(later, time.Time{}, time.Now().Add(time.Minute)))
	for _, name := range []string{"pipe", "folder", "page", "large", "later", "gone", "a\x00b"} {
		im.Keep(named(1, root+"/"+name+".png"), "")
		assert.Empty(t, im.Copies(1), name)
	}
	assert.NoDirExists(t, im.Dir())
}

func TestImages_KeepAFewOfALine(t *testing.T) {
	im, root := newImages(t)
	paths := make([]string, 0, copiesMax+2)
	for i := range copiesMax + 2 {
		paths = append(paths, picture(t, root, strconv.Itoa(i)+".png", png+strconv.Itoa(i)))
	}
	im.Keep(named(1, strings.Join(paths, " ")), "")
	assert.Len(t, im.Copies(1), copiesMax)
}

func TestImages_ACopyThatWasCutOffIsMadeAgain(t *testing.T) {
	im, root := newImages(t)
	path := picture(t, root, "shot.png", png)
	require.NoError(t, os.MkdirAll(filepath.Join(im.Dir(), "1-0.png", "x"), 0o700))
	im.Keep(named(1, path), "")
	assert.Empty(t, im.Copies(1))
	assert.NoFileExists(t, filepath.Join(im.Dir(), "1-0.part"))

	require.NoError(t, os.RemoveAll(filepath.Join(im.Dir(), "1-0.png")))
	im.Keep(named(1, path), "")
	assert.Equal(t, []string{png}, shown(t, im, 1))
}
