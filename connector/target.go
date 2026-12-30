package connector

import (
	"cmp"
	"fmt"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/mux"
)

func targetStrategy(c *RealConnector, name string) (model.Connection, error) {
	focuser, ok := c.mux.(mux.TargetFocuser)
	if !ok {
		return model.Connection{Found: false}, nil
	}
	target, found, err := focuser.ResolveTarget(name)
	if err != nil || !found {
		return model.Connection{Found: false}, err
	}
	return model.Connection{
		Found:   true,
		Session: model.SeshSession{Src: "target", Name: target.Session},
		Target:  target,
	}, nil
}

func connectToTarget(c *RealConnector, connection model.Connection, opts model.ConnectOpts) (string, error) {
	target := connection.Target
	if opts.Background {
		return target.Session, nil
	}
	focuser, ok := c.mux.(mux.TargetFocuser)
	if !ok {
		return "", fmt.Errorf("connecting to a window or pane is not supported on %s", c.mux.Name())
	}
	if err := focuser.FocusTarget(target); err != nil {
		return "", fmt.Errorf("failed to focus the window or pane: %w", err)
	}
	return c.focusSession(cmp.Or(target.SessionID, target.Session), opts.Switch, "")
}
