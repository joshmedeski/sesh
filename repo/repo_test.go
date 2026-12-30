package repo

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/joshmedeski/sesh/v2/cache"
	"github.com/joshmedeski/sesh/v2/execwrap"
	"github.com/joshmedeski/sesh/v2/git"
	"github.com/joshmedeski/sesh/v2/home"
	"github.com/joshmedeski/sesh/v2/jj"
	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/oswrap"
	"github.com/joshmedeski/sesh/v2/pathwrap"
	"github.com/joshmedeski/sesh/v2/shell"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fixture struct {
	t         *testing.T
	root      string
	cache     *cache.Namespace[Identity]
	worktrees []model.WorktreeConfig
	dirs      []Dir
}

func newFixture(t *testing.T) *fixture {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	ns := cache.NewNamespaceInDir[Identity](t.TempDir(), CacheName, CacheVersion, CacheTTL).WithMissingTTL(CacheMissingTTL)
	return &fixture{t: t, root: root, cache: ns}
}

func (f *fixture) repos() Repos {
	o := oswrap.NewOs()
	h := home.NewHome(o)
	sh := shell.NewShell(execwrap.NewExec(), h)
	return f.reposWith(git.NewGit(sh), jj.NewJj(o, sh))
}

func (f *fixture) reposWithoutVcs() Repos {
	return f.reposWith(git.NewMockGit(f.t), jj.NewMockJj(f.t))
}

func (f *fixture) reposWith(g git.Git, j jj.Jj) Repos {
	o := oswrap.NewOs()
	return NewRepos(f.worktrees, g, j, home.NewHome(o), o, pathwrap.NewPath(), f.cache, func() []Dir { return f.dirs })
}

func (f *fixture) run(name string, args ...string) {
	f.t.Helper()
	out, err := exec.Command(name, args...).CombinedOutput()
	require.NoError(f.t, err, "%s %v: %s", name, args, out)
}

