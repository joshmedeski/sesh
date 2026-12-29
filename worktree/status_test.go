package worktree

import (
	"errors"
	"os"
	"testing"

	"github.com/joshmedeski/sesh/v2/browser"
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

func TestStatus(t *testing.T) {
	const (
		issueURL = "https://github.com/nutiliti/nutiliti/issues/2345"
		prURL    = "https://github.com/nutiliti/nutiliti/pull/678"
	)
	path := pathwrap.NewPath().FromSlash
	issueDir, prDir := path("/repo/w/2345"), path("/repo/w/678")

	tests := map[string]struct {
		ref     string
		setup   func(*forge.MockForge, *connector.MockConnector, *oswrap.MockOs)
		want    model.WorktreeStatus
		wantErr string
	}{
		"issue without a worktree": {
			ref: issueURL,
			setup: func(f *forge.MockForge, _ *connector.MockConnector, o *oswrap.MockOs) {
				f.EXPECT().WorktreeName(2345, false).Return("2345")
				o.EXPECT().Stat(issueDir).Return(nil, os.ErrNotExist)
			},
			want: model.WorktreeStatus{State: model.WorktreeMissing, Repo: "nutiliti/nutiliti", Path: issueDir},
		},
		"worktree without a session": {
			ref: issueURL,
			setup: func(f *forge.MockForge, c *connector.MockConnector, o *oswrap.MockOs) {
				f.EXPECT().WorktreeName(2345, false).Return("2345")
				o.EXPECT().Stat(issueDir).Return(nil, nil)
				c.EXPECT().Resolve(issueDir).Return(model.Connection{Found: true, New: true}, nil)
			},
			want: model.WorktreeStatus{State: model.WorktreeIdle, Repo: "nutiliti/nutiliti", Path: issueDir},
		},
		"worktree with a running session": {
			ref: issueURL,
			setup: func(f *forge.MockForge, c *connector.MockConnector, o *oswrap.MockOs) {
				f.EXPECT().WorktreeName(2345, false).Return("2345")
				o.EXPECT().Stat(issueDir).Return(nil, nil)
				c.EXPECT().Resolve(issueDir).Return(model.Connection{Found: true, Session: model.SeshSession{Name: "nu/w/2345"}}, nil)
			},
			want: model.WorktreeStatus{State: model.WorktreeRunning, Repo: "nutiliti/nutiliti", Path: issueDir, Session: "nu/w/2345"},
		},
		"own pull request uses its closing issue": {
			ref: prURL,
			setup: func(f *forge.MockForge, _ *connector.MockConnector, o *oswrap.MockOs) {
				f.EXPECT().PrView("github.com", "nutiliti/nutiliti", 678).Return(forge.PullRequest{Author: "me", ClosingIssues: []int{2345}}, true, nil)
				f.EXPECT().CurrentUser("github.com").Return("me", nil)
				f.EXPECT().WorktreeName(2345, false).Return("2345")
				o.EXPECT().Stat(issueDir).Return(nil, os.ErrNotExist)
			},
			want: model.WorktreeStatus{State: model.WorktreeMissing, Repo: "nutiliti/nutiliti", Path: issueDir},
		},
		"someone else's pull request uses its own number": {
			ref: prURL,
			setup: func(f *forge.MockForge, _ *connector.MockConnector, o *oswrap.MockOs) {
				f.EXPECT().PrView("github.com", "nutiliti/nutiliti", 678).Return(forge.PullRequest{Author: "them"}, true, nil)
				f.EXPECT().CurrentUser("github.com").Return("me", nil)
				f.EXPECT().WorktreeName(678, true).Return("678")
				o.EXPECT().Stat(prDir).Return(nil, os.ErrNotExist)
			},
			want: model.WorktreeStatus{State: model.WorktreeMissing, Repo: "nutiliti/nutiliti", Path: prDir},
		},
		"repo without a worktree block": {
			ref:  "https://github.com/someone/other/issues/1",
			want: model.WorktreeStatus{State: model.WorktreeUnconfigured, Repo: "someone/other"},
		},
		"unreadable worktree": {
			ref: issueURL,
			setup: func(f *forge.MockForge, _ *connector.MockConnector, o *oswrap.MockOs) {
				f.EXPECT().WorktreeName(2345, false).Return("2345")
				o.EXPECT().Stat(issueDir).Return(nil, os.ErrPermission)
			},
			wantErr: os.ErrPermission.Error(),
		},
		"failed pull request lookup": {
			ref: prURL,
			setup: func(f *forge.MockForge, _ *connector.MockConnector, _ *oswrap.MockOs) {
				f.EXPECT().PrView("github.com", "nutiliti/nutiliti", 678).Return(forge.PullRequest{}, false, errors.New("offline"))
			},
			wantErr: "offline",
		},
		"not an issue or pull request": {
			ref:     "https://example.com",
			wantErr: "could not parse",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			mForge := forge.NewMockForge(t)
			mConn := connector.NewMockConnector(t)
			mOs := oswrap.NewMockOs(t)
			mOs.EXPECT().UserHomeDir().Return(path("/home/me"), nil).Maybe()
			mOs.EXPECT().ExpandEnv("/repo").Return("/repo").Maybe()
			if tt.setup != nil {
				tt.setup(mForge, mConn, mOs)
			}
			w := NewWorktree(nuConfig(), git.NewMockGit(t), jj.NewMockJj(t), forgeResolver(mForge), mConn, browser.NewMockBrowser(t), clipboard.NewMockClipboard(t), home.NewHome(mOs), mOs, pathwrap.NewPath(), testIssueCache(t), testPrIssueCache(t))

			got, err := w.Status(tt.ref)
			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
