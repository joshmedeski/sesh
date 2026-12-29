package seshcli

import (
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/joshmedeski/sesh/v2/connector"
	"github.com/joshmedeski/sesh/v2/home"
	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/nativehost"
	"github.com/joshmedeski/sesh/v2/pathwrap"
	"github.com/joshmedeski/sesh/v2/repo"
	"github.com/joshmedeski/sesh/v2/worktree"
)

// browserPages opens what a forge page is about: the worktree for an issue or
// pull request, or the repo's main checkout for any other page and for repos
// without a [[worktree]] block.
type browserPages struct {
	worktree  worktree.Worktree
	repos     repo.Repos
	connector connector.Connector
	sessions  []model.SessionConfig
	home      home.Home
	path      pathwrap.Path
}

func newBrowserPages(deps *Deps) browserPages {
	return browserPages{deps.Worktree, deps.Repos, deps.Connector, deps.Config.SessionConfigs, deps.Home, deps.Path}
}

func (p browserPages) connect(req nativehost.Request) (nativehost.Response, error) {
	if req.URL == "" {
		return nativehost.Response{}, errors.New("this page has no URL to open")
	}
	if worktree.IsRef(req.URL) {
		message, err := p.worktree.Connect(model.WorktreeConnectOpts{Ref: req.URL, Switch: true})
		var unconfigured worktree.UnconfiguredRepoError
		if !errors.As(err, &unconfigured) {
			return nativehost.Response{Message: message}, err
		}
	}
	wanted, checkout, found, err := p.checkout(req.URL)
	if err != nil {
		return nativehost.Response{}, err
	}
	if !found {
		return nativehost.Response{}, fmt.Errorf("no checkout of %s found on this machine", wanted.Name)
	}
	target, _, err := p.session(checkout)
	if err != nil {
		return nativehost.Response{}, err
	}
	message, err := p.connector.Connect(target, model.ConnectOpts{Switch: true})
	return nativehost.Response{Message: message}, err
}

func (p browserPages) status(req nativehost.Request) (nativehost.Response, error) {
	if worktree.IsRef(req.URL) {
		status, err := p.worktree.Status(req.URL)
		if err != nil {
			return nativehost.Response{}, err
		}
		if status.State != model.WorktreeUnconfigured {
			return nativehost.Response{Worktree: &status}, nil
		}
	}
	wanted, checkout, found, err := p.checkout(req.URL)
	if err != nil {
		return nativehost.Response{}, err
	}
	status := model.WorktreeStatus{State: model.WorktreeUncloned, Repo: wanted.Name, Main: true}
	if !found {
		return nativehost.Response{Worktree: &status}, nil
	}
	if status.Path, err = p.home.ShortenHome(checkout.Path); err != nil {
		return nativehost.Response{}, err
	}
	_, running, err := p.session(checkout)
	if err != nil {
		return nativehost.Response{}, err
	}
	status.State, status.Session = model.WorktreeIdle, running
	if running != "" {
		status.State = model.WorktreeRunning
	}
	return nativehost.Response{Worktree: &status}, nil
}

func (p browserPages) checkout(url string) (wanted model.Repo, checkout model.Checkout, found bool, err error) {
	candidates := model.ReposInPageURL(url)
	if len(candidates) == 0 {
		return model.Repo{}, model.Checkout{}, false, fmt.Errorf("no repo in %q", url)
	}
	for _, candidate := range candidates {
		if checkout, ok := p.repos.Find(candidate); ok {
			return candidate, checkout, true, nil
		}
	}
	return candidates[0], model.Checkout{}, false, nil
}

// session returns what to connect to for a checkout, and the name of its
// session if one is running. A directory can have several configured sessions:
// a running one wins, then one named after the repo, then the first.
func (p browserPages) session(checkout model.Checkout) (target string, running string, err error) {
	configured := p.configuredSessions(checkout.Path)
	for _, name := range append(configured, checkout.Path) {
		connection, err := p.connector.Resolve(name)
		if err != nil {
			return "", "", err
		}
		if connection.Found && !connection.New {
			return connection.Session.Name, connection.Session.Name, nil
		}
	}
	for _, name := range configured {
		if strings.EqualFold(name, path.Base(checkout.Repo.Name)) {
			return name, "", nil
		}
	}
	if len(configured) > 0 {
		return configured[0], "", nil
	}
	return checkout.Path, "", nil
}

func (p browserPages) configuredSessions(dir string) []string {
	dir = p.realPath(dir)
	var names []string
	for _, session := range p.sessions {
		if session.Name == "" || session.Path == "" {
			continue
		}
		if expanded, err := p.home.ExpandPath(session.Path); err == nil && p.realPath(expanded) == dir {
			names = append(names, session.Name)
		}
	}
	return names
}

func (p browserPages) realPath(dir string) string {
	if resolved, err := p.path.EvalSymlinks(dir); err == nil {
		dir = resolved
	}
	if abs, err := p.path.Abs(dir); err == nil {
		return abs
	}
	return dir
}
