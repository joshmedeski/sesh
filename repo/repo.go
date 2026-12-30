package repo

import (
	"path/filepath"
	"strings"
	"time"

	"github.com/joshmedeski/sesh/v2/cache"
	"github.com/joshmedeski/sesh/v2/forge"
	"github.com/joshmedeski/sesh/v2/git"
	"github.com/joshmedeski/sesh/v2/home"
	"github.com/joshmedeski/sesh/v2/jj"
	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/oswrap"
	"github.com/joshmedeski/sesh/v2/pathwrap"
)

const (
	CacheName    = "repos"
	CacheVersion = 1
	// CacheTTL bounds how long a change outside the repo's own git config, such
	// as a global url.insteadOf, goes unnoticed.
	CacheTTL = 7 * 24 * time.Hour
	// CacheMissingTTL is how long a directory without a repo or a usable remote
	// is left alone.
	CacheMissingTTL = 10 * time.Minute
)

// Repos connects directories with the repositories their git remotes name.
type Repos interface {
	// At returns the repo containing path, caching what it finds.
	At(path string) (model.Checkout, bool)
	// Find returns the main checkout of repo. A repo without a host matches any
	// host, preferring github.com.
	Find(repo model.Repo) (model.Checkout, bool)
}

// Dir is a directory worth searching for repos, ranked by Score.
type Dir struct {
	Path  string
	Score float64
}

// Remote is a git remote that names a repo.
type Remote struct {
	Name string     `json:"name"`
	Repo model.Repo `json:"repo"`
}

// Identity is what is known about the repo containing a directory.
type Identity struct {
	Main          string    `json:"main"`
	Remotes       []Remote  `json:"remotes"`
	Config        string    `json:"config"`
	ConfigModTime time.Time `json:"config_mod_time"`
}

type RealRepos struct {
	worktrees []model.WorktreeConfig
	git       git.Git
	jj        jj.Jj
	home      home.Home
	os        oswrap.Os
	path      pathwrap.Path
	cache     *cache.Namespace[Identity]
	dirs      func() []Dir
}

func NewCache() *cache.Namespace[Identity] {
	return cache.NewNamespace[Identity](CacheName, CacheVersion, CacheTTL).WithMissingTTL(CacheMissingTTL)
}

// NewRepos builds the lookup. dirs supplies the directories Find searches.
func NewRepos(
	worktrees []model.WorktreeConfig,
	g git.Git,
	j jj.Jj,
	h home.Home,
	os oswrap.Os,
	p pathwrap.Path,
	c *cache.Namespace[Identity],
	dirs func() []Dir,
) Repos {
	return &RealRepos{worktrees, g, j, h, os, p, c, dirs}
}

func (r *RealRepos) At(path string) (model.Checkout, bool) {
	identity, ok := r.identityAt(path)
	if !ok {
		return model.Checkout{}, false
	}
	remote, ok := identity.primary()
	if !ok {
		return model.Checkout{}, false
	}
	return identity.checkout(remote), true
}

func (r *RealRepos) Find(repo model.Repo) (model.Checkout, bool) {
	if repo.Host != "" {
		return r.find(repo)
	}
	if checkout, ok := r.find(model.NewRepo(model.GithubHost, repo.Name)); ok {
		return checkout, true
	}
	return r.find(repo)
}

func (r *RealRepos) find(repo model.Repo) (model.Checkout, bool) {
	if checkout, ok := r.findConfigured(repo); ok {
		return checkout, true
	}

	dirs := r.dirs()
	entries := r.refreshCached()
	if checkout, ok := best(entries, dirs, repo); ok {
		return checkout, true
	}
	return best(r.scan(entries, dirs), dirs, repo)
}

func (r *RealRepos) findConfigured(repo model.Repo) (model.Checkout, bool) {
	for _, block := range r.worktrees {
		if block.Repo == "" || block.Path == "" {
			continue
		}
		host, err := forge.Host(block)
		if err != nil {
			continue
		}
		configured := model.NewRepo(host, block.Repo)
		if !configured.Same(repo) {
			continue
		}
		path, err := r.home.ExpandPath(block.Path)
		if err != nil {
			continue
		}
		checkout := model.Checkout{Repo: configured, Path: path}
		if identity, ok := r.identityAt(path); ok {
			if remote, ok := identity.match(configured); ok {
				checkout.Remote = remote.Name
			}
		}
		return checkout, true
	}

	var other *model.Checkout
	for _, block := range r.worktrees {
		if block.Path == "" {
			continue
		}
		path, err := r.home.ExpandPath(block.Path)
		if err != nil {
			continue
		}
		identity, ok := r.identityAt(path)
		if !ok {
			continue
		}
		remote, ok := identity.match(repo)
		if !ok {
			continue
		}
		checkout := identity.checkout(remote)
		if identity.isPrimary(remote) {
			return checkout, true
		}
		if other == nil {
			other = &checkout
		}
	}
	if other != nil {
		return *other, true
	}
	return model.Checkout{}, false
}

