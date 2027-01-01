package main

import (
	"fmt"
	"hash/fnv"
	"path/filepath"
	"strings"
)

// usual is empty: a Windows program gets the PATH of the user, there is no login shell to ask.
const usual = ""

// stateOf is the folder of the hub's record, socket and log.
func stateOf(home string, env func(string) string) string {
	if local := env("LOCALAPPDATA"); local != "" {
		return filepath.Join(local, "agterm-hub")
	}
	return filepath.Join(home, "AppData", "Local", "agterm-hub")
}

// agtermSocket is the control socket agterm-win serves when nothing names one. agterm-win keeps all its sockets in
// one folder outside AppData and names each by a hash of the state folder, so that an MSIX install can bind it too.
func agtermSocket(home string, env func(string) string) string {
	root := filepath.Join(home, ".local", "state", "agterm-win")
	state := env("AGTERM_STATE_DIR")
	if state == "" {
		state = root
	}
	return filepath.Join(root, fmt.Sprintf("agterm-%016x.sock", stateHash(state)))
}

// stateHash is agterm-win's FNV-1a of a folder as Foundation writes its path: forward slashes, no trailing one.
func stateHash(folder string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(strings.TrimRight(filepath.ToSlash(filepath.Clean(folder)), "/")))
	return h.Sum64()
}
