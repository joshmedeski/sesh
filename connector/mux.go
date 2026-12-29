package connector

import (
	"errors"
	"fmt"
	"log/slog"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/mux"
)

func muxStrategy(c *RealConnector, name string) (model.Connection, error) {
	session, exists := c.lister.FindMuxSession(name)
	if !exists {
		return model.Connection{Found: false}, nil
	}
	return model.Connection{
		Found:       true,
		Session:     session,
		New:         false,
		AddToZoxide: true,
	}, nil
}

func (c *RealConnector) runningSession(name string, path string) (model.SeshSession, bool) {
	if session, ok := c.lister.FindMuxSessionByBase(name); ok {
		return session, true
	}
	return c.lister.FindMuxSessionByPath(path)
}

func startupErrorMessage(err error) string {
	return "sesh: " + err.Error()
}

func (c *RealConnector) showStartupError(err error) {
	c.displayMessage(startupErrorMessage(err))
}

func (c *RealConnector) displayMessage(message string) {
	if m, ok := c.mux.(mux.Messenger); ok {
		_, _ = m.DisplayMessage(message)
	}
}

func connectToMux(c *RealConnector, connection model.Connection, opts model.ConnectOpts) (string, error) {
	var startupErr error
	if connection.New {
		// Everything below assumes the session now exists, so a failure here
		// makes the rest meaningless — and it is how "tmux isn't on the PATH"
		// first shows up when sesh is launched from a GUI app.
		if _, err := c.mux.NewSession(connection.Session.Name, connection.Session.Path); err != nil {
			return "", fmt.Errorf("failed to create %s session %q: %w", c.mux.Name(), connection.Session.Name, err)
		}
		if opts.Command != "" {
			_, _ = c.mux.SendKeys(connection.Session.Name+":", opts.Command)
		} else {
			_, startupErr = c.startup.Exec(connection.Session)
		}
	}

	if opts.Background {
		if startupErr != nil {
			return connection.Session.Name, fmt.Errorf("session %s startup failed: %w", connection.Session.Name, startupErr)
		}
		return connection.Session.Name, nil
	}
	if startupErr == nil {
		return c.focusSession(connection.Session.Name, opts.Switch, "")
	}
	message, err := c.focusSession(connection.Session.Name, opts.Switch, startupErrorMessage(startupErr))
	if err != nil {
		return message, errors.Join(err, startupErr)
	}
	return message, fmt.Errorf("session %s startup failed: %w", connection.Session.Name, startupErr)
}

func (c *RealConnector) connectDetached(sessionName string) (string, error) {
	// Without per-client addressing there is nothing to pick between: switch
	// whatever the multiplexer considers current and bring the terminal forward.
	switcher, ok := c.mux.(mux.ClientSwitcher)
	if !ok {
		_, err := c.mux.SwitchClient(sessionName)
		_, _ = c.focuser.Activate(c.config.Terminal)
		if err != nil {
			return "", fmt.Errorf("failed to switch to session '%s': %w", sessionName, err)
		}
		return fmt.Sprintf("switching to session: %s", sessionName), nil
	}

	// Reaching tmux is checked separately from picking a client, because the two
	// failures need opposite handling and look identical from ResolveClient. A
	// GUI launcher (Leader Key, Raycast, an osascript binding) runs sesh with a
	// bare PATH that Homebrew isn't on, so every tmux call fails while
	// Activate's osascript still works — sesh brings the terminal forward and
	// silently changes nothing, which is indistinguishable from success.
	clients, err := switcher.ListClients()
	if err != nil {
		return "", fmt.Errorf("couldn't reach %s to switch to '%s': %w", c.mux.Name(), sessionName, err)
	}

	// Nothing attached, so there is no client to move. Bringing the terminal
	// forward is still the useful thing to do: the user lands where they can
	// attach.
	if len(clients) == 0 {
		_, _ = c.focuser.Activate(c.config.Terminal)
		return fmt.Sprintf("connected to %s session: %s", c.mux.Name(), sessionName), nil
	}

	client := switcher.ResolveClient()
	if client != "" {
		_, err = switcher.SwitchClientTarget(client, sessionName)
	} else {
		_, err = c.mux.SwitchClient(sessionName)
	}

	// Worth focusing either way: on failure the user at least lands on the tmux
	// they need to sort out.
	_, _ = c.focuser.Activate(c.config.Terminal)

	if err != nil {
		slog.Error("failed to switch client", "client", client, "session", sessionName, "error", err)
		return "", fmt.Errorf("failed to switch to %s session '%s': %w", c.mux.Name(), sessionName, err)
	}
	return fmt.Sprintf("switching to %s session: %s", c.mux.Name(), sessionName), nil
}
