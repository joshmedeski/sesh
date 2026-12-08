package seshcli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/joshmedeski/sesh/v2/mux"
)

func NewKillCommand(base *BaseDeps) *cobra.Command {
	return &cobra.Command{
		Use:   "kill <name>",
		Short: "Kill a running session",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			deps, err := buildDeps(cmd, base)
			if err != nil {
				return err
			}
			return killSession(deps.Mux, args[0])
		},
	}
}

func killSession(m mux.Mux, name string) error {
	killer, ok := m.(mux.SessionKiller)
	if !ok {
		return fmt.Errorf("killing sessions is not supported on %s", m.Name())
	}
	_, err := killer.KillSession(name)
	return err
}
