package worktree

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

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
)

type Worktree interface {
	// Connect attaches to the worktree for an issue/PR, adding it if absent.
	Connect(opts model.WorktreeConnectOpts) (string, error)
	// Status reports whether the worktree Connect would open for an issue/PR URL
	// exists and has a running session, without creating or changing anything.
	Status(ref string) (model.WorktreeStatus, error)
	// List returns the worktrees for a repo, each paired with its issue title.
	List(opts model.WorktreeListOpts) ([]model.WorktreeEntry, error)
	// BrowseURL returns the GitHub URL for the worktree containing
	// sessionPath: its issue, or with pr the pull request for its branch.
	BrowseURL(sessionPath string, pr bool) (string, error)
	// RepoAt returns the GitHub repo of the [[worktree]] block whose path or
	// worktree root contains path.
	RepoAt(path string) (string, bool)

	// MainWorktree returns the primary worktree path (first porcelain entry).
	MainWorktree(cwd string) (string, error)
	// ForgeFromConfig returns the forge driver for the given worktree config.
	ForgeFromConfig(cfg model.WorktreeConfig) (forge.Forge, error)
	// ForgeFromPath returns the forge driver for the repository at the given path.
	ForgeFromPath(path string) (forge.Forge, error)
}

type RealWorktree struct {
	config    model.Config
	git       git.Git
	jj        jj.Jj
	forges    forge.Resolver
	connector connector.Connector
	browser   browser.Browser
	clipboard clipboard.Clipboard
	home      home.Home
	os        oswrap.Os
	path      pathwrap.Path
	// issues caches fetched issue titles so listing worktrees does not hit
	// the network on every keystroke-adjacent invocation.
	issues   *cache.Namespace[forge.Issue]
	prIssues *cache.Namespace[int]
}

func NewWorktree(
	config model.Config,
	g git.Git,
	j jj.Jj,
	f forge.Resolver,
	c connector.Connector,
	b browser.Browser,
	cb clipboard.Clipboard,
	h home.Home,
	os oswrap.Os,
	p pathwrap.Path,
	issues *cache.Namespace[forge.Issue],
	prIssues *cache.Namespace[int],
) Worktree {
	return &RealWorktree{config, g, j, f, c, b, cb, h, os, p, issues, prIssues}
}

func (w *RealWorktree) ForgeFromConfig(cfg model.WorktreeConfig) (forge.Forge, error) {
	return w.forges.FromConfig(cfg)
}

func (w *RealWorktree) ForgeFromPath(path string) (forge.Forge, error) {
	return w.forges.FromPath(path)
}

// connectPlan captures the decisions derived from the forge CLI before touching git.
type connectPlan struct {
	key        int  // issue or PR/MR number used for the worktree dir/branch
	prCheckout bool // key is a PR/MR number ==> create detached + `gh pr checkout`/`glab mr checkout` (vs. new branch)
	pr         forge.PullRequest
}

func (w *RealWorktree) Connect(opts model.WorktreeConnectOpts) (string, error) {
	if opts.FromBrowser {
		resolved, err := w.resolveFromBrowser(opts)
		if err != nil {
			return "", err
		}
		opts = resolved

	} else if opts.FromClipboard {
		resolved, err := w.resolveFromClipboard(opts)
		if err != nil {
			return "", err
		}
		opts = resolved

	} else if opts.Ref != "" {
		resolved, err := w.resolveFromRef(opts)
		if err != nil {
			return "", err
		}
		opts = resolved
	}

	cfg, err := w.resolveConfig(model.Repo{Host: opts.Host, Name: opts.Repo})
	if err != nil {
		return "", err
	}

	repoPath, err := w.home.ExpandPath(cfg.Path)
	if err != nil {
		return "", err
	}

	created := false
	target, exists := w.existingWorktree(cfg, repoPath, opts)
	if !exists {
		if target, created, err = w.prepareWorktree(cfg, repoPath, opts); err != nil {
			return "", err
		}
	}

	if opts.Command == "" {
		return w.connector.Connect(target, model.ConnectOpts{
			Switch:      opts.Switch,
			Command:     connectCommand(cfg, created),
			Background:  opts.Background,
			KillSession: opts.KillSession,
		})
	}

	resolved, err := w.connector.Resolve(target)
	if err != nil {
		return "", err
	}
	if resolved.Found && !resolved.New {
		return w.connector.ConnectWindow(model.WindowConnectOpts{
			Name:        commandProgram(opts.Command),
			New:         true,
			Session:     resolved.Session.Name,
			Command:     opts.Command,
			Background:  opts.Background,
			Switch:      opts.Switch,
			KillSession: opts.KillSession,
		})
	}

	return w.connector.Connect(target, model.ConnectOpts{
		Switch:      opts.Switch,
		Command:     connectCommandWithOverride(cfg, created, opts.Command),
		Background:  opts.Background,
		KillSession: opts.KillSession,
	})
}

