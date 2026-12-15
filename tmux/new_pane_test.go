package tmux

import (
	"testing"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/shell"
	"github.com/stretchr/testify/assert"
)

func TestNewPaneInWindow(t *testing.T) {
	t.Run("splits the window detached in the start directory", func(t *testing.T) {
		mockShell := shell.NewMockShell(t)
		tmux := &RealTmux{shell: mockShell, bin: "tmux"}
		mockShell.EXPECT().
			Cmd("tmux", "split-window", "-d", "-P", "-F", "#{pane_id}", "-t", "app:dev", "-c", "/repo/app").
			Return("%5\n", nil)

		paneID, err := tmux.NewPaneInWindow(model.MuxPaneOpts{TargetWindow: "app:dev", StartDir: "/repo/app"})

		assert.NoError(t, err)
		assert.Equal(t, "%5", paneID)
	})

	t.Run("targets the session when the window has no index", func(t *testing.T) {
		mockShell := shell.NewMockShell(t)
		tmux := &RealTmux{shell: mockShell, bin: "tmux"}
		mockShell.EXPECT().
			Cmd("tmux", "split-window", "-d", "-P", "-F", "#{pane_id}", "-t", "app:").
			Return("%6", nil)

		paneID, err := tmux.NewPaneInWindow(model.MuxPaneOpts{TargetWindow: "app"})

		assert.NoError(t, err)
		assert.Equal(t, "%6", paneID)
	})

	t.Run("splits the target pane", func(t *testing.T) {
		mockShell := shell.NewMockShell(t)
		tmux := &RealTmux{shell: mockShell, bin: "tmux"}
		mockShell.EXPECT().
			Cmd("tmux", "split-window", "-d", "-P", "-F", "#{pane_id}", "-t", "%5").
			Return("%7", nil)

		paneID, err := tmux.NewPaneInWindow(model.MuxPaneOpts{TargetWindow: "app:1", TargetPane: "%5"})

		assert.NoError(t, err)
		assert.Equal(t, "%7", paneID)
	})
}

func TestSplitPane(t *testing.T) {
	mockShell := shell.NewMockShell(t)
	tmux := &RealTmux{shell: mockShell, bin: "tmux"}
	mockShell.EXPECT().Cmd("tmux", "split-window", "-P", "-F", "#{pane_id}", "-c", "/repo/app", "just test").Return("%7\n", nil)

	paneID, err := tmux.SplitPane(model.MuxPaneOpts{TargetWindow: "app", StartDir: "/repo/app", Command: "just test"})

	assert.NoError(t, err)
	assert.Equal(t, "%7", paneID)
}
