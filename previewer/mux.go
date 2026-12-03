package previewer

import (
	"github.com/joshmedeski/sesh/v2/lister"
	"github.com/joshmedeski/sesh/v2/mux"
)

type MuxPreviewStrategy struct {
	lister lister.Lister
	mux    mux.Mux
}

func NewMuxStrategy(lister lister.Lister, m mux.Mux) *MuxPreviewStrategy {
	return &MuxPreviewStrategy{lister: lister, mux: m}
}

func (s *MuxPreviewStrategy) Execute(name string) (string, error) {
	session, sessionExists := s.lister.FindMuxSession(name)

	if sessionExists {
		output, err := s.mux.CapturePane(session.Name)
		if err != nil {
			return "", err
		}

		return output, nil
	}

	return "", nil
}