func (w *RealWorktree) prepareWorktree(cfg model.WorktreeConfig, repoPath string, opts model.WorktreeConnectOpts) (string, bool, error) {
	isJj := w.isJj(repoPath)
	if fetchEnabled(cfg) {
		if isJj {
			_, _ = w.jj.Fetch(repoPath)
		} else {
			_, _ = w.git.Fetch(repoPath)
		}
	}

	plan, err := w.planConnect(cfg, opts)
	if err != nil {
		return "", false, err
	}

	f, err := w.ForgeFromConfig(cfg)
	if err != nil {
		return "", false, err
	}
	root := w.worktreeRoot(cfg, repoPath)
	target := w.path.Join(root, f.WorktreeName(plan.key, plan.prCheckout))

	host, err := forge.Host(cfg)
	if err != nil {
		return "", false, err
	}
	created := false
	if _, statErr := w.os.Stat(target); statErr == nil {
		// Existing worktree: refresh a PR checkout, then reconnect.
		if plan.prCheckout && isJj {
			if err := w.jjRefreshPr(repoPath, target, host, plan.pr); err != nil {
				return "", false, err
			}
		} else if plan.prCheckout {
			if _, err := f.PrCheckout(target, host, cfg.Repo, opts.Number); err != nil {
				return "", false, err
			}
			_, _ = w.git.Pull(target)
		}
	} else {
		created = true
		if err := w.os.MkdirAll(root, 0o755); err != nil {
			return "", false, err
		}
		if isJj {
			if err := w.jjAdd(cfg, repoPath, target, plan); err != nil {
				return "", false, err
			}
		} else if plan.prCheckout {
			if _, err := w.git.WorktreeAddDetached(repoPath, target, baseBranch(cfg)); err != nil {
				return "", false, err
			}
			if _, err := f.PrCheckout(target, host, cfg.Repo, opts.Number); err != nil {
				return "", false, err
			}
		} else {
			branch := renderBranch(cfg, plan.key)
			if _, err := w.git.WorktreeAdd(repoPath, target, branch, baseBranch(cfg)); err != nil {
				return "", false, err
			}
		}
	}

	return target, created, nil
}

func commandProgram(command string) string {
	fields := strings.Fields(command)
	if len(fields) == 0 {
		return ""
	}
	return filepath.Base(fields[0])
}

// connectCommand picks the command the new session runs. The two are exclusive:
// a worktree being created is a one-time setup — installing dependencies,
// seeding a .env — that has nothing to do with what should run every time you
// come back to a worktree that already exists. Running both would mean
// create_command could never be the whole of what happens on creation.
//
// Either way the connector only sends it when the tmux session is new, so
// reattaching to a live session runs nothing.
func connectCommand(cfg model.WorktreeConfig, created bool) string {
	if created {
		return cfg.CreateCommand
	}
	return cfg.StartupCommand
}

