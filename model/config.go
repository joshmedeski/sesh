package model

import (
	"cmp"
	"fmt"
	"path/filepath"
	"strings"
)

// DefaultAliasAutoConnectDelay is the grace period used when
// [picker] alias_auto_connect_delay is not set.
const DefaultAliasAutoConnectDelay = "150ms"

// DefaultNumberJumpDelay is the grace period used when [url]
// number_jump_delay is not set.
const DefaultNumberJumpDelay = "150ms"

// DefaultAliasFilterPrefix is the sigil that enters alias-filter mode when
// [picker] alias_filter_prefix is not set.
const DefaultAliasFilterPrefix = "/"

// DefaultPointer marks the highlighted row in the picker when [picker] pointer is
// not set.
const DefaultPointer = "> "

// DefaultWindowNameFormat is the tmux format used for window names when
// [picker] window_name_format is not set.
const DefaultWindowNameFormat = "#{window_name}"

const (
	// DefaultPreviewWidth is the share of the terminal, in percent, guaranteed
	// to the picker's preview pane when [picker] preview_width is not set.
	DefaultPreviewWidth = 60
	// MinPreviewWidth and MaxPreviewWidth bound preview_width. A pane narrower
	// or wider than these leaves too little room for the other half.
	MinPreviewWidth = 10
	MaxPreviewWidth = 90
	// DefaultPreviewMinWidth is the narrowest terminal, in columns, that still
	// gets a preview pane when [picker] preview_min_width is not set.
	DefaultPreviewMinWidth = 100
)

// The dividers [picker] preview_border accepts between the picker's session list
// and its preview pane. PreviewBorderNone draws no divider at all.
const (
	PreviewBorderNone   = "none"
	PreviewBorderLine   = "line"
	PreviewBorderThick  = "thick"
	PreviewBorderDouble = "double"
	// DefaultPreviewBorder is the divider used when [picker] preview_border is
	// not set.
	DefaultPreviewBorder = PreviewBorderLine
)

const (
	ScriptSplit      = "split"
	ScriptWindow     = "window"
	ScriptForeground = "foreground"
)

// Forge selects the git forge backend in a [[worktree]] config.
type Forge string

const (
	ForgeGithub  Forge = "github"
	ForgeGitlab  Forge = "gitlab"
	DefaultForge       = ForgeGithub
)

// Normalize returns a valid forge, defaulting to DefaultForge when empty. It
func (f Forge) Normalize() (Forge, error) {
	switch f {
	case "":
		return DefaultForge, nil

	case ForgeGithub, ForgeGitlab:
		return f, nil
	}
	return "", fmt.Errorf("invalid forge %q (expected %q or %q)", f, ForgeGithub, ForgeGitlab)
}

