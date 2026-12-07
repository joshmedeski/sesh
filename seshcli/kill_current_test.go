package seshcli

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joshmedeski/sesh/v2/mux"
	"github.com/joshmedeski/sesh/v2/tmux"
)

func killCurrentCmd(t *testing.T, args ...string) *cobra.Command {
	cmd := &cobra.Command{}
	addKillCurrentFlag(cmd)
	cmd.Flags().Bool("background", false, "")
	require.NoError(t, cmd.Flags().Parse(args))
	return cmd
}

func TestSessionToKill(t *testing.T) {
	t.Run("returns nothing without the flag", func(t *testing.T) {
		name, err := sessionToKill(killCurrentCmd(t), tmux.NewMockTmux(t))

		require.NoError(t, err)
		assert.Empty(t, name)
	})

	t.Run("returns the current session", func(t *testing.T) {
		mTmux := tmux.NewMockTmux(t)
		mTmux.EXPECT().IsAttached().Return(true)
		mTmux.EXPECT().GetCurrentSession().Return("Code\n", nil)

		name, err := sessionToKill(killCurrentCmd(t, "-k"), mTmux)

		require.NoError(t, err)
		assert.Equal(t, "Code", name)
	})

	t.Run("rejects --background", func(t *testing.T) {
		_, err := sessionToKill(killCurrentCmd(t, "-k", "--background"), tmux.NewMockTmux(t))

		require.ErrorContains(t, err, "--background")
	})

	t.Run("connects without killing outside a session", func(t *testing.T) {
		mTmux := tmux.NewMockTmux(t)
		mTmux.EXPECT().IsAttached().Return(false)

		name, err := sessionToKill(killCurrentCmd(t, "-k"), mTmux)

		require.NoError(t, err)
		assert.Empty(t, name)
	})

	t.Run("errors on a mux that can't kill sessions", func(t *testing.T) {
		m := mux.NewMockMux(t)
		m.EXPECT().IsAttached().Return(true)
		m.EXPECT().Name().Return("herdr")

		_, err := sessionToKill(killCurrentCmd(t, "-k"), m)

		require.ErrorContains(t, err, "not supported on herdr")
	})
}
