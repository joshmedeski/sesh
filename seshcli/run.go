package seshcli

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/oswrap"
	"github.com/joshmedeski/sesh/v2/shell"
)

func NewRunCommand(base *BaseDeps) *cobra.Command {
	return &cobra.Command{
		Use:   "run <script>",
		Short: "Run a project script, like build or dev, in the current session",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			deps, err := buildDeps(cmd, base)
			if err != nil {
				return err
			}

			session, exists := deps.Lister.GetAttachedMuxSession()
			if !exists {
				return fmt.Errorf("no attached session to run %q in", args[0])
			}
			script, found := runCommand(deps.Config, deps.Os, session, args[0])
			if !found {
				return fmt.Errorf("no %q script found in %s", args[0], session.Path)
			}
			return deps.Shell.ShellRun(session.Path, script)
		},
	}
}

func runCommand(config model.Config, o oswrap.Os, session model.SeshSession, name string) (string, bool) {
	for _, sc := range config.SessionConfigs {
		if script, ok := sc.Run[name]; ok && sc.Name == session.Name {
			return script, true
		}
	}

	exists := func(file string) bool {
		_, err := o.Stat(filepath.Join(session.Path, file))
		return err == nil
	}
	quoted := shell.Quote(name)
	switch {
	case exists("justfile"):
		return "just " + quoted, true
	case exists("Makefile"):
		return "make " + quoted, true
	case exists("package.json"):
		return packageManager(exists) + " run " + quoted, true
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
