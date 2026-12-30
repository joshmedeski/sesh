package seshcli

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"

	"github.com/joshmedeski/sesh/v2/clipboard"
	"github.com/spf13/cobra"

	"github.com/joshmedeski/sesh/v2/browser"
	"github.com/joshmedeski/sesh/v2/cache"
	"github.com/joshmedeski/sesh/v2/cloner"
	"github.com/joshmedeski/sesh/v2/configurator"
	"github.com/joshmedeski/sesh/v2/connector"
	"github.com/joshmedeski/sesh/v2/dir"
	"github.com/joshmedeski/sesh/v2/execwrap"
	"github.com/joshmedeski/sesh/v2/focuser"
	"github.com/joshmedeski/sesh/v2/forge"
	"github.com/joshmedeski/sesh/v2/formatter"
	"github.com/joshmedeski/sesh/v2/git"
	"github.com/joshmedeski/sesh/v2/github"
	"github.com/joshmedeski/sesh/v2/gitlab"
	"github.com/joshmedeski/sesh/v2/herdr"
	"github.com/joshmedeski/sesh/v2/herdrapp"
	"github.com/joshmedeski/sesh/v2/home"
	"github.com/joshmedeski/sesh/v2/icon"
	"github.com/joshmedeski/sesh/v2/jj"
	"github.com/joshmedeski/sesh/v2/json"
	"github.com/joshmedeski/sesh/v2/lister"
	"github.com/joshmedeski/sesh/v2/ls"
	"github.com/joshmedeski/sesh/v2/mkdirer"
	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/mux"
	"github.com/joshmedeski/sesh/v2/namer"
	"github.com/joshmedeski/sesh/v2/oswrap"
	"github.com/joshmedeski/sesh/v2/pathwrap"
	"github.com/joshmedeski/sesh/v2/picker"
	"github.com/joshmedeski/sesh/v2/previewer"
	"github.com/joshmedeski/sesh/v2/repo"
	"github.com/joshmedeski/sesh/v2/rex"
	"github.com/joshmedeski/sesh/v2/runtimewrap"
	"github.com/joshmedeski/sesh/v2/shell"
	"github.com/joshmedeski/sesh/v2/startup"
	"github.com/joshmedeski/sesh/v2/tmux"
	"github.com/joshmedeski/sesh/v2/worktree"
	"github.com/joshmedeski/sesh/v2/zoxide"
)

// BaseDeps holds config-free dependencies that can be constructed eagerly.
type BaseDeps struct {
	Exec    execwrap.Exec
	Os      oswrap.Os
	Path    pathwrap.Path
	Runtime runtimewrap.Runtime
	Home    home.Home
	Shell   shell.Shell
	Json    json.Json
	Git     git.Git
	Jj      jj.Jj
	Github  forge.Forge
	Gitlab  forge.Forge
	Issues  github.IssueDetailer
	Focuser focuser.Focuser
	Dir     dir.Dir
	Zoxide  zoxide.Zoxide
}

// Deps holds all dependencies including config-dependent ones.
type Deps struct {
	BaseDeps
	Config        model.Config
	Mux           mux.Mux
	Tmux          tmux.Tmux
	Pane          mux.PaneReader
	Lister        lister.Lister
	Picker        picker.Picker
	CachingLister *lister.CachingLister
	Startup       startup.Startup
	Namer         namer.Namer
	Connector     connector.Connector
	Icon          icon.Icon
	Previewer     previewer.Previewer
	Cloner        cloner.Cloner
	ForgeResolver forge.Resolver
	Repos         repo.Repos
	Worktree      worktree.Worktree
	Browser       browser.Browser
	Mkdirer       mkdirer.Mkdirer
}

// NewBaseDeps constructs all config-free dependencies.
func NewBaseDeps() *BaseDeps {
	exec := execwrap.NewExec()
	os := oswrap.NewOs()
	path := pathwrap.NewPath()
	runtime := runtimewrap.NewRunTime()

	h := home.NewHome(os)
	sh := shell.NewShell(exec, h)
	j := json.NewJson()

	g := git.NewGit(sh)
	gh := github.NewGithub(sh, g)
	gl := gitlab.NewGitlab(sh, g)
	fo := focuser.NewFocuser(runtime, sh)
	jjr := jj.NewJj(os, sh)
	d := dir.NewDir(os, g, jjr, path)

	return &BaseDeps{
		Exec:    exec,
		Os:      os,
		Path:    path,
		Runtime: runtime,
		Home:    h,
		Shell:   sh,
		Json:    j,
		Git:     g,
		Jj:      jjr,
		Github:  gh,
		Issues:  gh,
		Gitlab:  gl,
		Focuser: fo,
		Dir:     d,
	}
}

