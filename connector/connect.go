package connector

import (
	"fmt"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/mux"
)

// TODO: make it configurable to change the order of connection establishments?
// ["running", "config", "dir", "zoxide"]
// TODO: make it configurable to disable certain strategies (including flags for optimized fzf commands)
// sesh connect --config (sesh list --config | fzf)
var strategies = []func(*RealConnector, string) (model.Connection, error){
	paneStrategy,
	muxStrategy,
	sourceStrategy,
	configStrategy,
	configWildcardStrategy,
	dirStrategy,
	targetStrategy,
	zoxideStrategy,
}

// Resolve runs the strategy chain to work out what a name refers to, without
// touching tmux. Window and pane connects share it so they identify a session
// exactly the way `sesh connect` does.
func (c *RealConnector) Resolve(name string) (model.Connection, error) {
	name = c.resolveAlias(name)
	for _, strategy := range strategies {
		connection, err := strategy(c, name)
		if err != nil {
			return model.Connection{}, fmt.Errorf("failed to establish connection: %w", err)
		}
		if connection.Found {
			return connection, nil
		}
	}
	return model.Connection{Found: false}, nil
}

// TODO: send to logging (local txt file?)
func (c *RealConnector) Connect(name string, opts model.ConnectOpts) (string, error) {
	connectStrategy := map[string]func(c *RealConnector, connection model.Connection, opts model.ConnectOpts) (string, error){
		"pane":            connectToPane,
		"target":          connectToTarget,
		"running":         connectToMux,
		"config":          connectToMux,
		"config_wildcard": connectToMux,
		"dir":             connectToMux,
		"zoxide":          connectToMux,
	}

	connection, err := c.Resolve(name)
	if err != nil {
		return "", err
	}
	if !connection.Found {
		return "", fmt.Errorf("no connection found for '%s'", name)
	}

	// TODO: allow CLI flag to disable zoxide and overwrite all settings?
	// sesh connect --ignore-zoxide "dotfiles"
	if connection.AddToZoxide {
		_ = c.zoxide.Add(connection.Session.Path)
	}
	if c.onOpen != nil && connection.Session.Path != "" {
		c.onOpen(connection.Session.Path)
	}
	connect, ok := connectStrategy[connection.Session.Src]
	if !ok {
		connect = connectToSource
	}
	out, err := connect(c, connection, opts)
	if err != nil || opts.Background {
		return out, err
	}
	return out, c.killReplaced(opts.KillSession, connection.Session.Name)
}

func (c *RealConnector) killReplaced(replaced string, target string) error {
	if replaced == "" || replaced == target {
		return nil
	}
	killer, ok := c.mux.(mux.SessionKiller)
	if !ok {
		return fmt.Errorf("killing sessions is not supported on %s", c.mux.Name())
	}
	if _, err := killer.KillSession(replaced); err != nil {
		return fmt.Errorf("failed to kill session '%s': %w", replaced, err)
	}
	return nil
}
