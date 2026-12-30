package lister

import (
	"testing"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/mux"
	"github.com/stretchr/testify/assert"
)

type targetedMux struct {
	*mux.MockMux
	targets []string
}

func (m *targetedMux) ListSessionsFor(target string) ([]*model.MuxSession, error) {
	m.targets = append(m.targets, target)
	return []*model.MuxSession{{Name: "proj"}, {Name: "app — fix login"}}, nil
}

func TestFindMuxSessionListsOnlyTheTargetsHost(t *testing.T) {
	m := &targetedMux{MockMux: mux.NewMockMux(t)}
	l := &RealLister{mux: m}

	session, found := l.FindMuxSession("proj")
	_, foundByBase := l.FindMuxSessionByBase("app")

	assert.True(t, found)
	assert.Equal(t, "proj", session.Name)
	assert.True(t, foundByBase)
	assert.Equal(t, []string{"proj", "app"}, m.targets)
}
