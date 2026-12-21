package connector

import (
	"testing"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/mux"
	"github.com/joshmedeski/sesh/v2/tmux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKillReplaced(t *testing.T) {
	t.Run("kills the session that was left", func(t *testing.T) {
		mTmux := tmux.NewMockTmux(t)
		mTmux.EXPECT().KillSession("Code").Return("", nil)
		c := NewConnector(model.Config{}, nil, nil, nil, nil, nil, mTmux, nil, nil, nil, nil).(*RealConnector)

		require.NoError(t, c.killReplaced("Code", "new-project"))
	})

	t.Run("keeps the session when switching to itself", func(t *testing.T) {
		mTmux := tmux.NewMockTmux(t)
		c := NewConnector(model.Config{}, nil, nil, nil, nil, nil, mTmux, nil, nil, nil, nil).(*RealConnector)

		require.NoError(t, c.killReplaced("sesh", "sesh"))
	})

	t.Run("does nothing without a session to kill", func(t *testing.T) {
		mTmux := tmux.NewMockTmux(t)
		c := NewConnector(model.Config{}, nil, nil, nil, nil, nil, mTmux, nil, nil, nil, nil).(*RealConnector)

		require.NoError(t, c.killReplaced("", "sesh"))
	})

	t.Run("reports a failed kill", func(t *testing.T) {
		mTmux := tmux.NewMockTmux(t)
		mTmux.EXPECT().KillSession("Code").Return("", assert.AnError)
		c := NewConnector(model.Config{}, nil, nil, nil, nil, nil, mTmux, nil, nil, nil, nil).(*RealConnector)

		err := c.killReplaced("Code", "new-project")

		require.ErrorIs(t, err, assert.AnError)
		assert.Contains(t, err.Error(), "Code")
	})

	t.Run("errors on a mux that can't kill sessions", func(t *testing.T) {
		m := mux.NewMockMux(t)
		m.EXPECT().Name().Return("herdr")
		c := NewConnector(model.Config{}, nil, nil, nil, nil, nil, m, nil, nil, nil, nil).(*RealConnector)

		require.ErrorContains(t, c.killReplaced("Code", "new-project"), "herdr")
	})
}

func TestConnectWindowKillsReplacedSession(t *testing.T) {
	c, mTmux, mLister, mDir, mHome := windowConnector(t)
	attachedTo(mLister, "134", "/w/134")
	notADirectory(mHome, mDir, "claude")
	mTmux.EXPECT().NewWindowInSession(model.MuxWindowOpts{
		Name: "claude", StartDir: "/w/134", TargetSession: "134", Command: "claude",
	}).Return("134:2", nil)
	mTmux.EXPECT().SwitchOrAttach("134", model.ConnectOpts{}).Return("", nil)
	mTmux.EXPECT().KillSession("Code").Return("", nil)

	target, err := c.ConnectWindow(model.WindowConnectOpts{
		Name: "claude", New: true, Command: "claude", KillSession: "Code",
	})

	require.NoError(t, err)
	assert.Equal(t, "134:2", target)
}

func TestConnectWindowInBackgroundKeepsCurrentSession(t *testing.T) {
	c, mTmux, mLister, mDir, mHome := windowConnector(t)
	attachedTo(mLister, "134", "/w/134")
	notADirectory(mHome, mDir, "claude")
	mTmux.EXPECT().NewWindowInSession(model.MuxWindowOpts{
		Name: "claude", StartDir: "/w/134", TargetSession: "134", Command: "claude", Background: true,
	}).Return("134:2", nil)

	_, err := c.ConnectWindow(model.WindowConnectOpts{
		Name: "claude", New: true, Command: "claude", Background: true, KillSession: "Code",
	})

	require.NoError(t, err)
}
