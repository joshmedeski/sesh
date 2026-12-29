package worktree

import (
	"testing"

	"github.com/joshmedeski/sesh/v2/browser"
	"github.com/joshmedeski/sesh/v2/cache"
	"github.com/joshmedeski/sesh/v2/clipboard"
	"github.com/joshmedeski/sesh/v2/connector"
	"github.com/joshmedeski/sesh/v2/forge"
	"github.com/joshmedeski/sesh/v2/git"
	"github.com/joshmedeski/sesh/v2/home"
	"github.com/joshmedeski/sesh/v2/jj"
	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/oswrap"
	"github.com/joshmedeski/sesh/v2/pathwrap"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testPrIssueCache(t *testing.T) *cache.Namespace[int] {
	t.Helper()
	return cache.NewNamespaceInDir[int](t.TempDir(), PrIssueCacheName, PrIssueCacheVersion, PrIssueCacheTTL)
}

func newExistingWorktreeFixture(t *testing.T) (Worktree, *forge.MockForge, *connector.MockConnector) {
	t.Helper()
	p := pathwrap.NewPath()
	mForge := forge.NewMockForge(t)
	mConn := connector.NewMockConnector(t)
	mOs := oswrap.NewMockOs(t)
	mOs.EXPECT().UserHomeDir().Return(p.FromSlash("/home/me"), nil).Maybe()
	mOs.EXPECT().ExpandEnv("/repo").Return("/repo").Maybe()
	mOs.EXPECT().Stat(p.FromSlash("/repo/w/2345")).Return(nil, nil)
	mForge.EXPECT().WorktreeName(2345, false).Return("2345")

	cfg := nuConfig()
	cfg.WorktreeConfigs[0].Fetch = nil
	w := NewWorktree(cfg, git.NewMockGit(t), jj.NewMockJj(t), forgeResolver(mForge), mConn, browser.NewMockBrowser(t),
		clipboard.NewMockClipboard(t), home.NewHome(mOs), mOs, p, testIssueCache(t), testPrIssueCache(t))
	return w, mForge, mConn
}

func TestConnectExistingIssueURLSkipsTheNetwork(t *testing.T) {
	w, _, mConn := newExistingWorktreeFixture(t)
	mConn.EXPECT().
		Connect(pathwrap.NewPath().FromSlash("/repo/w/2345"), model.ConnectOpts{Switch: true, Command: "nu_setup"}).
		Return("switched", nil)

	got, err := w.Connect(model.WorktreeConnectOpts{Ref: "https://github.com/nutiliti/nutiliti/issues/2345", Switch: true})
	require.NoError(t, err)
	assert.Equal(t, "switched", got)
}

func TestConnectReusesThePullRequestLookupFromStatus(t *testing.T) {
	const prURL = "https://github.com/nutiliti/nutiliti/pull/678"
	target := pathwrap.NewPath().FromSlash("/repo/w/2345")
	w, mForge, mConn := newExistingWorktreeFixture(t)
	mForge.EXPECT().PrView("github.com", "nutiliti/nutiliti", 678).
		Return(forge.PullRequest{Author: "me", ClosingIssues: []int{2345}}, true, nil).Once()
	mForge.EXPECT().CurrentUser("github.com").Return("me", nil).Once()
	mConn.EXPECT().Resolve(target).Return(model.Connection{Found: true, New: true}, nil)
	mConn.EXPECT().Connect(target, model.ConnectOpts{Switch: true, Command: "nu_setup"}).Return("", nil)

	_, err := w.Status(prURL)
	require.NoError(t, err)
	_, err = w.Connect(model.WorktreeConnectOpts{Ref: prURL, Switch: true})
	require.NoError(t, err)
}

func TestRememberPrIssueForgetsAPullRequestWithoutAnIssue(t *testing.T) {
	w := &RealWorktree{prIssues: testPrIssueCache(t)}
	cfg := nuConfig().WorktreeConfigs[0]
	opts := model.WorktreeConnectOpts{Number: 678, Pr: true}

	w.rememberPrIssue("github.com", cfg.Repo, 678, 2345)
	issue, ok := w.knownIssue(cfg, opts)
	assert.True(t, ok)
	assert.Equal(t, 2345, issue)

	w.rememberPrIssue("github.com", cfg.Repo, 678, 0)
	_, ok = w.knownIssue(cfg, opts)
	assert.False(t, ok)
}
