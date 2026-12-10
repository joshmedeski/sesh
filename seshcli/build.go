package seshcli

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/oswrap"
)

func NewBuildCommand(base *BaseDeps) *cobra.Command {
	return &cobra.Command{
		Use:   "build",
		Short: "Build the project of the current session",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			deps, err := buildDeps(cmd, base)
			if err != nil {
				return err
			}

			session, exists := deps.Lister.GetAttachedMuxSession()
			if !exists {
				return fmt.Errorf("no attached session to build")
			}
			build, found := buildCommand(deps.Config, deps.Os, session)
			if !found {
				return fmt.Errorf("no build found in %s", session.Path)
			}
			return deps.Shell.ShellRun(session.Path, build)
		},
	}
}

func buildCommand(config model.Config, o oswrap.Os, session model.SeshSession) (string, bool) {
	for _, sc := range config.SessionConfigs {
		if sc.Name == session.Name && sc.Build != "" {
			return sc.Build, true
		}
	}

	exists := func(name string) bool {
		_, err := o.Stat(filepath.Join(session.Path, name))
		return err == nil
	}
	switch {
	case exists(".b"):
		return "./.b", true
	case exists("justfile"):
		return "just build", true
	case exists("Makefile"):
		return "make build", true
	case exists("package.json"):
		return packageManager(exists) + " run build", true
	}
	return "", false
}

func packageManager(exists func(string) bool) string {
	lockfiles := []struct{ lockfile, bin string }{
		{"bun.lock", "bun"},
		{"bun.lockb", "bun"},
		{"pnpm-lock.yaml", "pnpm"},
		{"yarn.lock", "yarn"},
	}
	for _, l := range lockfiles {
		if exists(l.lockfile) {
			return l.bin
		}
	}
	return "npm"
}
