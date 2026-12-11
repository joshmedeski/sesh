package seshcli

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/oswrap"
	"github.com/joshmedeski/sesh/v2/shell"
)

func NewRunCommand(base *BaseDeps) *cobra.Command {
	return &cobra.Command{
		Use:   "run <script> [args...]",
		Short: "Run a project script, like build or dev, in the current session",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			deps, err := buildDeps(cmd, base)
			if err != nil {
				return err
			}

			session, exists := deps.Lister.GetAttachedMuxSession()
			if !exists {
				return fmt.Errorf("no attached session to run %q in", args[0])
			}
			script, found := runCommand(deps.Config, deps.Os, session, args[0], args[1:])
			if !found {
				return fmt.Errorf("no %q script found in %s", args[0], session.Path)
			}
			return deps.Shell.ShellRun(session.Path, script)
		},
	}
}

func runCommand(config model.Config, o oswrap.Os, session model.SeshSession, name string, args []string) (string, bool) {
	quoted := make([]string, len(args))
	for i, arg := range args {
		quoted[i] = shell.Quote(arg)
	}
	withArgs := func(cmd ...string) string {
		return strings.Join(append(cmd, quoted...), " ")
	}

	for _, sc := range config.SessionConfigs {
		if script, ok := sc.Run[name]; ok && sc.Name == session.Name {
			return withArgs(script), true
		}
	}

	exists := func(file string) bool {
		_, err := o.Stat(filepath.Join(session.Path, file))
		return err == nil
	}
	switch {
	case exists("justfile"):
		return withArgs("just", shell.Quote(name)), true
	case exists("Makefile"):
		return withArgs("make", shell.Quote(name)), true
	case exists("package.json"):
		cmd := []string{packageManager(o, session.Path), "run", shell.Quote(name)}
		if len(args) > 0 {
			cmd = append(cmd, "--")
		}
		return withArgs(cmd...), true
	}
	return "", false
}

func packageManager(o oswrap.Os, dir string) string {
	lockfiles := []struct{ lockfile, bin string }{
		{"bun.lock", "bun"},
		{"bun.lockb", "bun"},
		{"pnpm-lock.yaml", "pnpm"},
		{"yarn.lock", "yarn"},
		{"package-lock.json", "npm"},
	}
	for {
		for _, l := range lockfiles {
			if _, err := o.Stat(filepath.Join(dir, l.lockfile)); err == nil {
				return l.bin
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "npm"
		}
		dir = parent
	}
}
