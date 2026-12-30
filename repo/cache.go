package repo

import (
	"log/slog"
	"maps"
	"path/filepath"
	"slices"
	"sync"

	"github.com/joshmedeski/sesh/v2/cache"
)

const scanLimit = 8

func (r *RealRepos) identityAt(path string) (Identity, bool) {
	dir, err := r.path.Abs(path)
	if err != nil {
		return Identity{}, false
	}
	entries := r.cache.Load()
	entry, cached := entries[dir]
	if !cached || !r.current(entry) {
		entry = r.refresh(entries, []string{dir})[dir]
	}
	return entry.Value, len(entry.Value.Remotes) > 0
}

func (r *RealRepos) refreshCached() cache.Entries[Identity] {
	entries := r.cache.Load()
	var outdated []string
	for dir, entry := range entries {
		if entry.Missing && r.isDir(dir) {
			continue
		}
		if entry.Missing || !r.current(entry) {
			outdated = append(outdated, dir)
		}
	}
	return r.refresh(entries, outdated)
}

func (r *RealRepos) scan(entries cache.Entries[Identity], dirs []Dir) cache.Entries[Identity] {
	paths := make([]string, 0, len(dirs))
	seen := map[string]bool{}
	for _, dir := range dirs {
		path := filepath.Clean(dir.Path)
		if filepath.IsAbs(path) && !seen[path] {
			seen[path] = true
			paths = append(paths, path)
		}
	}
	return r.refresh(entries, r.cache.Stale(entries, paths))
}

func (r *RealRepos) current(entry cache.Entry[Identity]) bool {
	if !r.cache.Fresh(entry) {
		return false
	}
	if entry.Missing {
		return true
	}
	info, err := r.os.Stat(entry.Value.Config)
	return err == nil && info.ModTime().Equal(entry.Value.ConfigModTime)
}

func (r *RealRepos) isDir(path string) bool {
	info, err := r.os.Stat(path)
	return err == nil && info.IsDir()
}

func (r *RealRepos) refresh(entries cache.Entries[Identity], dirs []string) cache.Entries[Identity] {
	if len(dirs) == 0 {
		return entries
	}

	found := cache.Entries[Identity]{}
	var gone []string
	var mu sync.Mutex
	var wg sync.WaitGroup
	slots := make(chan struct{}, scanLimit)
	for _, dir := range dirs {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			exists := r.isDir(dir)
			var identity Identity
			var ok bool
			if exists {
				identity, ok = r.identify(dir)
			}
			mu.Lock()
			defer mu.Unlock()
			switch {
			case !exists:
				gone = append(gone, dir)
			case ok:
				found.Put(dir, identity)
			default:
				found.PutMissing(dir)
			}
		})
	}
	wg.Wait()

	gone = slices.DeleteFunc(gone, func(dir string) bool {
		_, cached := entries[dir]
		return !cached
	})
	if len(found)+len(gone) > 0 {
		r.save(found, gone)
	}
	merged := maps.Clone(entries)
	apply(merged, found, gone)
	return merged
}

func (r *RealRepos) save(found cache.Entries[Identity], gone []string) {
	unlock, err := cache.LockFile(r.cache.Path() + ".lock")
	if err != nil {
		slog.Debug("repo: could not lock cache", "error", err)
		return
	}
	defer unlock()
	entries := r.cache.Load()
	apply(entries, found, gone)
	if err := r.cache.Save(entries); err != nil {
		slog.Debug("repo: could not save cache", "error", err)
	}
}

func apply(entries, found cache.Entries[Identity], gone []string) {
	maps.Copy(entries, found)
	for _, dir := range gone {
		delete(entries, dir)
	}
}