type (
	Config struct {
		Cache                   bool                  `toml:"cache"`
		CacheMultiplexer        bool                  `toml:"cache_multiplexer"`
		StrictMode              bool                  `toml:"strict_mode"`
		ImportPaths             []string              `toml:"import"`
		DefaultSessionConfig    DefaultSessionConfig  `toml:"default_session"`
		DefaultWorktreeConfig   DefaultWorktreeConfig `toml:"default_worktree"`
		Blacklist               []string              `toml:"blacklist"`
		SessionConfigs          []SessionConfig       `toml:"session"`
		SortOrder               SortOrder             `toml:"sort_order"`
		WindowConfigs           []WindowConfig        `toml:"window"`
		PaneConfigs             []PaneConfig          `toml:"pane"`
		WildcardConfigs         []WildcardConfig      `toml:"wildcard"`
		WorktreeConfigs         []WorktreeConfig      `toml:"worktree"`
		DirLength               int                   `toml:"dir_length"`
		NameSubstitutions       []NameSubstitution    `toml:"name_substitution"`
		GitNamerUseWorktreeRoot bool                  `toml:"git_namer_use_worktree_root"`
		GitDirLength            int                   `toml:"git_dir_length"`
		Vcs                     string                `toml:"vcs"`
		SeparatorAware          bool                  `toml:"separator_aware"`
		Multiplexer             string                `toml:"multiplexer"`
		Rex                     RexConfig             `toml:"rex"`
		TmuxCommand             string                `toml:"tmux_command"`
		Terminal                string                `toml:"terminal"`
		Browser                 BrowserConfig         `toml:"browser"`
		URL                     URLConfig             `toml:"url"`
		Frecency                FrecencyConfig        `toml:"frecency"`
		Picker                  PickerConfig          `toml:"picker"`
		Scripts                 ScriptsConfig         `toml:"scripts"`
		LegacyTUI               PickerConfig          `toml:"tui"`
		Icons                   map[string]SourceIcon `toml:"icons"`
		SourceConfigs           []SourceConfig        `toml:"source"`
		DefaultSources          []string              `toml:"default_sources"`
	}

	SourceConfig struct {
		Name           string `toml:"name"`
		ListCommand    string `toml:"list_command"`
		ConnectCommand string `toml:"connect_command"`
		StartupCommand string `toml:"startup_command"`
		PreviewCommand string `toml:"preview_command"`
		Mux            string `toml:"mux"`
	}

	ScriptsConfig struct {
		Target   string            `toml:"target"`
		Keep     bool              `toml:"keep"`
		Defaults map[string]string `toml:"defaults"`
	}

	RexConfig struct {
		AllHosts bool `toml:"all_hosts"`
	}

	SourceIcon struct {
		Icon  string `toml:"icon"`
		Color string `toml:"color"`
	}

	Evaluation struct {
		StrictMode bool `toml:"strict_mode"`
	}

	// SortOrder is `sort_order` as TOML hands it over: a list whose entries are
	// either a source name or a nested list of source names. The nested form
	// declares one merged group, whose sessions are ordered by zoxide score
	// instead of source by source. A flat list is every source on its own,
	// which is how the list has always been built.
	//
	// It is []any because the array is heterogeneous; SortGroups normalizes it.
	SortOrder []any

	// SortGroup is one block of the session list: a single source, or several
	// sources merged and score-ordered.
	SortGroup []string

	// FrecencyConfig switches from the built-in frecency store to an external
	// backend such as zoxide, fasd, autojump, or memy. Setting any command
	// selects the external backend, and the commands left empty fall back to
	// the zoxide defaults. An absent or empty [frecency] table uses the
	// built-in store.
	FrecencyConfig struct {
		// ListCommand enumerates all tracked entries. Its output is parsed
		// one path per line; a leading numeric score is detected and used
		// when present (e.g. zoxide's `query --list --score`).
		ListCommand string `toml:"list_command"`
		// QueryCommand resolves a single input to a path. The `{}`
		// placeholder is replaced with the query string.
		QueryCommand string `toml:"query_command"`
		// AddCommand records a path to bump its frecency after connecting.
		// The `{}` placeholder is replaced with the path.
		AddCommand string `toml:"add_command"`
		// RemoveCommand drops a path from the backend, used by the picker's
		// ctrl+x binding. The `{}` placeholder is replaced with the path.
		RemoveCommand string `toml:"remove_command"`
	}

	// NameSubstitution rewrites the path a session name is derived from before
	// it becomes a tmux session name, so a deeply nested directory can be shown
	// under a short, meaningful name (e.g. "~/c/dotfiles/.config/nvim" as
	// "nvim"). Rules run against the home-collapsed path (a leading "~") for
	// every path-derived source — zoxide, directories, and wildcards — but not
	// against existing tmux sessions, which already have a name. When no rule
	// matches, naming falls back to the usual git/directory strategies, so an
	// empty or absent [[name_substitution]] list leaves behavior unchanged.
	NameSubstitution struct {
		// Find is the text to look for. By default it is matched literally; set
		// Regex to treat it as a regular expression instead.
		Find string `toml:"find"`
		// Replace is the text Find is replaced with. When Regex is set it may
		// reference capture groups with $1, $2, and so on.
		Replace string `toml:"replace"`
		// Regex interprets Find as a Go regular expression (regexp/syntax)
		// rather than a literal string. Off by default so a path containing
		// regex metacharacters such as "." is matched as written.
		Regex bool `toml:"regex"`
	}

	DefaultSessionConfig struct {
		// TODO: mention breaking change in v2 release notes
		// StartupScript  string `toml:"startup_script"`
		StartupCommand string   `toml:"startup_command"`
		Tmuxp          string   `toml:"tmuxp"`
		Tmuxinator     string   `toml:"tmuxinator"`
		PreviewCommand string   `toml:"preview_command"`
		Windows        []string `toml:"windows"`
		WindowPanes
	}

	SessionConfig struct {
		Name                string `toml:"name"`
		Path                string `toml:"path"`
		DisableStartCommand bool   `toml:"disable_startup_command"`
		// Alias is a short, exact-match shortcut for this session. Typing it in
		// the picker marks the session with a chip, and `sesh connect <alias>`
		// resolves to this session's name.
		Alias string `toml:"alias"`
		// AliasAutoConnect connects to this session as soon as its alias is
		// fully typed in the picker, without pressing enter. Opt-in per session
		// since it is only desirable for sessions you jump to constantly.
		AliasAutoConnect bool `toml:"alias_auto_connect"`
		// Icon replaces the source glyph this session gets in the picker with
		// any string — a nerd font glyph or an emoji. `sesh list --icons` keeps
		// the source glyph, since its consumers trim a known-width one; `sesh
		// list --json` reports this as Icon instead.
		Icon    string            `toml:"icon"`
		Scripts map[string]string `toml:"scripts"`
		DefaultSessionConfig
	}

	WindowConfig struct {
		Name          string `toml:"name"`
		StartupScript string `toml:"startup_script"`
		Path          string `toml:"path"`
		WindowPanes
	}

	WindowPanes struct {
		Panes  []string `toml:"panes"`
		Layout string   `toml:"layout"`
		Zoom   bool     `toml:"zoom"`
	}

	PaneConfig struct {
		Name           string `toml:"name"`
		StartupCommand string `toml:"startup_command"`
		Focus          bool   `toml:"focus"`
		Zoom           bool   `toml:"zoom"`
	}

	PickerConfig struct {
		ShowIcons   bool `toml:"show_icons"`
		ShowWindows bool `toml:"show_windows"`
		// WindowNameFormat is the tmux format rendered for each window when
		// ShowWindows is enabled. Empty means DefaultWindowNameFormat.
		WindowNameFormat string `toml:"window_name_format"`
		Prompt           string `toml:"prompt"`
		Placeholder      string `toml:"placeholder"`
		// Pointer marks the highlighted row in the picker. It is padded on the
		// right to the two-cell row gutter, and a wider one falls back to
		// DefaultPointer rather than being truncated.
		Pointer string `toml:"pointer"`
		// AliasAutoConnectDelay is the grace period between typing an alias and
		// auto-connecting to it, giving longer aliases that share a prefix time
		// to be typed. Any duration string time.ParseDuration accepts.
		AliasAutoConnectDelay string `toml:"alias_auto_connect_delay"`
		// AliasFilterPrefix is the single character that, typed first in the
		// picker, narrows the list to aliased sessions. It is a pointer so an
		// explicit empty string (disable the mode) is distinguishable from an
		// absent key (use DefaultAliasFilterPrefix).
		AliasFilterPrefix *string `toml:"alias_filter_prefix"`
		// Preview shows a preview of the highlighted session beside the list,
		// using the same output as `sesh preview`. Opt-in: the pane costs a
		// command per cursor move, and not everyone wants a split.
		Preview bool `toml:"preview"`
		// PreviewWidth is the share of the terminal, in percent, guaranteed to
		// the preview pane. The list keeps its column cap, so anything left
		// over goes to the preview on top of this. Zero means unset.
		PreviewWidth int `toml:"preview_width"`
		// PreviewMinWidth is the narrowest terminal that still gets a preview
		// pane; below it the picker renders list-only. Zero means unset.
		PreviewMinWidth int `toml:"preview_min_width"`
		// PreviewBorder is the divider drawn between the list and the preview
		// pane: "line" (default), "thick", "double", or "none" for no divider.
		// Empty means unset.
		PreviewBorder string `toml:"preview_border"`
		// GroupSeparator draws a gray rule between the sort_order groups in
		// the picker, so the boundary between live tmux sessions and everywhere
		// else is visible once a merged group interleaves the sources. Opt-in:
		// with a flat sort_order every source is its own group, and a rule
		// between each of them is more lines than most lists want.
		GroupSeparator     bool                `toml:"group_separator"`
		ShowWorktreeTitles bool                `toml:"show_worktree_titles"`
		Keys               map[string][]string `toml:"keys"`
	}

	WildcardConfig struct {
		Pattern             string   `toml:"pattern"`
		StartupCommand      string   `toml:"startup_command"`
		DisableStartCommand bool     `toml:"disable_startup_command"`
		PreviewCommand      string   `toml:"preview_command"`
		Windows             []string `toml:"windows"`
		WindowPanes
		// Icon replaces the source glyph every session under this pattern gets
		// in the picker. See SessionConfig.Icon.
		Icon string `toml:"icon"`
	}

	// DefaultWorktreeConfig fills in what a [[worktree]] block leaves unset.
	DefaultWorktreeConfig struct {
		WorktreeDir    string `toml:"worktree_dir"`
		BranchTemplate string `toml:"branch_template"`
		Fetch          *bool  `toml:"fetch"`
		StartupCommand string `toml:"startup_command"`
		CreateCommand  string `toml:"create_command"`
		Icon           string `toml:"icon"`
	}

	// WorktreeConfig maps a repository to a local repository so
	// `sesh worktree connect <number>` knows where to add worktrees, how to
	// name their branches, and what to run on connect.
	WorktreeConfig struct {
		Repo           string            `toml:"repo"`            // GitHub "org/repo", GitLab "group/project", etc.
		Forge          Forge             `toml:"forge"`           // git forge type ("github" | "gitlab"; default "github")
		Host           string            `toml:"host"`            // custom hosting domain, e.g. "gitlab.example.com"
		Path           string            `toml:"path"`            // local repo root (supports ~)
		WorktreeDir    string            `toml:"worktree_dir"`    // default ".wk"; relative to Path or absolute
		BranchTemplate string            `toml:"branch_template"` // default "{number}"
		BaseBranch     string            `toml:"base_branch"`     // default "origin/main"
		Fetch          *bool             `toml:"fetch"`           // default true (nil => true)
		StartupCommand string            `toml:"startup_command"` // runs when connecting to a worktree that already existed
		CreateCommand  string            `toml:"create_command"`  // runs instead, on the connect that creates the worktree
		Icon           string            `toml:"icon"`
		Scripts        map[string]string `toml:"scripts"`
	}

	URLConfig struct {
		History        int    `toml:"history"`
		ExtraFilter    string `toml:"extra_filter"`
		PreviewCommand string `toml:"preview_command"`
		// NumberJump opens a numbered URL when its digit is typed alone in the
		// picker. A pointer so an absent key (on) is distinguishable from false.
		NumberJump *bool `toml:"number_jump"`
		// NumberJumpDelay is the grace period before a typed digit opens its
		// URL. Any duration string time.ParseDuration accepts.
		NumberJumpDelay string `toml:"number_jump_delay"`
	}

	// BrowserConfig configures reading the active browser tab's URL so
	// `sesh worktree connect --browser` can derive the target issue/PR.
	// macOS-only (osascript). An empty Application disables the feature.
	BrowserConfig struct {
		Application string `toml:"application"` // browser app name, e.g. "Helium"
		URLCommand  string `toml:"url_command"` // AppleScript fragment; default "URL of active tab of front window"
	}
)

