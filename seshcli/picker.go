package seshcli

import (
	"github.com/spf13/cobra"

	"github.com/joshmedeski/sesh/v2/lister"
	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/picker"
	"github.com/joshmedeski/sesh/v2/update"
)

func NewPickerCommand(base *BaseDeps) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "picker",
		Aliases: []string{"pick", "pk"},
		Short:   "Interactive session picker",
		RunE: func(cmd *cobra.Command, args []string) error {
			deps, err := buildDeps(cmd, base)
			if err != nil {
				return err
			}
			if deps.CachingLister != nil {
				if noCache, _ := cmd.Flags().GetBool("no-cache"); noCache {
					deps.CachingLister.SkipRead()
				}
			}

			killSession, err := sessionToKill(cmd, deps.Mux)
			if err != nil {
				return err
			}

			config, _ := cmd.Flags().GetBool("config")
			running := runningFlag(cmd)
			zoxide, _ := cmd.Flags().GetBool("zoxide")
			hideAttached, _ := cmd.Flags().GetBool("hide-attached")
			sources := sourcesFlag(cmd)
			hideDuplicates, _ := cmd.Flags().GetBool("hide-duplicates")

			listerOpts := lister.ListOptions{
				Config:         config,
				HideAttached:   hideAttached,
				Running:        running,
				Zoxide:         zoxide,
				Sources:        sources,
				HideDuplicates: hideDuplicates,
			}
			fetchFunc := func() (model.SeshSessions, error) {
				return deps.Lister.List(listerOpts)
			}

			var pickerOpts picker.PickerOptions
			showIcons := showIconsFlag(cmd, deps.Config.Picker.ShowIcons)
			pickerOpts.ShowIcons = &showIcons
			pickerOpts.SeparatorAware = separatorAwareFlag(cmd)
			if cmd.Flags().Changed("prompt") {
				prompt, _ := cmd.Flags().GetString("prompt")
				pickerOpts.Prompt = &prompt
			} else if deps.Config.Picker.Prompt != "" {
				pickerOpts.Prompt = &deps.Config.Picker.Prompt
			}
			if cmd.Flags().Changed("no-alias-auto") {
				disableAliasAutoConnect, _ := cmd.Flags().GetBool("no-alias-auto")
				pickerOpts.DisableAliasAutoConnect = &disableAliasAutoConnect
			}
			pickerOpts.Preview = previewFlag(cmd)
			if cmd.Flags().Changed("placeholder") {
				placeholder, _ := cmd.Flags().GetString("placeholder")
				pickerOpts.Placeholder = &placeholder
			} else if deps.Config.Picker.Placeholder != "" {
				pickerOpts.Placeholder = &deps.Config.Picker.Placeholder
			}
			if deps.Config.Picker.Pointer != "" {
				pickerOpts.Pointer = &deps.Config.Picker.Pointer
			}
			if cmd.Flags().Changed("query") {
				query, _ := cmd.Flags().GetString("query")
				pickerOpts.Query = &query
			}

			version := cmd.Root().Version
			pickerOpts.UpdateNotice = func() string { return update.Notice(version) }

			chosen, err := deps.Picker.Pick(fetchFunc, pickerOpts)
			if err != nil {
				return err
			}

			if chosen == "" {
				return nil
			}

			if _, err := deps.Connector.Connect(chosen, model.ConnectOpts{KillSession: killSession}); err != nil {
				return err
			}

			return nil
		},
	}

	cmd.Flags().BoolP("config", "c", false, "show configured sessions")
	addKillCurrentFlag(cmd)
	addRunningFlags(cmd)
	cmd.Flags().BoolP("zoxide", "z", false, "show zoxide results")
	cmd.Flags().BoolP("hide-attached", "H", false, "don't show currently attached sessions")
	cmd.Flags().BoolP("icons", "i", false, "show icons")
	addSourceFlags(cmd)
	cmd.Flags().BoolP("hide-duplicates", "d", false, "hide duplicate entries")
	cmd.Flags().BoolP("separator-aware", "s", false, "match spaces to separators (-_/\\)")
	cmd.Flags().StringP("prompt", "p", "", "prompt shown in the picker TUI")
	cmd.Flags().String("placeholder", "", "placeholder text in the picker TUI")
	cmd.Flags().StringP("query", "q", "", "prefill the picker's filter with this query")
	cmd.Flags().Bool("no-alias-auto", false, "don't auto-connect when an alias is fully typed")
	cmd.Flags().Bool("preview", false, "show a preview of the highlighted session beside the list")
	cmd.Flags().Bool("no-preview", false, "hide the preview pane")
	cmd.Flags().Bool("no-cache", false, "list live sessions instead of reading the cache (still refreshes it)")

	return cmd
}

func showIconsFlag(cmd *cobra.Command, configured bool) bool {
	if !cmd.Flags().Changed("icons") {
		return configured
	}
	showIcons, _ := cmd.Flags().GetBool("icons")
	return showIcons
}

func separatorAwareFlag(cmd *cobra.Command) *bool {
	if !cmd.Flags().Changed("separator-aware") {
		return nil
	}
	separatorAware, _ := cmd.Flags().GetBool("separator-aware")
	return &separatorAware
}

// --no-preview wins over --preview so it can override a --preview
// baked into an alias or wrapper script.
func previewFlag(cmd *cobra.Command) *bool {
	if noPreview, _ := cmd.Flags().GetBool("no-preview"); noPreview {
		preview := false
		return &preview
	}
	if !cmd.Flags().Changed("preview") {
		return nil
	}
	preview, _ := cmd.Flags().GetBool("preview")
	return &preview
}