// BuildAll loads config and constructs all config-dependent dependencies.
func (b *BaseDeps) BuildAll(configPath string) (*Deps, error) {
	config, err := configurator.NewConfiguratorWithPath(b.Os, b.Path, b.Runtime, configPath).GetConfig()
	if err != nil {
		return nil, err
	}

	slog.Debug("deps: BuildAll", "config", config)

	b.Zoxide = zoxide.NewZoxide(b.Shell, config.Frecency)

	t := selectMux(config, b.Os, b.Shell)
	tx, isTmux := t.(tmux.Tmux)
	if !isTmux {
		tx = tmux.NewTmux(b.Os, b.Shell, config.TmuxCommand)
	}
	sources := lister.ResolveSources(config.SourceConfigs, t.Name(), b.Exec.LookPath)

	l := ls.NewLs(config, b.Shell)
	ic := icon.NewIcon(config, t.Name())
	fm := formatter.NewFormatter(ic)
	issueCache := cache.NewNamespace[forge.Issue](
		worktree.IssueCacheName, worktree.IssueCacheVersion, worktree.IssueCacheTTL,
	).WithMissingTTL(worktree.IssueCacheMissingTTL)
	prIssueCache := cache.NewNamespace[int](
		worktree.PrIssueCacheName, worktree.PrIssueCacheVersion, worktree.PrIssueCacheTTL,
	)

	forgeFromConfig := func(cfg model.WorktreeConfig) (forge.Forge, error) {
		switch cfg.Forge {
		case model.ForgeGithub, "":
			return b.Github, nil

		case model.ForgeGitlab:
			return b.Gitlab, nil
		}
		return nil, fmt.Errorf("unsupported forge %q", cfg.Forge)
	}
	var wt worktree.Worktree
	fr := forge.NewResolver(
		forgeFromConfig,
		func(path string) (forge.Forge, error) {
			mainWt, err := wt.MainWorktree(path)
			if err != nil {
				return nil, err
			}
			for _, cfg := range config.WorktreeConfigs {
				expanded, err := b.Home.ExpandPath(cfg.Path)
				if err != nil {
					return nil, err
				}
				if expanded == mainWt {
					return forgeFromConfig(cfg)
				}
			}
			ok, host, err := b.Git.RemoteHost(path, "origin")
			if err != nil {
				return nil, err
			}
			if ok && strings.Contains(host, "gitlab") {
				return b.Gitlab, nil
			}
			return b.Github, nil
		},
	)
	li := lister.NewLister(config, b.Home, t, b.Zoxide, b.Shell, sources, fm, fr, issueCache)

	var usedLister lister.Lister = li
	cachedLi := newCachingLister(config, t.Name(), li)
	if cachedLi != nil {
		usedLister = cachedLi
		cachedLi.RefreshDetached(func() { spawnCacheRefresh(configPath) })
		if _, native := b.Zoxide.(*zoxide.NativeZoxide); native {
			cachedLi.ListZoxideLive()
		}
	}

	s := startup.NewStartup(config, usedLister, t, b.Home)
	keepDots := func() bool { return true }
	if isTmux {
		keepDots = sync.OnceValue(func() bool {
			return tmux.KeepsDottedNames(b.Exec, b.Os, b.Shell, config.TmuxCommand)
		})
	}
	n := namer.NewNamer(b.Path, b.Git, b.Jj, b.Home, config, keepDots)
	repos := repo.NewRepos(
		config.WorktreeConfigs, b.Git, b.Jj, b.Home, b.Os, b.Path, repo.NewCache(),
		func() []repo.Dir { return repoDirs(b.Zoxide, t) },
	)
	c := connector.NewConnector(
		config, b.Dir, b.Home, usedLister, n, s, t, b.Zoxide, b.Shell, sources.Enabled, b.Focuser,
		connector.OnOpen(func(path string) { repos.At(path) }),
	)
	p := previewer.NewPreviewer(usedLister, t, ic, b.Dir, b.Home, l, config, b.Shell)
	cl := cloner.NewCloner(c, b.Git, b.Jj)
	br := browser.NewBrowser(b.Runtime, b.Shell, config.Browser)

	cb := clipboard.NewClipboard()
	wt = worktree.NewWorktree(config, b.Git, b.Jj, fr, c, br, cb, b.Home, b.Os, b.Path, issueCache, prIssueCache)
	// Removing an entry from the picker has to be written through to the cache,
	// or the next launch reads back the directory that was just removed. Nil
	// when caching is off: the picker refetches every time anyway.
	var refreshCache picker.CacheRefreshFunc
	if cachedLi != nil {
		refreshCache = func() { cachedLi.RefreshCache() }
	}
	pk := picker.NewPicker(config, p, b.Home, usedLister, b.Zoxide, t, fr, refreshCache, issueCache)
	mk := mkdirer.NewMkdirer(b.Os, b.Home, c)

	return &Deps{
		BaseDeps:      *b,
		Config:        config,
		Mux:           t,
		Tmux:          tx,
		Pane:          paneReader(t, tx),
		Lister:        usedLister,
		Picker:        pk,
		CachingLister: cachedLi,
		Startup:       s,
		Namer:         n,
		Connector:     c,
		Icon:          ic,
		Previewer:     p,
		Cloner:        cl,
		Worktree:      wt,
		ForgeResolver: fr,
		Repos:         repos,
		Browser:       br,
		Mkdirer:       mk,
	}, nil
}

