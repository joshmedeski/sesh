package startup

import (
	"strings"

	"github.com/joshmedeski/sesh/v2/model"
)

func configWildcardStartupStrategy(s *RealStartup, session model.SeshSession) (string, error) {
	wc, found := s.lister.FindConfigWildcard(session.Path)
	if !found {
		return "", nil
	}

	if wc.DisableStartCommand {
		return "", nil
	}

	if wc.StartupCommand != "" {
		return strings.ReplaceAll(wc.StartupCommand, "{}", session.Path), nil
	}

	return "", nil
}
