package seshcli

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/nativehost"
	"github.com/joshmedeski/sesh/v2/worktree"
)

func TestConnectFromBrowserSwitchesToTheURL(t *testing.T) {
	url := "https://github.com/joshmedeski/sesh/issues/456"
	wt := worktree.NewMockWorktree(t)
	wt.EXPECT().Connect(model.WorktreeConnectOpts{Ref: url, Switch: true}).Return("switched", nil)

	res, err := connectFromBrowser(wt, nativehost.Request{URL: url})
	require.NoError(t, err)
	assert.Equal(t, "switched", res.Message)
}

func TestStatusForBrowser(t *testing.T) {
	url := "https://github.com/joshmedeski/sesh/issues/456"
	status := model.WorktreeStatus{State: model.WorktreeMissing, Repo: "joshmedeski/sesh"}
	wt := worktree.NewMockWorktree(t)
	wt.EXPECT().Status(url).Return(status, nil).Once()

	res, err := statusForBrowser(wt, nativehost.Request{URL: url})
	require.NoError(t, err)
	assert.Equal(t, &status, res.Worktree)

	wt.EXPECT().Status(url).Return(model.WorktreeStatus{}, assert.AnError)
	_, err = statusForBrowser(wt, nativehost.Request{URL: url})
	assert.ErrorIs(t, err, assert.AnError)
}

func TestConnectFromBrowserNeedsAURL(t *testing.T) {
	_, err := connectFromBrowser(worktree.NewMockWorktree(t), nativehost.Request{})
	assert.Error(t, err)
}

func TestTakeStdioLeavesNothingOnTheProtocolPipes(t *testing.T) {
	stdin, stdout := os.Stdin, os.Stdout
	t.Cleanup(func() { os.Stdin, os.Stdout = stdin, stdout })

	in, out, err := takeStdio()
	require.NoError(t, err)
	assert.Same(t, stdin, in)
	assert.Same(t, stdout, out)
	assert.Same(t, os.Stderr, os.Stdout)
	n, _ := os.Stdin.Read(make([]byte, 1))
	assert.Zero(t, n)
}

func TestMultiplexerNote(t *testing.T) {
	assert.Contains(t, multiplexerNote(model.Config{}, "rex"), `multiplexer = "rex"`)
	assert.Contains(t, multiplexerNote(model.Config{Multiplexer: "auto"}, "herdr"), "herdr")
	assert.Empty(t, multiplexerNote(model.Config{Multiplexer: "rex"}, "rex"))
	assert.Empty(t, multiplexerNote(model.Config{}, "tmux"))
}
