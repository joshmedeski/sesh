package seshcli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/joshmedeski/sesh/v2/rex"
)

func NewRexCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rex",
		Short: "Set up the sesh plugin for Rex",
		Long: `Install the sesh plugin into Rex: actions for the picker, the worktree
picker, sesh url, sesh scripts, sesh last and the git root session, the keys you choose
in setup(), and a listener that runs 'sesh cache refresh' on Rex session events.`,
	}
	cmd.AddCommand(newRexLuaCommand(), newRexInstallCommand(), newRexUninstallCommand())
	return cmd
}

func newRexLuaCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "lua",
		Short: "Print the Rex plugin module",
		Long: `Print the Lua module behind the sesh Rex plugin, with this sesh binary
filled in. The loader in init.lua runs this on every config load, so the
plugin always matches the installed sesh.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			self := os.Args[0]
			if !filepath.IsAbs(self) {
				var err error
				if self, err = os.Executable(); err != nil {
					return err
				}
			}
			home, _ := os.UserHomeDir()
			_, err := fmt.Fprint(cmd.OutOrStdout(), rex.PluginLua(self, rex.PluginPath(self, home, os.Getenv("PATH"))))
			return err
		},
	}
}

func rexInstaller(cmd *cobra.Command) (rex.PluginInstaller, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return rex.PluginInstaller{}, err
	}
	yes, _ := cmd.Flags().GetBool("yes")
	return rex.PluginInstaller{
		Config: rex.ConfigPath(os.Getenv, home),
		Yes:    yes,
		In:     cmd.InOrStdin(),
		Out:    cmd.OutOrStdout(),
		Run: func(name string, args ...string) ([]byte, error) {
			return exec.Command(name, args...).CombinedOutput()
		},
	}, nil
}

func newRexInstallCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "install",
		Short: "Add the sesh plugin to Rex's init.lua",
		Long: `Write the sesh loader (sesh.lua) next to Rex's init.lua and add a
require("sesh").setup() call with the suggested keys to init.lua, then check
the config and reload Rex. init.lua is $REX_CONFIG, else
$XDG_CONFIG_HOME/rex/init.lua, else ~/.config/rex/init.lua. Symlinks are
followed, changed files are backed up to .bak, and a config that fails
'rex config check' is put back.

Running it again refreshes the loader and leaves an existing require("sesh")
alone, so the keys and options you set in setup() are kept.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			installer, err := rexInstaller(cmd)
			if err != nil {
				return err
			}
			return installer.Install()
		},
	}
	cmd.Flags().BoolP("yes", "y", false, "apply the changes without asking")
	return cmd
}

func newRexUninstallCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "uninstall",
		Short: "Remove the sesh plugin from Rex's init.lua",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			installer, err := rexInstaller(cmd)
			if err != nil {
				return err
			}
			return installer.Uninstall()
		},
	}
	cmd.Flags().BoolP("yes", "y", false, "apply the changes without asking")
	return cmd
}