// connectCommandWithOverride builds the cold-start command when the caller
// passed -c: it replaces startup_command, while preserving one-time
// create_command setup ahead of the caller's command in the same window.
func connectCommandWithOverride(cfg model.WorktreeConfig, created bool, override string) string {
	if created && cfg.CreateCommand != "" {
		return cfg.CreateCommand + " && " + override
	}
	return override
}

// resolveFromBrowser reads the active browser tab URL and fills Number/Repo/Pr
// from the GitHub issue/PR it points at.
func (w *RealWorktree) resolveFromBrowser(opts model.WorktreeConnectOpts) (model.WorktreeConnectOpts, error) {
	url, ok, err := w.browser.ActiveTabURL()
	if err != nil {
		return opts, err
	}
	if !ok {
		return opts, fmt.Errorf("browser tab lookup unavailable: set [browser].application (macOS only)")
	}
	opts.Ref = url
	return w.resolveFromRef(opts)
}

// resolveFromClipboard reads the clipboard and fills Number/Repo/Pr from the
// GitHub issue/PR it points at.
func (w *RealWorktree) resolveFromClipboard(opts model.WorktreeConnectOpts) (model.WorktreeConnectOpts, error) {
	ref, err := w.clipboard.Read()
	if err != nil {
		return opts, err
	}
	ref = strings.TrimSpace(ref)
	if number, err := strconv.Atoi(ref); err == nil {
		opts.Number = number
		return opts, nil
	}
	opts.Ref = ref
	return w.resolveFromRef(opts)
}

func (w *RealWorktree) resolveFromRef(opts model.WorktreeConnectOpts) (model.WorktreeConnectOpts, error) {
	repo, number, isPR, ok := parseForgeRef(opts.Ref)
	if !ok {
		return opts, fmt.Errorf("could not parse an issue/PR/MR URL from %q", opts.Ref)
	}
	if opts.Repo == "" {
		opts.Repo = repo.Name
		opts.Host = repo.Host
	}
	opts.Number = number
	opts.Pr = opts.Pr || isPR
	return opts, nil
}

func (w *RealWorktree) planConnect(cfg model.WorktreeConfig, opts model.WorktreeConnectOpts) (connectPlan, error) {
	f, err := w.ForgeFromConfig(cfg)
	if err != nil {
		return connectPlan{}, err
	}
	host, err := forge.Host(cfg)
	if err != nil {
		return connectPlan{}, err
	}
	pr, found, err := f.PrView(host, cfg.Repo, opts.Number)
	if err != nil {
		return connectPlan{}, err
	}
	isPr := found || opts.Pr
	if !isPr {
		return connectPlan{key: opts.Number, prCheckout: false}, nil
	}

	me, err := f.CurrentUser(host)
	if err != nil {
		return connectPlan{}, err
	}
	if pr.Author != "" && pr.Author != me {
		w.rememberPrIssue(host, cfg.Repo, opts.Number, 0)
		// Foreign PR: detached checkout keyed on the PR number.
		return connectPlan{key: opts.Number, prCheckout: true, pr: pr}, nil
	}

	// Own PR: prefer the closing issue; else scan title/body for #N.
	issue := 0
	if len(pr.ClosingIssues) > 0 {
		issue = pr.ClosingIssues[0]
	} else {
		issue = firstIssueRef(pr.Title + "\n" + pr.Body)
	}
	w.rememberPrIssue(host, cfg.Repo, opts.Number, issue)
	if issue > 0 {
		return connectPlan{key: issue, prCheckout: false}, nil
	}
	return connectPlan{key: opts.Number, prCheckout: true, pr: pr}, nil
}

func (w *RealWorktree) isJj(dir string) bool {
	info, err := w.os.Stat(w.path.Join(dir, ".jj"))
	return err == nil && info.IsDir()
}