func (f *fixture) git(dir string, args ...string) {
	f.t.Helper()
	f.run("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
}

func (f *fixture) mkdir(elem ...string) string {
	f.t.Helper()
	dir := filepath.Join(append([]string{f.root}, elem...)...)
	require.NoError(f.t, os.MkdirAll(dir, 0o755))
	return dir
}

func (f *fixture) clone(name string, remotes ...string) string {
	f.t.Helper()
	dir := f.mkdir(name)
	f.git(dir, "init", "-q")
	for i := 0; i < len(remotes); i += 2 {
		f.git(dir, "remote", "add", remotes[i], remotes[i+1])
	}
	old := time.Now().Add(-time.Hour)
	require.NoError(f.t, os.Chtimes(filepath.Join(dir, ".git", "config"), old, old))
	return dir
}

func (f *fixture) at(path string) model.Checkout {
	f.t.Helper()
	checkout, ok := f.repos().At(path)
	require.True(f.t, ok, "no repo at %s", path)
	return checkout
}

func (f *fixture) find(host, name string) model.Checkout {
	f.t.Helper()
	checkout, ok := f.repos().Find(model.Repo{Host: host, Name: name})
	require.True(f.t, ok, "no checkout of %s/%s", host, name)
	return checkout
}

func TestAtResolvesEveryDirectoryToTheMainCheckout(t *testing.T) {
	f := newFixture(t)
	app := f.clone("app", "origin", "git@github.com:me/app.git", "upstream", "https://github.com/org/app")
	f.git(app, "commit", "-q", "--allow-empty", "-m", "x")
	linked := filepath.Join(f.root, "linked")
	f.git(app, "worktree", "add", "-q", "--detach", linked)
	want := model.Checkout{Repo: model.NewRepo("github.com", "me/app"), Path: app, Remote: "origin"}

	assert.Equal(t, want, f.at(app))
	assert.Equal(t, want, f.at(f.mkdir("app", "src", "pkg")))
	assert.Equal(t, want, f.at(linked))
}

func TestAtBareLayouts(t *testing.T) {
	f := newFixture(t)
	source := f.clone("source")
	f.git(source, "commit", "-q", "--allow-empty", "-m", "x")

	for _, layout := range []struct{ gitDir, main string }{
		{filepath.Join("project", ".bare"), "project"},
		{"plain.git", "plain.git"},
	} {
		gitDir := filepath.Join(f.root, layout.gitDir)
		require.NoError(t, os.MkdirAll(filepath.Dir(gitDir), 0o755))
		f.git(f.root, "clone", "-q", "--bare", source, gitDir)
		f.git(gitDir, "remote", "set-url", "origin", "https://github.com/me/"+filepath.Base(layout.main))
		linked := filepath.Join(f.root, "wt-"+layout.main)
		f.git(gitDir, "worktree", "add", "-q", "--detach", linked)

		assert.Equal(t, filepath.Join(f.root, layout.main), f.at(linked).Path)
		assert.Equal(t, filepath.Join(f.root, layout.main), f.at(gitDir).Path)
	}
}

func TestAtSubmoduleIsItsOwnRepo(t *testing.T) {
	f := newFixture(t)
	library := f.clone("library")
	f.git(library, "commit", "-q", "--allow-empty", "-m", "x")
	app := f.clone("app", "origin", "https://github.com/me/app")
	f.git(app, "-c", "protocol.file.allow=always", "submodule", "--quiet", "add", library, "lib")
	lib := filepath.Join(app, "lib")
	f.git(lib, "remote", "set-url", "origin", "https://github.com/me/lib")

	assert.Equal(t, model.Checkout{Repo: model.NewRepo("github.com", "me/lib"), Path: lib, Remote: "origin"}, f.at(lib))
}

func TestAtWithoutOrigin(t *testing.T) {
	f := newFixture(t)
	single := f.clone("single", "upstream", "https://github.com/org/single")
	several := f.clone("several", "a", "https://github.com/a/several", "b", "https://github.com/b/several")

	assert.Equal(t, "org/single", f.at(single).Repo.Name)
	_, ok := f.repos().At(several)
	assert.False(t, ok)
}

func TestAtReadsTheCacheUntilTheConfigChanges(t *testing.T) {
	f := newFixture(t)
	app := f.clone("app", "origin", "https://github.com/me/old")
	f.at(app)

	checkout, ok := f.reposWithoutVcs().At(app)
	assert.True(t, ok)
	assert.Equal(t, "me/old", checkout.Repo.Name)

	f.git(app, "remote", "set-url", "origin", "https://github.com/me/new")
	assert.Equal(t, "me/new", f.at(app).Repo.Name)
	assert.Equal(t, app, f.find("github.com", "me/new").Path)
	_, ok = f.repos().Find(model.NewRepo("github.com", "me/old"))
	assert.False(t, ok)
}

func TestAtCachesDirectoriesWithoutARepo(t *testing.T) {
	f := newFixture(t)
	plain := f.mkdir("plain")
	noRemote := f.clone("no-remote")

	for _, dir := range []string{plain, noRemote} {
		_, ok := f.repos().At(dir)
		assert.False(t, ok)
		assert.True(t, f.cache.Load()[dir].Missing)
		_, ok = f.reposWithoutVcs().At(dir)
		assert.False(t, ok)
	}

	_, ok := f.reposWithoutVcs().At(filepath.Join(f.root, "absent"))
	assert.False(t, ok)
	assert.Len(t, f.cache.Load(), 2)
}

func TestCacheNeverHoldsCredentials(t *testing.T) {
	f := newFixture(t)
	f.at(f.clone("app", "origin", "https://user:s3cret@github.com/me/app.git"))

	data, err := os.ReadFile(f.cache.Path())
	require.NoError(t, err)
	assert.NotContains(t, string(data), "s3cret")
}

func TestFindScansKnownDirectoriesOnAMiss(t *testing.T) {
	f := newFixture(t)
	app := f.clone("app", "origin", "https://github.com/me/app")
	f.dirs = []Dir{{Path: f.mkdir("app", "src"), Score: 3}, {Path: f.mkdir("plain")}, {Path: filepath.Join(f.root, "absent")}, {Path: "relative"}}

	assert.Equal(t, model.Checkout{Repo: model.NewRepo("github.com", "me/app"), Path: app, Remote: "origin"}, f.find("GitHub.com", "ME/App"))
	assert.Len(t, f.cache.Load(), 2)
}

func TestFindDropsDeletedCheckouts(t *testing.T) {
	f := newFixture(t)
	app := f.clone("app", "origin", "https://github.com/me/app")
	f.at(app)
	require.NoError(t, os.RemoveAll(app))

	_, ok := f.repos().Find(model.NewRepo("github.com", "me/app"))
	assert.False(t, ok)
	assert.Empty(t, f.cache.Load())
}

func TestFindMatchesOtherRemotesAfterOrigin(t *testing.T) {
	f := newFixture(t)
	fork := f.clone("fork", "origin", "https://github.com/me/app", "upstream", "https://github.com/org/app")
	f.dirs = []Dir{{Path: fork, Score: 100}}
	assert.Equal(t, model.Checkout{Repo: model.NewRepo("github.com", "org/app"), Path: fork, Remote: "upstream"}, f.find("github.com", "org/app"))

	direct := f.clone("direct", "origin", "https://github.com/org/app")
	f.at(direct)
	assert.Equal(t, direct, f.find("github.com", "org/app").Path)
}

func TestFindPrefersTheHighestScore(t *testing.T) {
	f := newFixture(t)
	a := f.clone("a", "origin", "https://github.com/me/app")
	b := f.clone("b", "origin", "https://github.com/me/app")
	f.dirs = []Dir{{Path: a, Score: 1}, {Path: f.mkdir("b", "src"), Score: 9}, {Path: b}}

	assert.Equal(t, b, f.find("github.com", "me/app").Path)
}

func TestFindKeepsHostsApart(t *testing.T) {
	f := newFixture(t)
	lab := f.clone("lab", "origin", "https://gitlab.com/me/app")
	f.dirs = []Dir{{Path: lab, Score: 100}}
	_, ok := f.repos().Find(model.NewRepo("github.com", "me/app"))
	assert.False(t, ok)
	assert.Equal(t, lab, f.find("", "me/app").Path)

	hub := f.clone("hub", "origin", "https://github.com/me/app")
	f.dirs = append(f.dirs, Dir{Path: hub, Score: 1})
	assert.Equal(t, lab, f.find("gitlab.com", "me/app").Path)
	assert.Equal(t, hub, f.find("github.com", "me/app").Path)
	assert.Equal(t, hub, f.find("", "me/app").Path)
}

func TestFindPrefersWorktreeBlocks(t *testing.T) {
	f := newFixture(t)
	often := f.clone("often", "origin", "https://github.com/me/app")
	configured := f.clone("configured", "origin", "https://github.com/me/app")
	f.dirs = []Dir{{Path: often, Score: 100}}
	assert.Equal(t, often, f.find("github.com", "me/app").Path)

	f.worktrees = []model.WorktreeConfig{{Path: configured}}
	assert.Equal(t, configured, f.find("github.com", "me/app").Path)

	named := f.clone("named")
	f.worktrees = append(f.worktrees, model.WorktreeConfig{Path: named, Repo: "me/app"})
	assert.Equal(t, named, f.find("github.com", "me/app").Path)

	f.worktrees = []model.WorktreeConfig{{Path: named, Repo: "me/app", Host: "gitlab.com"}}
	assert.Equal(t, often, f.find("github.com", "me/app").Path)
}

func TestJjRepos(t *testing.T) {
	if _, err := exec.LookPath("jj"); err != nil {
		t.Skip("jj is not installed")
	}
	f := newFixture(t)
	t.Setenv("JJ_CONFIG", filepath.Join(f.mkdir("jj-config"), "config.toml"))
	f.git(f.root, "init", "-q")
	f.git(f.root, "remote", "add", "origin", "https://github.com/me/outer")

	for _, mode := range []string{"--colocate", "--no-colocate"} {
		name := "app" + mode
		app := filepath.Join(f.root, name)
		f.run("jj", "git", "init", mode, app)
		f.run("jj", "-R", app, "git", "remote", "add", "origin", "git@github.com:me/"+name+".git")
		workspace := filepath.Join(f.root, "ws"+mode)
		f.run("jj", "-R", app, "workspace", "add", workspace)
		want := model.Checkout{Repo: model.NewRepo("github.com", "me/"+name), Path: app, Remote: "origin"}

		assert.Equal(t, want, f.at(app))
		assert.Equal(t, want, f.at(f.mkdir(name, "src")))
		assert.Equal(t, want, f.at(workspace))

		vendored := f.clone(filepath.Join(name, "vendored"), "origin", "https://github.com/me/vendored")
		assert.Equal(t, "me/vendored", f.at(vendored).Repo.Name)

		f.run("jj", "-R", app, "git", "remote", "set-url", "origin", "https://github.com/me/moved"+mode)
		assert.Equal(t, "me/moved"+mode, f.at(app).Repo.Name)
	}
}
