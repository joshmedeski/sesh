package seshcli

import (
	"testing"

	"github.com/joshmedeski/sesh/v2/mux"
	"github.com/joshmedeski/sesh/v2/tmux"
	"github.com/stretchr/testify/assert"
)

func TestKillSession(t *testing.T) {
	t.Run("kills through a backend that supports it", func(t *testing.T) {
		m := new(tmux.MockTmux)
		m.On("KillSession", "dotfiles").Return("", nil)

		err := killSession(m, "dotfiles")

		assert.NoError(t, err)
		m.AssertExpectations(t)
	})

	t.Run("errors on a backend that can't kill", func(t *testing.T) {
		m := new(mux.MockMux)
		m.On("Name").Return("example")

		err := killSession(m, "dotfiles")

		assert.EqualError(t, err, "killing sessions is not supported on example")
	})
}
