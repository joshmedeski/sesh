package startup

import (
	"strings"

	"github.com/joshmedeski/sesh/v2/model"
)

func configStrategy(s *RealStartup, session model.SeshSession) (string, error) {
	config, exists := s.lister.FindConfigSession(session.Name)

	if exists && config.Tmuxinator != "" {
		return config.Tmuxinator, nil
	}

	if exists && config.StartupCommand != "" {
		return strings.ReplaceAll(config.StartupCommand, "{}", session.Path), nil
	}
	return "", nil
}

func sourceStrategy(_ *RealStartup, session model.SeshSession) (string, error) {
	if session.Src == "config" {
		return "", nil
	}
	return session.StartupCommand, nil
}
