package worktree

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/joshmedeski/sesh/v2/model"
)

// UnconfiguredRepoError names a repo that no [[worktree]] block covers.
type UnconfiguredRepoError string

func (repo UnconfiguredRepoError) Error() string {
	return fmt.Sprintf("no [[worktree]] config found for repo %q", string(repo))
}

func (w *RealWorktree) Status(ref string) (model.WorktreeStatus, error) {
	opts, err := w.resolveFromRef(model.WorktreeConnectOpts{Ref: ref})
	if err != nil {
		return model.WorktreeStatus{}, err
	}
	status := model.WorktreeStatus{Repo: opts.Repo}

	cfg, err := w.resolveConfig(model.Repo{Host: opts.Host, Name: opts.Repo})
	var unconfigured UnconfiguredRepoError
	if errors.As(err, &unconfigured) {
		status.State = model.WorktreeUnconfigured
		return status, nil
	}
	if err != nil {
		return model.WorktreeStatus{}, err
	}

	repoPath, err := w.home.ExpandPath(cfg.Path)
	if err != nil {
		return model.WorktreeStatus{}, err
	}
	f, err := w.ForgeFromConfig(cfg)
	if err != nil {
		return model.WorktreeStatus{}, err
	}
	plan := connectPlan{key: opts.Number}
	if opts.Pr {
		if plan, err = w.planConnect(cfg, opts); err != nil {
			return model.WorktreeStatus{}, err
		}
	}
	target := w.path.Join(w.worktreeRoot(cfg, repoPath), f.WorktreeName(plan.key, plan.prCheckout))

	if status.Path, err = w.home.ShortenHome(target); err != nil {
		return model.WorktreeStatus{}, err
	}
	if _, err := w.os.Stat(target); errors.Is(err, fs.ErrNotExist) {
		status.State = model.WorktreeMissing
		return status, nil
	} else if err != nil {
		return model.WorktreeStatus{}, err
	}

	resolved, err := w.connector.Resolve(target)
	if err != nil {
		return model.WorktreeStatus{}, err
	}
	status.State = model.WorktreeIdle
	if resolved.Found && !resolved.New {
		status.State = model.WorktreeRunning
		status.Session = resolved.Session.Name
	}
	return status, nil
}
