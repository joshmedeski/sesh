package seshcli

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/joshmedeski/sesh/v2/browser"
	"github.com/joshmedeski/sesh/v2/tmux"
	"github.com/joshmedeski/sesh/v2/worktree"
)

func TestBrowseWorktreeAsksTheActiveMultiplexer(t *testing.T) {
	const url = "https://github.com/joshmedeski/sesh/issues/456"
	newDeps := func(t *testing.T) (*Deps, *browser.MockBrowser) {
		pane, wt, b := tmux.NewMockTmux(t), worktree.NewMockWorktree(t), browser.NewMockBrowser(t)
		pane.EXPECT().FocusedSessionPath().Return("/w/456", nil)
		wt.EXPECT().BrowseURL("/w/456", false).Return(url, nil)
		return &Deps{Pane: pane, Worktree: wt, Browser: b}, b
	}

	t.Run("opens the URL", func(t *testing.T) {
		deps, b := newDeps(t)
		b.EXPECT().Open(url).Return(nil)
		assert.NoError(t, browseWorktree(&bytes.Buffer{}, deps, false, false))
	})

	t.Run("prints the URL instead", func(t *testing.T) {
		deps, _ := newDeps(t)
		var out bytes.Buffer
		assert.NoError(t, browseWorktree(&out, deps, false, true))
		assert.Equal(t, url+"\n", out.String())
	})
}
