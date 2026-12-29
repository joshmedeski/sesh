package connector

import (
	"testing"

	"github.com/joshmedeski/sesh/v2/lister"
	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/mux"
	"github.com/joshmedeski/sesh/v2/zoxide"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOnOpenReceivesTheSessionDirectory(t *testing.T) {
	m := mux.NewMockMux(t)
	mLister := lister.NewMockLister(t)
	mLister.EXPECT().FindMuxSession("app").Return(model.SeshSession{Src: "running", Name: "app", Path: "/code/app"}, true)
	mZoxide := zoxide.NewMockZoxide(t)
	mZoxide.EXPECT().Add("/code/app").Return(nil)
	var opened []string
	m.EXPECT().IsAttached().Return(true).Maybe()
	m.EXPECT().SwitchOrAttach("app", model.ConnectOpts{}).RunAndReturn(func(string, model.ConnectOpts) (string, error) {
		assert.Equal(t, []string{"/code/app"}, opened)
		return "", nil
	})
	c := NewConnector(
		model.Config{}, nil, nil, mLister, nil, nil, m, mZoxide, nil, nil, nil,
		OnOpen(func(path string) { opened = append(opened, path) }),
	)

	_, err := c.Connect("app", model.ConnectOpts{})

	require.NoError(t, err)
	assert.Equal(t, []string{"/code/app"}, opened)
}
