package model

// WorktreeState says how far along the worktree for an issue or pull request is.
type WorktreeState string

const (
	// WorktreeUnconfigured means no [[worktree]] block covers the repo.
	WorktreeUnconfigured WorktreeState = "unconfigured"
	// WorktreeMissing means the worktree has not been created.
	WorktreeMissing WorktreeState = "missing"
	// WorktreeIdle means the worktree exists but has no running session.
	WorktreeIdle WorktreeState = "idle"
	// WorktreeRunning means the worktree exists and has a running session.
	WorktreeRunning WorktreeState = "running"
)

// WorktreeStatus describes the worktree an issue or pull request would open.
type WorktreeStatus struct {
	State   WorktreeState `json:"state"`
	Repo    string        `json:"repo"`
	Path    string        `json:"path,omitempty"`
	Session string        `json:"session,omitempty"`
}
