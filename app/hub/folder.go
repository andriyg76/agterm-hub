package hub

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"

	"github.com/umputun/agterm-hub/app/store"
)

const projectFolders = "project-folders"

// picked is the folder a dialog printed, "" when it was canceled.
func picked(dialog *exec.Cmd) (string, error) {
	out, err := dialog.Output()
	if failed, ok := errors.AsType[*exec.ExitError](err); ok && bytes.Contains(failed.Stderr, []byte(closed)) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("open the dialog for a folder: %w", err)
	}
	return strings.TrimSuffix(string(out), "\n"), nil
}

// PickFolder adds a folder that the user picks to the projects of the settings, and gives it as they name it, "" when
// none was picked.
func (w *window) PickFolder(ctx context.Context) (string, error) {
	s := w.server
	if !s.picking.TryLock() {
		return "", store.RefusedError("The dialog for a folder is open already. Look for it behind the other windows")
	}
	defer s.picking.Unlock()
	path, err := s.Pick(ctx)
	if err != nil || path == "" {
		return "", err
	}
	folder, err := s.sessions.ProjectFolder(path)
	if err != nil {
		return "", err //nolint:wrapcheck // for the user
	}
	had := s.Config.Settings().ProjectFolders
	if slices.Contains(had, folder) {
		return folder, nil
	}
	value := strings.Join(append(slices.Clone(had), folder), ", ")
	if err = s.Config.Set(projectFolders, &value); err != nil {
		return "", err //nolint:wrapcheck // it says what it did
	}
	w.Wake()
	return folder, nil
}
