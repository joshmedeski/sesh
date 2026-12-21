package seshcli

import (
	"log/slog"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
)

func NewCacheCommand(base *BaseDeps) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "cache",
		Short: "Manage the session list cache",
	}
	cmd.AddCommand(newCacheRefreshCommand(base))
	return cmd
}

func newCacheRefreshCommand(base *BaseDeps) *cobra.Command {
	return &cobra.Command{
		Use:   "refresh",
		Short: "Rebuild the session list cache from live data",
		Long: `Fetch the slow sources (zoxide and custom sources) and rewrite the cache,
so the next 'sesh list' reflects changes made outside 'sesh connect'
(which refreshes the cache itself).

With cache_multiplexer = true the cache also holds the multiplexer's
sessions, and this is the command to run from tmux or rex hooks when a
session is created, closed or switched to. Concurrent runs are serialized,
so the last one to finish wrote the latest state.

Does nothing when the cache is disabled.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			deps, err := buildDeps(cmd, base)
			if err != nil {
				return err
			}
			if deps.CachingLister == nil {
				slog.Debug("cache refresh: cache is disabled, nothing to do")
				return nil
			}
			deps.CachingLister.Refresh()
			return nil
		},
	}
}

func spawnCacheRefresh(configPath string) {
	self, err := os.Executable()
	if err != nil {
		slog.Warn("cache: background refresh not started", "error", err)
		return
	}
	args := []string{"cache", "refresh"}
	if configPath != "" {
		args = append([]string{"--config", configPath}, args...)
	}
	cmd := exec.Command(self, args...)
	detach(cmd)
	if err := cmd.Start(); err != nil {
		slog.Warn("cache: background refresh not started", "error", err)
		return
	}
	_ = cmd.Process.Release()
}
