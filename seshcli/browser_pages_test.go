package seshcli

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joshmedeski/sesh/v2/connector"
	"github.com/joshmedeski/sesh/v2/home"
	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/nativehost"
	"github.com/joshmedeski/sesh/v2/oswrap"
	"github.com/joshmedeski/sesh/v2/pathwrap"
	"github.com/joshmedeski/sesh/v2/worktree"
)

const (
	seshIssueURL = "https://github.com/joshmedeski/sesh/issues/456"
	seshRepoURL  = "https://github.com/joshmedeski/sesh/tree/main/repo"
)

type fakeRepos map[string]string

func (f fakeRepos) At(string) (model.Checkout, bool) { return model.Checkout{}, false }

func (f fakeRepos) Find(repo model.Repo) (model.Checkout, bool) {
	dir, ok := f[repo.Name]
	return model.Checkout{Repo: repo, Path: dir}, ok
}

func newPagesFixture(t *testing.T, sessions ...string) (browserPages, *worktree.MockWorktree, *connector.MockConnector, string) {
	t.Helper()
	dir := t.TempDir()
	wt, conn := worktree.NewMockWorktree(t), connector.NewMockConnector(t)
	pages := browserPages{
		worktree: wt, repos: fakeRepos{"joshmedeski/sesh": dir}, connector: conn,
		home: home.NewHome(oswrap.NewOs()), path: pathwrap.NewPath(),
	}
	for _, name := range sessions {
		pages.sessions = append(pages.sessions, model.SessionConfig{Name: name, Path: dir})
	}
	return pages, wt, conn, dir
}

func idle(name string) model.Connection {
	return model.Connection{Found: true, New: true, Session: model.SeshSession{Name: name}}
}

func running(name string) model.Connection {
	return model.Connection{Found: true, Session: model.SeshSession{Name: name}}
}

func TestBrowserIssuePageOpensItsWorktree(t *testing.T) {
	pages, wt, _, _ := newPagesFixture(t)
	wt.EXPECT().Connect(model.WorktreeConnectOpts{Ref: seshIssueURL, Switch: true}).Return("switched", nil)
	want := model.WorktreeStatus{State: model.WorktreeMissing, Repo: "joshmedeski/sesh"}
	wt.EXPECT().Status(seshIssueURL).Return(want, nil)

	res, err := pages.connect(nativehost.Request{URL: seshIssueURL})
	require.NoError(t, err)
	assert.Equal(t, "switched", res.Message)
	res, err = pages.status(nativehost.Request{URL: seshIssueURL})
	require.NoError(t, err)
	assert.Equal(t, &want, res.Worktree)
}

func TestBrowserIssuePageReportsWorktreeErrors(t *testing.T) {
	pages, wt, _, _ := newPagesFixture(t)
	wt.EXPECT().Connect(model.WorktreeConnectOpts{Ref: seshIssueURL, Switch: true}).Return("", assert.AnError)
	wt.EXPECT().Status(seshIssueURL).Return(model.WorktreeStatus{}, assert.AnError)

	_, err := pages.connect(nativehost.Request{URL: seshIssueURL})
	assert.ErrorIs(t, err, assert.AnError)
	_, err = pages.status(nativehost.Request{URL: seshIssueURL})
	assert.ErrorIs(t, err, assert.AnError)
}

func TestBrowserIssuePageWithoutAWorktreeBlockOpensTheRepo(t *testing.T) {
	pages, wt, conn, dir := newPagesFixture(t)
	wt.EXPECT().Connect(model.WorktreeConnectOpts{Ref: seshIssueURL, Switch: true}).
		Return("", worktree.UnconfiguredRepoError("joshmedeski/sesh"))
	wt.EXPECT().Status(seshIssueURL).Return(model.WorktreeStatus{State: model.WorktreeUnconfigured}, nil)
	conn.EXPECT().Resolve(dir).Return(idle("sesh"), nil)
	conn.EXPECT().Connect(dir, model.ConnectOpts{Switch: true}).Return("switched", nil)

	res, err := pages.connect(nativehost.Request{URL: seshIssueURL})
	require.NoError(t, err)
	assert.Equal(t, "switched", res.Message)
	res, err = pages.status(nativehost.Request{URL: seshIssueURL})
	require.NoError(t, err)
	assert.Equal(t, model.WorktreeIdle, res.Worktree.State)
	assert.True(t, res.Worktree.Main)
}

func TestBrowserRepoPageSession(t *testing.T) {
	tests := map[string]struct {
		sessions    []string
		running     string
		runningAtIt string
		want        string
	}{
		"directory":                           {},
		"running in the directory":            {runningAtIt: "renamed", want: "renamed"},
		"configured session":                  {sessions: []string{"My Sesh"}, want: "My Sesh"},
		"configured session named after repo": {sessions: []string{"test", "sesh"}, want: "sesh"},
		"running configured session":          {sessions: []string{"test", "sesh"}, running: "test", want: "test"},
		"running in the directory beats idle": {sessions: []string{"sesh"}, runningAtIt: "renamed", want: "renamed"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			pages, _, conn, dir := newPagesFixture(t, tt.sessions...)
			for _, session := range tt.sessions {
				connection := idle(session)
				if session == tt.running {
					connection = running(session)
				}
				conn.EXPECT().Resolve(session).Return(connection, nil).Maybe()
			}
			atDir := idle("dir")
			if tt.runningAtIt != "" {
				atDir = running(tt.runningAtIt)
			}
			conn.EXPECT().Resolve(dir).Return(atDir, nil).Maybe()
			want := tt.want
			if want == "" {
				want = dir
			}
			conn.EXPECT().Connect(want, model.ConnectOpts{Switch: true}).Return("", nil)

			_, err := pages.connect(nativehost.Request{URL: seshRepoURL})
			require.NoError(t, err)
			res, err := pages.status(nativehost.Request{URL: seshRepoURL})
			require.NoError(t, err)
			assert.Equal(t, tt.running+tt.runningAtIt, res.Worktree.Session)
		})
	}
}

func TestBrowserPageOfAnUnclonedRepo(t *testing.T) {
	pages, _, _, _ := newPagesFixture(t)
	req := nativehost.Request{URL: "https://github.com/someone/other"}

	res, err := pages.status(req)
	require.NoError(t, err)
	assert.Equal(t, &model.WorktreeStatus{State: model.WorktreeUncloned, Repo: "someone/other", Main: true}, res.Worktree)
	_, err = pages.connect(req)
	assert.ErrorContains(t, err, "someone/other")
}

func TestBrowserPageWithoutARepo(t *testing.T) {
	pages, _, _, _ := newPagesFixture(t)
	for _, url := range []string{"", "https://github.com/joshmedeski"} {
		_, err := pages.connect(nativehost.Request{URL: url})
		assert.Error(t, err)
		_, err = pages.status(nativehost.Request{URL: url})
		assert.Error(t, err)
	}
}
