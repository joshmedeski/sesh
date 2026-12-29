package connector

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joshmedeski/sesh/v2/focuser"
	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/mux"
)

type targetMux struct {
	*mux.MockMux
	focuser *mux.MockTargetFocuser
}

func (m targetMux) ResolveTarget(target string) (model.MuxTarget, bool, error) {
	return m.focuser.ResolveTarget(target)
}

func (m targetMux) FocusTarget(target model.MuxTarget) error {
	return m.focuser.FocusTarget(target)
}

func newTargetConnector(t *testing.T) (*RealConnector, targetMux, *focuser.MockFocuser) {
	m := targetMux{mux.NewMockMux(t), mux.NewMockTargetFocuser(t)}
	f := focuser.NewMockFocuser(t)
	return &RealConnector{config: model.Config{Terminal: "wezterm"}, mux: m, focuser: f}, m, f
}

var paneTarget = model.MuxTarget{Session: "sesh", SessionID: "wK", Window: "wK:t1", Pane: "wK:p1"}

func TestTargetStrategy(t *testing.T) {
	t.Run("finds a target", func(t *testing.T) {
		c, m, _ := newTargetConnector(t)
		m.focuser.EXPECT().ResolveTarget("wK:p1").Return(paneTarget, true, nil)

		connection, err := targetStrategy(c, "wK:p1")

		require.NoError(t, err)
		assert.Equal(t, model.Connection{
			Found: true, Session: model.SeshSession{Src: "target", Name: "sesh"}, Target: paneTarget,
		}, connection)
	})

	t.Run("fails for a missing target so nothing gets created", func(t *testing.T) {
		c, m, _ := newTargetConnector(t)
		m.focuser.EXPECT().ResolveTarget("wK:p9").Return(model.MuxTarget{}, false, errors.New("not found"))

		_, err := targetStrategy(c, "wK:p9")

		require.Error(t, err)
	})

	t.Run("skips a multiplexer without targets", func(t *testing.T) {
		connection, err := targetStrategy(&RealConnector{mux: mux.NewMockMux(t)}, "%63")

		require.NoError(t, err)
		assert.False(t, connection.Found)
	})
}

func TestConnectToTarget(t *testing.T) {
	connection := model.Connection{Session: model.SeshSession{Src: "target", Name: "sesh"}, Target: paneTarget}

	t.Run("focuses the pane, then shows its session by ID", func(t *testing.T) {
		c, m, _ := newTargetConnector(t)
		m.focuser.EXPECT().FocusTarget(paneTarget).Return(nil)
		m.MockMux.EXPECT().SwitchOrAttach("wK", model.ConnectOpts{}).Return("switching", nil)

		_, err := connectToTarget(c, connection, model.ConnectOpts{})

		require.NoError(t, err)
	})

	t.Run("brings the terminal forward with --switch from outside", func(t *testing.T) {
		c, m, f := newTargetConnector(t)
		m.focuser.EXPECT().FocusTarget(paneTarget).Return(nil)
		m.MockMux.EXPECT().IsAttached().Return(false)
		m.MockMux.EXPECT().SwitchClient("wK").Return("", nil)
		f.EXPECT().Activate("wezterm").Return(true, nil)

		_, err := connectToTarget(c, connection, model.ConnectOpts{Switch: true})

		require.NoError(t, err)
	})

	t.Run("stays put with --background", func(t *testing.T) {
		c, _, _ := newTargetConnector(t)

		out, err := connectToTarget(c, connection, model.ConnectOpts{Background: true})

		require.NoError(t, err)
		assert.Equal(t, "sesh", out)
	})
}
