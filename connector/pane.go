package connector

import (
	"fmt"
	"strings"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/mux"
)

func isTmuxPaneFormat(name string) bool {
	return strings.Contains(name, "/") && !strings.HasPrefix(name, "/")
}

func paneStrategy(c *RealConnector, name string) (model.Connection, error) {
	if !c.mux.IsAttached() || !isTmuxPaneFormat(name) {
		return model.Connection{Found: false}, nil
	}

	sessions, err := c.lister.ListPanes()
	if err != nil {
		return model.Connection{Found: false}, nil
	}

	for _, key := range sessions.OrderedIndex {
		session := sessions.Directory[key]
		if session.Name == name {
			return model.Connection{
				Found:       true,
				Session:     session,
				New:         false,
				AddToZoxide: false,
			}, nil
		}
	}

	return model.Connection{Found: false}, nil
}

func connectToPane(c *RealConnector, connection model.Connection, _ model.ConnectOpts) (string, error) {
	navigator, ok := c.mux.(mux.PaneNavigator)
	if !ok {
		return "", fmt.Errorf("cannot connect to pane %q: the multiplexer does not support pane navigation", connection.Session.Name)
	}
	panes, err := navigator.ListPanes()
	if err != nil {
		return "", err
	}

	sessions, err := c.lister.ListPanes()
	if err != nil {
		return "", err
	}

	var targetPaneKey string
	for _, key := range sessions.OrderedIndex {
		if sessions.Directory[key].Name == connection.Session.Name {
			targetPaneKey = key
			break
		}
	}

	for _, pane := range panes {
		paneKey := fmt.Sprintf("pane:%s/%s", pane.WindowName, pane.PaneID)
		if paneKey == targetPaneKey {
			return navigator.SelectPane(pane.WindowIndex, pane.PaneIndex)
		}
	}

	return "", fmt.Errorf("pane not found: %s", connection.Session.Name)
}
