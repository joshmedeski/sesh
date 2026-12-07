package seshcli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/joshmedeski/sesh/v2/mux"
)

const killCurrentUsage = "Kill the current session after switching to the new one"

func addKillCurrentFlag(cmd *cobra.Command) {
	cmd.Flags().BoolP("kill-current", "k", false, killCurrentUsage)
}

func sessionToKill(cmd *cobra.Command, m mux.Mux) (string, error) {
	if kill, _ := cmd.Flags().GetBool("kill-current"); !kill {
		return "", nil
	}
	if background, _ := cmd.Flags().GetBool("background"); background {
		return "", errors.New("can't use --kill-current with --background, which keeps you in the current session")
	}
	if !m.IsAttached() {
		return "", nil
	}
	getter, canGet := m.(mux.CurrentSessionGetter)
	_, canKill := m.(mux.SessionKiller)
	if !canGet || !canKill {
		return "", fmt.Errorf("killing the current session (--kill-current) is not supported on %s", m.Name())
	}
	name, err := getter.GetCurrentSession()
	if err != nil {
		return "", fmt.Errorf("couldn't find the current session to kill: %w", err)
	}
	return strings.TrimSpace(name), nil
}
