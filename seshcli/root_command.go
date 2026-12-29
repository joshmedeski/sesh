package seshcli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/joshmedeski/sesh/v2/update"
)

func NewRootCommand(version string) *cobra.Command {
	base := NewBaseDeps()

	rootCmd := &cobra.Command{
		Use:              "sesh",
		Version:          version,
		Short:            "Smart session manager for the terminal",
		Long:             "Sesh is a smart terminal session manager that helps you create and manage tmux sessions quickly and easily, ranking directories by frecency.",
		TraverseChildren: true,
	}

	rootCmd.SetVersionTemplate(`{{printf "%s version %s" .Name .Version}}
{{updateNotice .Version}}`)
	cobra.AddTemplateFunc("updateNotice", func(v string) string {
		if notice := update.Notice(v); notice != "" {
			_, _ = fmt.Fprintln(rootCmd.ErrOrStderr(), notice)
		}
		return ""
	})

	rootCmd.PersistentFlags().StringP("config", "C", "", "path to config file")

	rootCmd.AddCommand(
		NewCacheCommand(base),
		NewFrecencyCommand(base),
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
		NewScriptsCommand(base),
		NewRexCommand(),
		NewBrowserCommand(base),
	)

	return rootCmd
}
