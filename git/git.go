package git

import (
	"net/url"
	"strings"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/shell"
)

type StatusSummary struct {
	Staged    int
	Unstaged  int
	Untracked int
	Deleted   int
}

type Git interface {
	ShowTopLevel(name string) (bool, string, error)
	GitCommonDir(name string) (bool, string, error)
	Clone(url string, cmdDir string, dir string, gitFlags ...string) (string, error)
	WorktreeList(name string) (bool, string, error)
	Fetch(repoPath string) (string, error)
	WorktreeAdd(repoPath, target, branch, base string) (string, error)
	WorktreeAddDetached(repoPath, target, base string) (string, error)
	Pull(repoPath string) (string, error)
	CurrentBranch(path string) (bool, string, error)
	StatusSummary(path string) (StatusSummary, error)
	RemoteUrl(path string, remote string) (bool, string, error)
	RemoteHost(path string, remote string) (bool, string, error)
	// Remotes lists every remote with its fetch URL.
	Remotes(path string) ([]model.Remote, error)
}

type RealGit struct {
	shell shell.Shell
}

func NewGit(shell shell.Shell) Git {
	return &RealGit{shell}
}

func (g *RealGit) ShowTopLevel(path string) (bool, string, error) {
	out, err := g.shell.Cmd("git", "-C", path, "rev-parse", "--show-toplevel")
	if err != nil {
		return false, "", err
	}
	return true, out, nil
}

func (g *RealGit) GitCommonDir(path string) (bool, string, error) {
	out, err := g.shell.Cmd("git", "-C", path, "rev-parse", "--git-common-dir")
	if err != nil {
		return false, "", err
	}
	return true, out, nil
}

func (g *RealGit) Clone(url string, cmdDir string, dir string, gitFlags ...string) (string, error) {
	args := []string{}

	if cmdDir != "" {
		args = append(args, "-C", cmdDir)
	}

	args = append(args, "clone")
	args = append(args, gitFlags...)
	args = append(args, url)

	if dir != "" {
		args = append(args, dir)
	}

	_, err := g.shell.CmdWithOutput("git", args...)
	if err != nil {
		return "", err
	}
	return "", nil
}

func (g *RealGit) CurrentBranch(path string) (bool, string, error) {
	out, err := g.shell.Cmd("git", "-C", path, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return false, "", err
	}
	return true, out, nil
}

func (g *RealGit) WorktreeList(path string) (bool, string, error) {
	out, err := g.shell.Cmd("git", "-C", path, "worktree", "list", "--porcelain")
	if err != nil {
		return false, "", err
	}
	return true, out, nil
}

func (g *RealGit) Fetch(repoPath string) (string, error) {
	return g.shell.CmdWithOutput("git", "-C", repoPath, "fetch")
}

func (g *RealGit) WorktreeAdd(repoPath, target, branch, base string) (string, error) {
	return g.shell.CmdWithOutput("git", "-C", repoPath, "worktree", "add", target, "-b", branch, "--no-track", base)
}

func (g *RealGit) WorktreeAddDetached(repoPath, target, base string) (string, error) {
	return g.shell.CmdWithOutput("git", "-C", repoPath, "worktree", "add", "--detach", target, base)
}

func (g *RealGit) Pull(repoPath string) (string, error) {
	return g.shell.CmdWithOutput("git", "-C", repoPath, "pull", "--ff-only")
}

func (g *RealGit) StatusSummary(path string) (StatusSummary, error) {
	out, err := g.shell.Cmd("git", "-C", path, "status", "--porcelain")
	if err != nil {
		return StatusSummary{}, err
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) == 0 || (len(lines) == 1 && lines[0] == "") {
		return StatusSummary{}, nil
	}
	var s StatusSummary
	for _, line := range lines {
		if strings.HasPrefix(line, "?? ") {
			s.Untracked++
			continue
		}
		first := line[0]
		second := line[1]
		if first != ' ' {
			s.Staged++
		}
		if second == 'M' {
			s.Unstaged++
		}
		if first == 'D' || second == 'D' {
			s.Deleted++
		}
	}
	return s, nil
}

func (g *RealGit) RemoteUrl(path string, remote string) (bool, string, error) {
	out, err := g.shell.Cmd("git", "-C", path, "remote", "get-url", remote)
	if err != nil {
		return false, "", err
	}
	return true, out, nil
}

func (g *RealGit) RemoteHost(path string, remote string) (bool, string, error) {
	ok, u, err := g.RemoteUrl(path, remote)
	if err != nil {
		return false, "", err
	}
	if !ok {
		return false, "", nil
	}
	if parsed, err := url.Parse(u); err == nil && parsed.Hostname() != "" {
		return true, parsed.Hostname(), nil
	}
	if _, after, found := strings.Cut(u, "@"); found {
		u = after
	}
	host, _, found := strings.Cut(u, ":")
	if !found || host == "" {
		return false, "", nil
	}
	return true, host, nil
}

func (g *RealGit) Remotes(path string) ([]model.Remote, error) {
	out, err := g.shell.Cmd("git", "-C", path, "remote", "-v")
	if err != nil {
		return nil, err
	}
	var remotes []model.Remote
	for line := range strings.Lines(out) {
		name, rest, ok := strings.Cut(line, "\t")
		if !ok {
			continue
		}
		if url, _, isFetch := strings.Cut(rest, " (fetch)"); isFetch {
			remotes = append(remotes, model.Remote{Name: name, URL: url})
		}
	}
	return remotes, nil
}
