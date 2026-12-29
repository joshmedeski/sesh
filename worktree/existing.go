package worktree

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/joshmedeski/sesh/v2/forge"
	"github.com/joshmedeski/sesh/v2/model"
)

const (
	PrIssueCacheName    = "forge-pr-issues"
	PrIssueCacheVersion = 1
	PrIssueCacheTTL     = 24 * time.Hour
)

func (w *RealWorktree) existingWorktree(cfg model.WorktreeConfig, repoPath string, opts model.WorktreeConnectOpts) (string, bool) {
	issue, ok := w.knownIssue(cfg, opts)
	if !ok {
		return "", false
	}
	f, err := w.ForgeFromConfig(cfg)
	if err != nil {
		return "", false
	}
	target := w.path.Join(w.worktreeRoot(cfg, repoPath), f.WorktreeName(issue, false))
	_, err = w.os.Stat(target)
	return target, err == nil
}

func (w *RealWorktree) knownIssue(cfg model.WorktreeConfig, opts model.WorktreeConnectOpts) (int, bool) {
	if !opts.Pr {
		return opts.Number, opts.Ref != ""
	}
	host, err := forge.Host(cfg)
	if err != nil {
		return 0, false
	}
	issue, _, fresh := w.prIssues.Lookup(w.prIssues.Load(), prIssueKey(host, cfg.Repo, opts.Number))
	return issue, fresh && issue > 0
}

func (w *RealWorktree) rememberPrIssue(host, repo string, pr, issue int) {
	entries := w.prIssues.Load()
	key := prIssueKey(host, repo, pr)
	if issue > 0 {
		entries.Put(key, issue)
	} else if _, ok := entries[key]; ok {
		delete(entries, key)
	} else {
		return
	}
	if err := w.prIssues.Save(entries); err != nil {
		slog.Debug("worktree: could not save pull request cache", "error", err)
	}
}

func prIssueKey(host, repo string, pr int) string {
	return fmt.Sprintf("%s/%s#%d", host, repo, pr)
}
