package previewer

import (
	"github.com/joshmedeski/sesh/v2/lister"
	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/shell"
)

type SourcePreviewStrategy struct {
	lister          lister.Lister
	shell           shell.Shell
	previewCommands map[string]string
}

func NewSourceStrategy(lister lister.Lister, shell shell.Shell, sources []model.SourceConfig) *SourcePreviewStrategy {
	previewCommands := map[string]string{}
	for _, src := range sources {
		if src.PreviewCommand != "" {
			previewCommands[src.Name] = src.PreviewCommand
		}
	}
	return &SourcePreviewStrategy{lister: lister, shell: shell, previewCommands: previewCommands}
}

func (s *SourcePreviewStrategy) Execute(name string) (string, error) {
	if len(s.previewCommands) == 0 {
		return "", nil
	}
	session, exists := s.lister.FindSourceSession(name)
	if !exists {
		return "", nil
	}
	cmd, ok := s.previewCommands[session.Src]
	if !ok {
		return "", nil
	}
	return s.shell.ShellCmd(cmd, map[string]string{"{}": session.Name})
}
