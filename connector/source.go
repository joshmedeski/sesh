package connector

import (
	"fmt"
	"strings"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/shell"
)

func sourceStrategy(c *RealConnector, name string) (model.Connection, error) {
	session, exists := c.lister.FindSourceSession(name)
	if !exists {
		return model.Connection{Found: false}, nil
	}
	return model.Connection{
		Found:       true,
		Session:     session,
		New:         true,
		AddToZoxide: false,
	}, nil
}

func (c *RealConnector) source(name model.Src) (model.SourceConfig, bool) {
	for _, src := range c.sources {
		if src.Name == string(name) {
			return src, true
		}
	}
	return model.SourceConfig{}, false
}

func connectToSource(c *RealConnector, connection model.Connection, opts model.ConnectOpts) (string, error) {
	src, ok := c.source(connection.Session.Src)
	if !ok {
		return "", fmt.Errorf("unknown source %q", connection.Session.Src)
	}
	if src.ConnectCommand == "" {
		connection.Session = c.sourceSession(src, connection.Session)
		return connectToMux(c, connection, opts)
	}
	name, err := c.runConnectCommand(src, connection.Session.Name)
	if err != nil {
		return "", err
	}
	if opts.Background {
		return name, nil
	}
	return c.focusSession(name, opts.Switch, "")
}

func (c *RealConnector) runConnectCommand(src model.SourceConfig, name string) (string, error) {
	out, err := c.shell.ShellCmd(src.ConnectCommand, map[string]string{"{}": name})
	if err != nil {
		return "", fmt.Errorf("source %s: connect_command for %q failed: %w", src.Name, name, err)
	}
	printed := lastLine(out)
	printedOther := printed != "" && printed != name
	if printedOther {
		if _, exists := c.lister.FindMuxSession(printed); exists {
			return printed, nil
		}
	}
	if _, exists := c.lister.FindMuxSession(name); exists {
		return name, nil
	}
	if printedOther {
		return "", fmt.Errorf("source %s: connect_command did not create session %q or %q", src.Name, printed, name)
	}
	return "", fmt.Errorf("source %s: connect_command did not create session %q", src.Name, name)
}

func lastLine(out string) string {
	out = strings.TrimSpace(out)
	return strings.TrimSpace(out[strings.LastIndex(out, "\n")+1:])
}

func (c *RealConnector) sourceSession(src model.SourceConfig, session model.SeshSession) model.SeshSession {
	if session.Path == "" {
		if home, err := c.home.ExpandPath("~"); err == nil {
			session.Path = home
		}
	}
	if src.StartupCommand != "" {
		session.StartupCommand = strings.ReplaceAll(src.StartupCommand, "{}", shell.Quote(session.Name))
	}
	return session
}