func (w *RealWorktree) jjAdd(cfg model.WorktreeConfig, repoPath, target string, plan connectPlan) error {
	name := strconv.Itoa(plan.key)
	if !plan.prCheckout {
		if _, err := w.jj.WorkspaceAdd(repoPath, name, jjRevset(baseBranch(cfg)), target); err != nil {
			return err
		}
		_, err := w.jj.BookmarkCreate(target, renderBranch(cfg, plan.key), "@")
		return err
	}
	host, err := forge.Host(cfg)
	if err != nil {
		return err
	}
	rev, err := w.jjFetchPr(repoPath, host, plan.pr)
	if err != nil {
		return err
	}
	_, err = w.jj.WorkspaceAdd(repoPath, name, rev, target)
	return err
}

func (w *RealWorktree) jjRefreshPr(repoPath, target, host string, pr forge.PullRequest) error {
	rev, err := w.jjFetchPr(repoPath, host, pr)
	if err != nil {
		return err
	}
	_, err = w.jj.New(target, rev)
	return err
}

func (w *RealWorktree) jjFetchPr(repoPath, host string, pr forge.PullRequest) (string, error) {
	if pr.HeadRefName == "" {
		return "", fmt.Errorf("could not find the head branch of the pull request")
	}
	remote := "origin"
	if pr.IsFork {
		remote = pr.HeadOwner
		_, _ = w.jj.RemoteAdd(repoPath, remote, fmt.Sprintf("https://%s/%s/%s.git", host, pr.HeadOwner, pr.HeadRepo))
	}
	if _, err := w.jj.Fetch(repoPath, "--remote", remote, "--branch", pr.HeadRefName); err != nil {
		return "", err
	}
	return remoteRevset(pr.HeadRefName, remote), nil
}

func remoteRevset(branch, remote string) string {
	return fmt.Sprintf("%q@%q", branch, remote)
}

func jjRevset(base string) string {
	if strings.ContainsAny(base, "@()") {
		return base
	}
	remote, branch, ok := strings.Cut(base, "/")
	if !ok {
		return base
	}
	return remoteRevset(branch, remote)
}

func (w *RealWorktree) resolveConfig(wanted model.Repo) (model.WorktreeConfig, error) {
	if wanted.Name != "" {
		return w.configForRepo(wanted)
	}

	cwd, err := w.os.Getwd()
	if err != nil {
		return model.WorktreeConfig{}, err
	}
	mainWt, err := w.repoRoot(cwd)
	if err != nil {
		return model.WorktreeConfig{}, err
	}
	for _, c := range w.config.WorktreeConfigs {
		expanded, err := w.home.ExpandPath(c.Path)
		if err != nil {
			continue
		}
		if w.sameDir(expanded, mainWt) {
			return c, nil
		}
	}
	return model.WorktreeConfig{}, fmt.Errorf("no [[worktree]] config matches current repo %q", mainWt)
}

func (w *RealWorktree) configForRepo(wanted model.Repo) (model.WorktreeConfig, error) {
	var matches []model.WorktreeConfig
	var otherHost string
	for _, c := range w.config.WorktreeConfigs {
		host, err := forge.Host(c)
		if err != nil {
			continue
		}
		configured := model.NewRepo(host, c.Repo)
		if configured.Same(wanted) {
			if wanted.Host != "" || configured.Host == model.GithubHost {
				return c, nil
			}
			matches = append(matches, c)
		} else if strings.EqualFold(c.Repo, wanted.Name) {
			otherHost = configured.Host
		}
	}
	if len(matches) > 0 {
		return matches[0], nil
	}
	if otherHost != "" {
		return model.WorktreeConfig{}, fmt.Errorf(
			"no [[worktree]] config found for repo %q on %s (the block for it uses %s; set `host` to change that)",
			wanted.Name, wanted.Host, otherHost)
	}
	return model.WorktreeConfig{}, UnconfiguredRepoError(wanted.Name)
}

func (w *RealWorktree) repoRoot(cwd string) (string, error) {
	if isJj, _, repo := w.jj.Roots(cwd); isJj {
		return repo, nil
	}
	return w.MainWorktree(cwd)
}