func LegacySource(src string) string {
	switch src {
	case "running":
		return "tmux"
	case "pane":
		return "tmux-pane"
	}
	return src
}

func CanonicalSource(src string) string {
	switch strings.ToLower(src) {
	case "tmux":
		return "running"
	case "tmux-pane":
		return "pane"
	}
	return src
}

// SortGroups normalizes the raw sort_order into the groups the list is built
// from. Entries that are neither a source name nor a list of them are dropped:
// a malformed sort_order costs the ordering it asked for, never the sessions.
func (s SortOrder) SortGroups() []SortGroup {
	groups := make([]SortGroup, 0, len(s))
	for _, entry := range s {
		switch v := entry.(type) {
		case string:
			groups = append(groups, SortGroup{CanonicalSource(v)})
		case []string:
			if len(v) > 0 {
				group := make(SortGroup, len(v))
				for i, src := range v {
					group[i] = CanonicalSource(src)
				}
				groups = append(groups, group)
			}
		case []any:
			group := make(SortGroup, 0, len(v))
			for _, name := range v {
				if src, ok := name.(string); ok {
					group = append(group, CanonicalSource(src))
				}
			}
			if len(group) > 0 {
				groups = append(groups, group)
			}
		}
	}
	return groups
}

// WithDefaults returns c with its unset fields taken from defaults.
func (c WorktreeConfig) WithDefaults(defaults DefaultWorktreeConfig) WorktreeConfig {
	c.WorktreeDir = cmp.Or(c.WorktreeDir, defaults.WorktreeDir)
	c.BranchTemplate = cmp.Or(c.BranchTemplate, defaults.BranchTemplate)
	c.Fetch = cmp.Or(c.Fetch, defaults.Fetch)
	c.StartupCommand = cmp.Or(c.StartupCommand, defaults.StartupCommand)
	c.CreateCommand = cmp.Or(c.CreateCommand, defaults.CreateCommand)
	c.Icon = cmp.Or(c.Icon, defaults.Icon)
	return c
}

func (c WorktreeConfig) Root(repoPath string) string {
	dir := cmp.Or(c.WorktreeDir, ".wk")
	if filepath.IsAbs(dir) {
		return filepath.Clean(dir)
	}
	return filepath.Join(repoPath, dir)
}
