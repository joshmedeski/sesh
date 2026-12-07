package tmux

import (
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"

	"github.com/joshmedeski/sesh/v2/cache"
	"github.com/joshmedeski/sesh/v2/execwrap"
	"github.com/joshmedeski/sesh/v2/oswrap"
	"github.com/joshmedeski/sesh/v2/shell"
)

const (
	dottedNamesCacheName    = "tmux-dotted-names"
	dottedNamesCacheVersion = 1
)

// KeepsDottedNames reports whether the tmux binary accepts "." in session
// names (tmux 3.7+). The answer is cached per resolved binary path and
// modification time, so tmux only runs again after it is upgraded.
func KeepsDottedNames(exec execwrap.Exec, os oswrap.Os, sh shell.Shell, bin string) bool {
	ns := cache.NewNamespace[bool](dottedNamesCacheName, dottedNamesCacheVersion, 0)
	return keepsDottedNames(ns, exec, os, sh, bin)
}

func keepsDottedNames(ns *cache.Namespace[bool], exec execwrap.Exec, os oswrap.Os, sh shell.Shell, bin string) bool {
	if bin == "" {
		bin = "tmux"
	}
	path, err := exec.LookPath(bin)
	if err != nil {
		return false
	}
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	key := fmt.Sprintf("%s@%d", path, info.ModTime().UnixNano())

	if keeps, found, _ := ns.Lookup(ns.Load(), key); found {
		return keeps
	}

	out, err := sh.Cmd(bin, "-V")
	if err != nil {
		return false
	}
	keeps := versionKeepsDottedNames(out)
	entries := cache.Entries[bool]{}
	entries.Put(key, keeps)
	if err := ns.Save(entries); err != nil {
		slog.Debug("tmux: could not cache dotted name support", "error", err)
	}
	return keeps
}

func versionKeepsDottedNames(out string) bool {
	version := strings.TrimPrefix(strings.TrimSpace(out), "tmux ")
	if version == "master" {
		return true
	}
	version = strings.TrimPrefix(version, "next-")
	var major, minor int
	if _, err := fmt.Sscanf(version, "%d.%d", &major, &minor); err != nil {
		return false
	}
	return major > 3 || major == 3 && minor >= 7
}