// MainWorktree returns the primary worktree path (first porcelain entry).
func (w *RealWorktree) MainWorktree(path string) (string, error) {
	ok, out, err := w.git.WorktreeList(path)
	if err != nil || !ok {
		return "", fmt.Errorf("not in a git repository: %s", path)
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "worktree ") {
			return w.path.Abs(strings.TrimSpace(strings.TrimPrefix(line, "worktree ")))
		}
	}
	return "", fmt.Errorf("could not determine main worktree from %q", path)
}

func (w *RealWorktree) sameDir(a, b string) bool {
	aa, err1 := w.path.Abs(a)
	ab, err2 := w.path.Abs(b)
	if err1 == nil && err2 == nil {
		a = aa
		b = ab
	}
	ea, err1 := w.path.EvalSymlinks(a)
	eb, err2 := w.path.EvalSymlinks(b)
	if err1 == nil && err2 == nil {
		return ea == eb
	}
	return a == b
}

func (w *RealWorktree) worktreeRoot(cfg model.WorktreeConfig, repoPath string) string {
	return cfg.Root(repoPath)
}

func (w *RealWorktree) BrowseURL(sessionPath string, pr bool) (string, error) {
	if sessionPath == "" {
		return "", fmt.Errorf("no focused session")
	}
	cfg, number, isExplicitPr, dir, ok := w.worktreeAt(sessionPath)
	if !ok {
		return "", fmt.Errorf("%s is not a worktree (no [[worktree]] root contains it)", sessionPath)
	}
	if isExplicitPr {
		pr = true
	}
	f, err := w.ForgeFromConfig(cfg)
	if err != nil {
		return "", err
	}
	host, err := forge.Host(cfg)
	if err != nil {
		return "", err
	}
	if !pr {
		if cfg.Repo == "" {
			return "", fmt.Errorf(
				"the [[worktree]] block for path %q is missing `repo = \"org/repo\"`", cfg.Path)
		}
		return f.IssueURL(host, cfg.Repo, number, false), nil
	}
	if w.isJj(dir) {
		return w.jjPrURL(cfg, number)
	}
	if isExplicitPr {
		return f.IssueURL(host, cfg.Repo, number, true), nil
	}
	url, found, err := f.PrURL(dir)
	if err != nil {
		return "", err
	}
	if !found {
		return "", fmt.Errorf("no pull request found for worktree %d", number)
	}
	return url, nil
}

func (w *RealWorktree) jjPrURL(cfg model.WorktreeConfig, number int) (string, error) {
	if cfg.Repo == "" {
		return "", fmt.Errorf(
			"the [[worktree]] block for path %q is missing `repo = \"org/repo\"`", cfg.Path)
	}
	f, err := w.ForgeFromConfig(cfg)
	if err != nil {
		return "", err
	}
	host, err := forge.Host(cfg)
	if err != nil {
		return "", err
	}
	url, found, err := f.PrURLForHead(host, cfg.Repo, renderBranch(cfg, number))
	if err != nil || found {
		return url, err
	}
	pr, found, err := f.PrView(host, cfg.Repo, number)
	if err != nil {
		return "", err
	}
	if !found {
		return "", fmt.Errorf("no pull request found for worktree %d", number)
	}
	return pr.URL, nil
}

// worktreeAt finds the [[worktree]] block whose root contains path, and the
// numbered worktree directory under that root.
func (w *RealWorktree) worktreeAt(path string) (model.WorktreeConfig, int, bool, string, bool) {
	path = w.resolveSymlinks(path)
	for _, cfg := range w.config.WorktreeConfigs {
		repoPath, err := w.home.ExpandPath(cfg.Path)
		if err != nil {
			continue
		}
		root := w.resolveSymlinks(w.worktreeRoot(cfg, repoPath))
		rel, err := w.path.Rel(root, path)
		if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
			continue
		}
		f, err := w.ForgeFromConfig(cfg)
		if err != nil {
			continue
		}
		name := strings.Split(w.path.ToSlash(rel), "/")[0]
		number, isExplicitPr, err := f.WorktreeNumber(name)
		if err != nil {
			continue
		}
		return cfg, number, isExplicitPr, w.path.Join(root, name), true
	}
	return model.WorktreeConfig{}, 0, false, "", false
}

