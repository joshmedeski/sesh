package cloner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/joshmedeski/sesh/v2/connector"
	"github.com/joshmedeski/sesh/v2/git"
	"github.com/joshmedeski/sesh/v2/jj"
	"github.com/joshmedeski/sesh/v2/model"
)

type Cloner interface {
	// Clones a git repository
	Clone(opts model.GitCloneOptions) (string, error)
}

type RealCloner struct {
	connector connector.Connector
	git       git.Git
	jj        jj.Jj
}

func NewCloner(connector connector.Connector, git git.Git, jj jj.Jj) Cloner {
	return &RealCloner{
		connector: connector,
		git:       git,
		jj:        jj,
	}
}

func (c *RealCloner) Clone(opts model.GitCloneOptions) (string, error) {
	path := getPath(opts)
	switch opts.Vcs {
	case "jj":
		if err := c.jj.Clone(opts.Repo, path, opts.GitFlags...); err != nil {
			return "", err
		}
	case "", "git":
		if _, err := c.git.Clone(opts.Repo, opts.CmdDir, opts.Dir, opts.GitFlags...); err != nil {
			return "", err
		}
	default:
		return "", fmt.Errorf("unsupported vcs %q: use git or jj", opts.Vcs)
	}

	return c.connector.Connect(path, opts.Connect)
}

func getPath(opts model.GitCloneOptions) string {
	// git and jj take an absolute --dir as it is, not relative to cmdDir.
	if filepath.IsAbs(opts.Dir) {
		return opts.Dir
	}

	var path string
	if opts.CmdDir != "" {
		path = opts.CmdDir
	} else {
		path, _ = os.Getwd()
	}

	if opts.Dir != "" {
		path = path + "/" + opts.Dir
	} else {
		repoName := getRepoName(opts.Repo)
		path = path + "/" + repoName
	}
	return path
}

func getRepoName(url string) string {
	name := strings.TrimRight(url, "/")
	name = strings.TrimSuffix(name, "/.git")
	name = strings.TrimSuffix(name, ".git")
	name = strings.TrimRight(name, "/")
	return name[strings.LastIndexAny(name, "/:")+1:]
}
