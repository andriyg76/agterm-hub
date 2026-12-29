package forge

import (
	"cmp"
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	log "github.com/go-pkgz/lgr"
)

// searchDepth is how many levels below a folder of the settings a checkout is looked for.
const searchDepth = 5

// search finds the checkouts in the folders of the settings, so that an item can be worked on with no session open near
// its checkout.
func (m *Manager) search(ctx context.Context) {
	m.mu.Lock()
	folders := m.set.CheckoutFolders
	m.mu.Unlock()
	var res []string
	for _, folder := range folders {
		folder = homed(folder)
		if holdsHome(folder) {
			log.Printf("[WARN] no checkouts are looked for in %s, since macOS asks for a permission for much of what is there", folder)
			continue
		}
		found := checkoutsIn(ctx, folder)
		slices.SortStableFunc(found, func(a, b string) int { return cmp.Compare(len(a), len(b)) })
		res = append(res, found...)
	}
	strange := map[string]int{}
	for _, checkout := range res {
		strange[checkout] = strangeness(checkout, m.Address(ctx, checkout))
	}
	slices.SortStableFunc(res, func(a, b string) int { return cmp.Compare(strange[a], strange[b]) })
	// a search that was cut short would take items their checkout
	if ctx.Err() != nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.searched = res
}

// strangeness is how little the place of a checkout says of its address. Of several copies of a repo the one to work in is
// in a folder with the name of its owner, or has at least its own name, while old ones and those for a try have another.
func strangeness(checkout, address string) int {
	parts := strings.Split(strings.ToLower(address), "/")
	folders := strings.Split(strings.ToLower(checkout), string(filepath.Separator))
	res := 0
	if len(parts) < 3 || !slices.Contains(folders[:len(folders)-1], parts[1]) {
		res += 2
	}
	if folders[len(folders)-1] != parts[len(parts)-1] {
		res++
	}
	return res
}

// checkoutsIn are the checkouts below a folder, and the folder itself when it is one. It looks into no other, since a
// worktree in it has the same origin, and passes by what cannot be read.
func checkoutsIn(ctx context.Context, folder string) []string {
	var res []string
	_ = filepath.WalkDir(folder, func(path string, d fs.DirEntry, err error) error {
		switch {
		case ctx.Err() != nil:
			return fs.SkipAll
		case err != nil:
			return fs.SkipDir
		case !d.IsDir():
			return nil
		}
		if _, err := os.Lstat(filepath.Join(path, ".git")); err == nil {
			res = append(res, path)
			if path != folder {
				return fs.SkipDir
			}
		}
		if rel, _ := filepath.Rel(folder, path); strings.Count(rel, string(filepath.Separator)) >= searchDepth-1 {
			return fs.SkipDir
		}
		return nil
	})
	return res
}

// holdsHome is whether a folder is the home folder or one above it.
func holdsHome(folder string) bool {
	home, _ := os.UserHomeDir()
	return inside(folder, home)
}

// inside is whether a path is a folder or below it.
func inside(folder, path string) bool {
	rel, err := filepath.Rel(folder, path)
	return err == nil && filepath.IsLocal(rel)
}
