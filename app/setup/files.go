package setup

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// marker ends each line written into a file of the user, for agterm's parser and for the shell a comment.
const marker = "# written by agterm-hub setup"

// lineFile is a file of the user in which setup has a line.
type lineFile struct {
	path  string
	there bool
	lines []string
}

// readLines refuses what is no plain text, so that such a file is never rewritten.
func readLines(path string) (lineFile, error) {
	data, err := os.ReadFile(path) //nolint:gosec // the path is that of agterm's own files
	if errors.Is(err, fs.ErrNotExist) {
		if _, linked := os.Lstat(path); linked == nil {
			return lineFile{}, errors.New("it is a link that leads nowhere")
		}
		return lineFile{path: path, lines: []string{""}}, nil
	}
	if err != nil {
		return lineFile{}, fmt.Errorf("read it: %w", err)
	}
	if !utf8.Valid(data) || bytes.ContainsRune(data, 0) {
		return lineFile{}, errors.New("it is no plain text")
	}
	return lineFile{path: path, there: true, lines: strings.Split(string(data), "\n")}, nil
}

// own is the line setup wrote, also one the user has changed since.
func (f lineFile) own() (string, bool) {
	for _, line := range f.lines {
		if strings.Contains(line, marker) {
			return strings.TrimSpace(line), true
		}
	}
	return "", false
}

// with has the line in place of the one before it, else as the last one.
func (f lineFile) with(line string) string {
	res, put := make([]string, 0, len(f.lines)+1), false
	for _, l := range f.lines {
		if !strings.Contains(l, marker) {
			res = append(res, l)
			continue
		}
		if !put {
			res, put = append(res, line), true
		}
	}
	if put {
		return strings.Join(res, "\n")
	}
	// a file that ends with a line break still does, and one without has none to take out again
	if last := len(res) - 1; res[last] == "" {
		return strings.Join(append(res[:last], line, ""), "\n")
	}
	return strings.Join(append(res, line), "\n")
}

func (f lineFile) without() string {
	res := make([]string, 0, len(f.lines))
	for _, l := range f.lines {
		if !strings.Contains(l, marker) {
			res = append(res, l)
		}
	}
	return strings.Join(res, "\n")
}

// writeFile replaces a file in one step. A link into a folder of the user's own stays a link, and the file keeps its
// mode.
func writeFile(path, text string, mode, folderMode os.FileMode) error {
	if _, err := os.Lstat(path); err == nil {
		target, err := filepath.EvalSymlinks(path)
		if err != nil {
			return fmt.Errorf("follow the link: %w", err)
		}
		info, err := os.Stat(target)
		if err != nil {
			return fmt.Errorf("look at the file: %w", err)
		}
		path, mode = target, info.Mode().Perm()
	}
	if err := os.MkdirAll(filepath.Dir(path), folderMode); err != nil {
		return fmt.Errorf("make its folder: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+"-*")
	if err != nil {
		return fmt.Errorf("make the new file: %w", err)
	}
	_, err = tmp.WriteString(text)
	err = errors.Join(err, tmp.Chmod(mode), tmp.Close())
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		return errors.Join(fmt.Errorf("write the new file: %w", err), os.Remove(tmp.Name()))
	}
	return nil
}

// missing are the folders that have to be made for a file, the outermost first.
func missing(path string) []string {
	var res []string
	for dir := filepath.Dir(path); ; dir = filepath.Dir(dir) {
		if _, err := os.Lstat(dir); err == nil || dir == filepath.Dir(dir) {
			return res
		}
		res = append([]string{dir}, res...)
	}
}

func isFolder(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func isThere(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}
