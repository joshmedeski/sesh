package seshcli

import (
	"github.com/spf13/cobra"
)

func NewRootCommand(version string) *cobra.Command {
	base := NewBaseDeps()

	rootCmd := &cobra.Command{
		Use:              "sesh",
		Version:          version,
		Short:            "Smart session manager for the terminal",
		Long:             "Sesh is a smart terminal session manager that helps you create and manage tmux sessions quickly and easily using zoxide.",
		TraverseChildren: true,
	}

	rootCmd.PersistentFlags().StringP("config", "C", "", "path to config file")

	rootCmd.AddCommand(
		NewCacheCommand(base),
		NewListCommand(base),
		NewLastCommand(base),
		NewConnectCommand(base),
		NewCloneCommand(base),
		NewMkdirCommand(base),
		NewRootSessionCommand(base),
		NewKillCommand(base),
		NewRenameCommand(base),
		NewPreviewCommand(base),
		NewPickerCommand(base),
		NewWindowCommand(base),
		NewWorktreeCommand(base),
		NewURLCommand(base),
	)

	return rootCmd
}