func best(entries cache.Entries[Identity], dirs []Dir, repo model.Repo) (model.Checkout, bool) {
	scores := map[string]float64{}
	for _, dir := range dirs {
		if entry, ok := entries[filepath.Clean(dir.Path)]; ok && !entry.Missing {
			scores[entry.Value.Main] = max(scores[entry.Value.Main], dir.Score)
		}
	}

	var found model.Checkout
	var foundPrimary, ok bool
	for _, entry := range entries {
		if entry.Missing {
			continue
		}
		remote, matches := entry.Value.match(repo)
		if !matches {
			continue
		}
		checkout, primary := entry.Value.checkout(remote), entry.Value.isPrimary(remote)
		better := !ok
		switch {
		case better:
		case primary != foundPrimary:
			better = primary
		case scores[checkout.Path] != scores[found.Path]:
			better = scores[checkout.Path] > scores[found.Path]
		default:
			better = checkout.Path < found.Path
		}
		if better {
			found, foundPrimary, ok = checkout, primary, true
		}
	}
	return found, ok
}

func (i Identity) checkout(remote Remote) model.Checkout {
	return model.Checkout{Repo: remote.Repo, Path: i.Main, Remote: remote.Name}
}

func (i Identity) primary() (Remote, bool) {
	for _, remote := range i.Remotes {
		if remote.Name == "origin" {
			return remote, true
		}
	}
	if len(i.Remotes) == 1 {
		return i.Remotes[0], true
	}
	return Remote{}, false
}

func (i Identity) isPrimary(remote Remote) bool {
	primary, ok := i.primary()
	return ok && primary.Name == remote.Name
}

func (i Identity) match(repo model.Repo) (Remote, bool) {
	if primary, ok := i.primary(); ok && primary.Repo.Same(repo) {
		return primary, true
	}
	for _, remote := range i.Remotes {
		if remote.Repo.Same(repo) {
			return remote, true
		}
	}
	return Remote{}, false
}

func (r *RealRepos) identify(dir string) (Identity, bool) {
	identity, readRemotes, ok := r.inspect(dir)
	if !ok {
		return Identity{}, false
	}
	if info, err := r.os.Stat(identity.Config); err == nil {
		identity.ConfigModTime = info.ModTime()
	}
	urls, err := readRemotes()
	if err != nil {
		return Identity{}, false
	}
	for _, remote := range urls {
		if repo, ok := model.ParseRemoteURL(remote.URL); ok {
			identity.Remotes = append(identity.Remotes, Remote{Name: remote.Name, Repo: repo})
		}
	}
	return identity, len(identity.Remotes) > 0
}

func (r *RealRepos) inspect(dir string) (identity Identity, readRemotes func() ([]model.Remote, error), ok bool) {
	if root, isJj := r.nearestJjRepo(dir); isJj {
		gitDir, err := r.jj.GitDir(root)
		if err != nil {
			return Identity{}, nil, false
		}
		identity = Identity{Main: r.realPath(root), Config: filepath.Join(gitDir, "config")}
		return identity, func() ([]model.Remote, error) { return r.jj.Remotes(root) }, true
	}

	isGit, commonDir, err := r.git.GitCommonDir(dir)
	if err != nil || !isGit || commonDir == "" {
		return Identity{}, nil, false
	}
	commonDir = filepath.FromSlash(commonDir)
	if !filepath.IsAbs(commonDir) {
		commonDir = filepath.Join(dir, commonDir)
	}
	identity = Identity{Main: r.realPath(r.mainCheckout(dir, commonDir)), Config: filepath.Join(commonDir, "config")}
	return identity, func() ([]model.Remote, error) { return r.git.Remotes(dir) }, true
}

func (r *RealRepos) nearestJjRepo(dir string) (string, bool) {
	isJj, workspace, root := r.jj.Roots(dir)
	if !isJj {
		return "", false
	}
	for ; ; dir = filepath.Dir(dir) {
		if _, err := r.os.Stat(filepath.Join(dir, ".git")); err == nil {
			return "", false
		}
		if dir == workspace {
			return root, true
		}
	}
}

func (r *RealRepos) mainCheckout(dir, commonDir string) string {
	switch filepath.Base(commonDir) {
	case ".git", ".bare":
		return filepath.Dir(commonDir)
	}
	ok, topLevel, err := r.git.ShowTopLevel(dir)
	if err != nil || !ok || topLevel == "" {
		return commonDir
	}
	topLevel = filepath.FromSlash(topLevel)
	pointer, err := r.os.ReadFile(filepath.Join(topLevel, ".git"))
	if err == nil && strings.Contains(filepath.ToSlash(string(pointer)), "/worktrees/") {
		return commonDir
	}
	return topLevel
}

func (r *RealRepos) realPath(path string) string {
	if resolved, err := r.path.EvalSymlinks(path); err == nil {
		return resolved
	}
	return filepath.Clean(path)
}
