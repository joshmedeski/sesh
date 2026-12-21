package startup

import (
	"strings"

	"github.com/joshmedeski/sesh/v2/model"
)

func defaultConfigStrategy(s *RealStartup, session model.SeshSession) (string, error) {
	if session.DisableStartupCommand {
		return "", nil
	}

	defaultConfig := s.config.DefaultSessionConfig
	if defaultConfig.StartupCommand != "" {
		return strings.ReplaceAll(defaultConfig.StartupCommand, "{}", session.Path), nil
	}

	return "", nil
}
