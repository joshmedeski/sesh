package seshcli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/joshmedeski/sesh/v2/zoxide"
)

func NewFrecencyCommand(base *BaseDeps) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "frecency",
		Short: "Manage the directories sesh ranks by frecency",
	}
	cmd.AddCommand(newFrecencyImportCommand(base))
	return cmd
}

func newFrecencyImportCommand(base *BaseDeps) *cobra.Command {
	return &cobra.Command{
		Use:   "import zoxide",
		Short: "Import zoxide's directories into the built-in frecency store",
		Long: `Import zoxide's directories into the built-in frecency store.

Reads zoxide's db.txt, or the db.zo of zoxide 0.10 and older, from
$_ZO_DATA_DIR or zoxide's default data directory. When neither can be read
it imports the output of 'zoxide query --list --score' instead, which keeps
the order but not the exact scores.

Safe to repeat: a directory in both keeps the larger rank and the newer
timestamp, so running it again only brings in what zoxide learned since.`,
		Args:      cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
		ValidArgs: []string{"zoxide"},
		RunE: func(cmd *cobra.Command, args []string) error {
			n, from, err := zoxide.NewNativeZoxide(zoxide.StorePath(), base.Shell).Import()
			if err != nil {
				return err
			}
			if n == 0 {
				_, err = fmt.Fprintln(cmd.OutOrStdout(), "nothing to import from zoxide")
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "imported %d directories from %s into %s\n", n, from, zoxide.StorePath())
			return err
		},
	}
}
