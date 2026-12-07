package namer

import (
	"fmt"

	"github.com/joshmedeski/sesh/v2/git"
	"github.com/joshmedeski/sesh/v2/home"
	"github.com/joshmedeski/sesh/v2/jj"
	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/pathwrap"
)

type Namer interface {
	// Names a sesh session from a given path
	Name(path string) (string, error)
	// Names a sesh session from the root of a given path
	RootName(path string) (string, error)
}

type RealNamer struct {
	pathwrap pathwrap.Path
	git      git.Git
	jj       jj.Jj
	home     home.Home
	config   model.Config
	keepDots func() bool
}

func NewNamer(pathwrap pathwrap.Path, git git.Git, jj jj.Jj, home home.Home, config model.Config, keepDots func() bool) Namer {
	return &RealNamer{
		pathwrap: pathwrap,
		git:      git,
		jj:       jj,
		home:     home,
		config:   config,
		keepDots: keepDots,
	}
}

func (n *RealNamer) Name(path string) (string, error) {
	path, err := n.pathwrap.EvalSymlinks(path)
	if err != nil {
		return "", err
	}

	strategies := []func(*RealNamer, string) (string, error){
		nameSubstitution,
		gitName,
		jjName,
		dirName,
	}

	for _, strategy := range strategies {
		name, err := strategy(n, path)
		if err != nil {
			return "", err
		}
		// A strategy only wins if its output survives normalization. A rule
		// that rewrites the path to whitespace, for example, collapses to
		// nothing here and must not be handed to tmux as a session name.
		if valid := convertToValidName(name, n.dotsAllowed()); valid != "" {
			return valid, nil
		}
	}
	return "", fmt.Errorf("could not determine name from path: %s", path)
}

func (n *RealNamer) RootName(path string) (string, error) {
	path, err := n.pathwrap.EvalSymlinks(path)
	if err != nil {
		return "", err
	}

	strategies := []func(*RealNamer, string) (string, error){
		nameSubstitution,
		gitRootName,
		jjRootName,
		dirName,
	}

	for _, strategy := range strategies {
		name, err := strategy(n, path)
		if err != nil {
			return "", err
		}
		if valid := convertToValidName(name, n.dotsAllowed()); valid != "" {
			return valid, nil
		}
	}
	return "", fmt.Errorf("could not determine root name from path: %s", path)
}