func (w *RealWorktree) resolveSymlinks(path string) string {
	if resolved, err := w.path.EvalSymlinks(path); err == nil {
		return resolved
	}
	return path
}

var issueRefRe = regexp.MustCompile(`#(\d+)`)

func firstIssueRef(text string) int {
	m := issueRefRe.FindStringSubmatch(text)
	if len(m) < 2 {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

// githubRefRe matches a GitHub issue or PR URL, capturing org/repo, the kind
// ("issues"|"pull"), and the number. Tolerant of scheme, trailing path,
// query, and fragment.
var githubRefRe = regexp.MustCompile(`(?:^|https?://)(?:www\.)?github\.com/([^/]+/[^/]+)/(issues|pull)/(\d+)`)

var (
	gitlabRefRe = regexp.MustCompile(`(?:^|https?://)([^/\s:]+(?::\d+)?)/([^\s?#]+?)/-/(issues|merge_requests)/(\d+)`)
	forgeRefRe  = regexp.MustCompile(`(?:^|https?://)([^/\s:]+(?::\d+)?)/([^/\s]+/[^/\s]+)/(issues|pull)/(\d+)`)
)

// IsRef reports whether rawURL points at an issue, pull request or merge request.
func IsRef(rawURL string) bool {
	_, _, _, ok := parseForgeRef(rawURL)
	return ok
}

func parseForgeRef(rawURL string) (repo model.Repo, number int, isPR bool, ok bool) {
	for _, re := range []*regexp.Regexp{gitlabRefRe, forgeRefRe} {
		if m := re.FindStringSubmatch(rawURL); m != nil {
			n, err := strconv.Atoi(m[4])
			return model.NewRepo(m[1], m[2]), n, m[3] != "issues", err == nil
		}
	}
	return model.Repo{}, 0, false, false
}

// ParseGitHubRef extracts repo, number, and kind from a GitHub issue/PR URL.
// ok is false for any URL that is not a recognizable issue/PR reference.
func ParseGitHubRef(rawURL string) (repo string, number int, isPR bool, ok bool) {
	m := githubRefRe.FindStringSubmatch(rawURL)
	if len(m) < 4 {
		return "", 0, false, false
	}
	n, err := strconv.Atoi(m[3])
	if err != nil {
		return "", 0, false, false
	}
	return m[1], n, m[2] == "pull", true
}

func fetchEnabled(cfg model.WorktreeConfig) bool {
	if cfg.Fetch == nil {
		return true
	}
	return *cfg.Fetch
}

func baseBranch(cfg model.WorktreeConfig) string {
	if cfg.BaseBranch == "" {
		return "origin/main"
	}
	return cfg.BaseBranch
}

func renderBranch(cfg model.WorktreeConfig, key int) string {
	tmpl := cfg.BranchTemplate
	if tmpl == "" {
		tmpl = "{number}"
	}
	return strings.ReplaceAll(tmpl, "{number}", strconv.Itoa(key))
}

func (w *RealWorktree) RepoAt(path string) (string, bool) {
	path = w.resolveSymlinks(path)
	for _, cfg := range w.config.WorktreeConfigs {
		if host, err := forge.Host(cfg); err != nil || host != "github.com" {
			continue
		}
		repoPath, err := w.home.ExpandPath(cfg.Path)
		if err != nil || cfg.Repo == "" {
			continue
		}
		for _, root := range []string{repoPath, w.worktreeRoot(cfg, repoPath)} {
			rel, err := w.path.Rel(w.resolveSymlinks(root), path)
			if err == nil && !strings.HasPrefix(rel, "..") {
				return cfg.Repo, true
			}
		}
	}
	return "", false
}