func repoDirs(z zoxide.Zoxide, m mux.Mux) []repo.Dir {
	var dirs []repo.Dir
	results, err := z.ListResults()
	if err != nil {
		slog.Debug("repo dirs: could not list frecency", "error", err)
	}
	for _, result := range results {
		dirs = append(dirs, repo.Dir{Path: result.Path, Score: result.Score})
	}
	sessions, err := m.ListSessions()
	if err != nil {
		slog.Debug("repo dirs: could not list sessions", "error", err)
	}
	for _, session := range sessions {
		dirs = append(dirs, repo.Dir{Path: session.Path})
	}
	return dirs
}

// buildDeps reads the --config flag from cobra and builds all dependencies.
func buildDeps(cmd *cobra.Command, base *BaseDeps) (*Deps, error) {
	configPath, _ := cmd.Root().PersistentFlags().GetString("config")
	deps, err := base.BuildAll(configPath)
	if err != nil {
		var human *configurator.ConfigError
		if errors.As(err, &human) {
			_, _ = fmt.Fprintln(cmd.ErrOrStderr(), human.Human())
		}
		slog.Error("buildDeps", "error", err)
		return nil, err
	}
	return deps, nil
}

// newCachingLister returns nil when the cache is disabled.
func newCachingLister(config model.Config, muxName string, li lister.SourceLister) *lister.CachingLister {
	if !config.Cache {
		return nil
	}
	if !config.CacheMultiplexer {
		return lister.NewCachingLister(li, cache.NewFileCache())
	}
	cl := lister.NewCachingLister(li, cache.NewMuxFileCache(muxName))
	cl.CacheMux()
	return cl
}

func paneReader(m mux.Mux, fallback mux.PaneReader) mux.PaneReader {
	if p, ok := m.(mux.PaneReader); ok {
		return p
	}
	return fallback
}

// selectMux picks the multiplexer backend. "auto" follows the environment:
// inside a herdr pane sesh drives herdr, everywhere else tmux, so one config
// works for a user who runs both.
func selectMux(config model.Config, os oswrap.Os, sh shell.Shell) mux.Mux {
	choice := config.Multiplexer
	if choice == "" || choice == "auto" {
		choice = "tmux"
		if os.Getenv("HERDR_ENV") != "" || os.Getenv("HERDR_WORKSPACE_ID") != "" {
			choice = herdr.Name
		} else if os.Getenv("HC_TERMINAL_ID") != "" {
			choice = herdrapp.Name
		} else if os.Getenv("TMUX") == "" && os.Getenv("REX_BLOCK") != "" {
			choice = rex.Name
		}
	}
	switch choice {
	case herdr.Name:
		return herdr.NewHerdr(os, sh, herdr.NewSocketClient(herdr.SocketPath(os)), "")
	case herdrapp.Name:
		return herdrapp.NewApp(os, sh)
	case rex.Name:
		return rex.New(os, sh, config.Rex.AllHosts).RecordSwitches(cache.Dir())
	default:
		return tmux.NewTmux(os, sh, config.TmuxCommand)
	}
}
