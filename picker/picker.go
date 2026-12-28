package picker

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2"
	"charm.land/glamour/v2/styles"
	"charm.land/lipgloss/v2"

	"github.com/joshmedeski/sesh/v2/cache"
	"github.com/joshmedeski/sesh/v2/forge"
	"github.com/joshmedeski/sesh/v2/home"
	"github.com/joshmedeski/sesh/v2/icon"
	"github.com/joshmedeski/sesh/v2/lister"
	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/mux"
	"github.com/joshmedeski/sesh/v2/previewer"
	"github.com/joshmedeski/sesh/v2/zoxide"
)

const (
	defaultPrompt              = "> "
	defaultPlaceholder         = "Filter sessions..."
	defaultWorktreePlaceholder = "Filter worktrees..."
	defaultURLPlaceholder      = "Filter URLs..."
	defaultScriptPlaceholder   = "Filter scripts..."
)

type PickerOptions struct {
	ShowIcons               *bool
	ShowWindows             *bool
	SeparatorAware          *bool
	Prompt                  *string
	Placeholder             *string
	Pointer                 *string
	DisableAliasAutoConnect *bool
	Preview                 *bool
	Query                   *string
	UpdateNotice            func() string
}

// WorktreePickerOptions overrides the configured defaults for a single
// invocation of the worktree picker. A nil field means "not overridden".
type WorktreePickerOptions struct {
	ShowIcons   *bool
	Prompt      *string
	Placeholder *string
	Pointer     *string
	Query       *string
	AutoRefresh *bool
}

type Picker interface {
	Pick(fetchFunc FetchFunc, opts PickerOptions) (string, error)
	// PickWorktree picks a worktree by issue number or title. The second return
	// is false when nothing was chosen — the picker was quit, or had no rows.
	PickWorktree(fetchFunc WorktreeFetchFunc, opts WorktreePickerOptions) (model.WorktreeEntry, bool, error)
	// PickURLs lists urls numbered in order and returns the ones chosen, or nil
	// when the picker was quit.
	PickURLs(urls []string, preview PreviewFunc) ([]string, error)
	// PickScript returns the chosen script, with an empty Name when the picker
	// was quit.
	PickScript(scripts []model.Script) (ScriptChoice, error)
}

type RealPicker struct {
	config    model.Config
	previewer previewer.Previewer
	// home expands the paths on [[session]] blocks so a configured icon can be
	// matched against the absolute path a session is listed with.
	home home.Home
	// wildcards matches a session path to a [[wildcard]] block, for icons
	// declared on a pattern rather than a single session.
	wildcards lister.WildcardFinder
	// zoxide is the frecency backend, reached only to remove an entry the user
	// confirmed removing from the picker.
	zoxide zoxide.Zoxide
	// mux is reached only to kill a live session the user confirmed killing
	// from the picker.
	mux mux.Mux
	// forges provides methods for determining forge drivers for repositories.
	forges forge.Resolver
	// refreshCache refetches the cached sources into the cache after a frecency
	// entry is removed. Nil when caching is off, which is also when there is
	// nothing to refresh.
	refreshCache CacheRefreshFunc
	issues       *cache.Namespace[forge.Issue]
}

// CacheRefreshFunc rewrites the session cache from live data. The picker calls
// it after removing a frecency entry: the cache is what the next launch reads,
// and without this it would list a directory the frecency backend has already
// forgotten until the entry aged out on its own.
type CacheRefreshFunc func()

func NewPicker(config model.Config, previewer previewer.Previewer, home home.Home, wildcards lister.WildcardFinder, zoxide zoxide.Zoxide, m mux.Mux, forges forge.Resolver, refreshCache CacheRefreshFunc, issues *cache.Namespace[forge.Issue]) Picker {
	return &RealPicker{
		config:       config,
		previewer:    previewer,
		home:         home,
		wildcards:    wildcards,
		zoxide:       zoxide,
		mux:          m,
		forges:       forges,
		refreshCache: refreshCache,
		issues:       issues,
	}
}

// removeEntry drops a path from the frecency backend and refreshes the cache
// behind it. The refresh is deliberately not part of the error: the entry is
// gone either way, and a cache that is briefly out of date is not a failed
// removal.
func (p *RealPicker) removeEntry(path string) error {
	if err := p.zoxide.Remove(path); err != nil {
		return err
	}
	if p.refreshCache != nil {
		p.refreshCache()
	}
	return nil
}

// killSession ends a live mux session, and refreshes the cache behind it when
// the cache holds mux sessions.
func (p *RealPicker) killSession(name string) error {
	killer, ok := p.mux.(mux.SessionKiller)
	if !ok {
		return fmt.Errorf("killing sessions is not supported on %s", p.mux.Name())
	}
	if _, err := killer.KillSession(name); err != nil {
		return err
	}
	if p.refreshCache != nil && p.config.CacheMultiplexer {
		p.refreshCache()
	}
	return nil
}

// buildAliases collects the aliases defined on [[session]] blocks, keyed by
// lowercased alias so lookups are case-insensitive. Duplicate aliases are
// rejected at config load, so last-one-wins here is unreachable in practice.
func buildAliases(sessions []model.SessionConfig) map[string]Alias {
	aliases := make(map[string]Alias)
	for _, session := range sessions {
		if session.Alias == "" || session.Name == "" {
			continue
		}
		aliases[strings.ToLower(session.Alias)] = Alias{
			Alias:       session.Alias,
			Target:      session.Name,
			AutoConnect: session.AliasAutoConnect,
		}
	}
	return aliases
}

// aliasAutoConnectDelay parses the configured delay, falling back to the
// default rather than failing the picker on a malformed value (the configurator
// already rejects those at load time).
func aliasAutoConnectDelay(configured string) time.Duration {
	if d, err := time.ParseDuration(configured); err == nil {
		return d
	}
	d, _ := time.ParseDuration(model.DefaultAliasAutoConnectDelay)
	return d
}

func numberJumpDelay(configured string) time.Duration {
	if d, err := time.ParseDuration(configured); err == nil {
		return d
	}
	d, _ := time.ParseDuration(model.DefaultNumberJumpDelay)
	return d
}

func worktreeResolver(config model.Config, h home.Home, forges forge.Resolver, issues *cache.Namespace[forge.Issue]) WorktreeFunc {
	if !config.Picker.ShowWorktreeTitles {
		return nil
	}
	return lister.WorktreeResolver(config, h, forges, issues)
}

// previewWidth resolves the percent of the terminal guaranteed to the preview
// pane, clamping rather than failing the picker on an out-of-range value (the
// JSON schema flags those in the editor, but nothing rejects them at load).
func previewWidth(configured int) int {
	if configured <= 0 {
		return model.DefaultPreviewWidth
	}
	if configured < model.MinPreviewWidth {
		return model.MinPreviewWidth
	}
	if configured > model.MaxPreviewWidth {
		return model.MaxPreviewWidth
	}
	return configured
}

// previewMinWidth resolves the narrowest terminal that still gets a preview
// pane. Zero means the key is absent.
func previewMinWidth(configured int) int {
	if configured <= 0 {
		return model.DefaultPreviewMinWidth
	}
	return configured
}

// previewBorder resolves the divider drawn between the list and the preview
// pane, falling back to the default on an empty or unrecognized value rather
// than failing the picker (the JSON schema flags those in the editor, but
// nothing rejects them at load).
func previewBorder(configured string) string {
	switch configured {
	case model.PreviewBorderNone, model.PreviewBorderLine, model.PreviewBorderThick, model.PreviewBorderDouble:
		return configured
	default:
		return model.DefaultPreviewBorder
	}
}

// aliasFilterPrefix resolves the sigil that enters alias-filter mode. A nil
// value means the key is absent (the configurator normally fills it in, but the
// picker can be constructed with a bare config), while an explicit empty string
// disables the mode.
func aliasFilterPrefix(configured *string) string {
	if configured == nil {
		return model.DefaultAliasFilterPrefix
	}
	return *configured
}

func (p *RealPicker) separatorAware(opts PickerOptions) bool {
	if opts.SeparatorAware != nil {
		return *opts.SeparatorAware
	}
	return p.config.SeparatorAware
}

func (p *RealPicker) Pick(fetchFunc FetchFunc, opts PickerOptions) (string, error) {
	showIcons := false
	if opts.ShowIcons != nil {
		showIcons = *opts.ShowIcons
	} else {
		showIcons = p.config.Picker.ShowIcons
	}

	showWindows := p.config.Picker.ShowWindows
	if opts.ShowWindows != nil {
		showWindows = *opts.ShowWindows
	}

	prompt := defaultPrompt
	if opts.Prompt != nil {
		prompt = *opts.Prompt
	} else if p.config.Picker.Prompt != "" {
		prompt = p.config.Picker.Prompt
	}

	placeholder := defaultPlaceholder
	if opts.Placeholder != nil {
		placeholder = *opts.Placeholder
	} else if p.config.Picker.Placeholder != "" {
		placeholder = p.config.Picker.Placeholder
	}

	pointer := model.DefaultPointer
	if opts.Pointer != nil {
		pointer = *opts.Pointer
	} else if p.config.Picker.Pointer != "" {
		pointer = p.config.Picker.Pointer
	}

	disableAliasAutoConnect := false
	if opts.DisableAliasAutoConnect != nil {
		disableAliasAutoConnect = *opts.DisableAliasAutoConnect
	}

	preview := p.config.Picker.Preview
	if opts.Preview != nil {
		preview = *opts.Preview
	}

	// A pre-filled query is per-invocation only: a configured default would
	// silently hide sessions on every launch.
	query := ""
	if opts.Query != nil {
		query = *opts.Query
	}

	// The model reaches the previewer through a function so the TUI stays
	// unaware of the package, mirroring how sessions arrive via FetchFunc.
	var previewFunc PreviewFunc
	if p.previewer != nil {
		previewFunc = p.previewer.Preview
	}

	// Removal reaches the backend the same way, so the TUI never learns what
	// the frecency backend is. A picker built without one leaves ctrl+x inert
	// rather than opening a dialog it can't act on.
	var removeFunc RemoveFunc
	if p.zoxide != nil {
		removeFunc = p.removeEntry
	}
	var killFunc KillFunc
	if _, ok := p.mux.(mux.SessionKiller); ok {
		killFunc = p.killSession
	}

	glyphs, err := icon.SourceGlyphs(p.config.Icons, p.config.SourceConfigs)
	if err != nil {
		return "", err
	}
	muxName := ""
	if p.mux != nil {
		muxName = p.mux.Name()
	}
	glyphs = glyphs.ForMux(muxName)

	m := New(fetchFunc, Options{
		Keys:                    p.config.Picker.Keys,
		ShowIcons:               showIcons,
		ShowWindows:             showWindows,
		SeparatorAware:          p.separatorAware(opts),
		Prompt:                  prompt,
		Placeholder:             placeholder,
		Pointer:                 pointer,
		Query:                   query,
		Aliases:                 buildAliases(p.config.SessionConfigs),
		AliasFilterPrefix:       aliasFilterPrefix(p.config.Picker.AliasFilterPrefix),
		AliasAutoConnectDelay:   aliasAutoConnectDelay(p.config.Picker.AliasAutoConnectDelay),
		DisableAliasAutoConnect: disableAliasAutoConnect,
		Icon:                    lister.IconResolver(p.config, p.home, p.wildcards),
		Worktree:                worktreeResolver(p.config, p.home, p.forges, p.issues),
		IconWidth:               iconColWidth(p.config),
		Glyphs:                  glyphs,
		Preview:                 preview,
		PreviewWidth:            previewWidth(p.config.Picker.PreviewWidth),
		PreviewMinWidth:         previewMinWidth(p.config.Picker.PreviewMinWidth),
		PreviewBorder:           p.config.Picker.PreviewBorder,
		PreviewFunc:             previewFunc,
		GroupSeparator:          p.config.Picker.GroupSeparator,
		Remove:                  removeFunc,
		Kill:                    killFunc,
		MuxName:                 muxName,
		UpdateNotice:            opts.UpdateNotice,
	})
	prog := tea.NewProgram(m)
	result, err := prog.Run()
	if err != nil {
		return "", fmt.Errorf("picker error: %w", err)
	}
	pickerModel, ok := result.(Model)
	if !ok {
		return "", errors.New("unexpected model type")
	}
	if pickerModel.LoadErr() != nil {
		return "", fmt.Errorf("couldn't list sessions: %w", pickerModel.LoadErr())
	}
	if pickerModel.Quit() {
		return "", nil
	}
	return pickerModel.Chosen(), nil
}

func (p *RealPicker) PickWorktree(fetchFunc WorktreeFetchFunc, opts WorktreePickerOptions) (model.WorktreeEntry, bool, error) {
	// The configured prompt and placeholder apply to both pickers: they say how
	// the user wants a filter input to look, which the kind of thing being
	// filtered doesn't change. Only the fallback placeholder differs, since the
	// session picker's would name the wrong thing.
	prompt := defaultPrompt
	if opts.Prompt != nil {
		prompt = *opts.Prompt
	} else if p.config.Picker.Prompt != "" {
		prompt = p.config.Picker.Prompt
	}

	placeholder := defaultWorktreePlaceholder
	if opts.Placeholder != nil {
		placeholder = *opts.Placeholder
	} else if p.config.Picker.Placeholder != "" {
		placeholder = p.config.Picker.Placeholder
	}

	pointer := model.DefaultPointer
	if opts.Pointer != nil {
		pointer = *opts.Pointer
	} else if p.config.Picker.Pointer != "" {
		pointer = p.config.Picker.Pointer
	}

	// A pre-filled query is per-invocation only: a configured default would
	// silently hide worktrees on every launch.
	query := ""
	if opts.Query != nil {
		query = *opts.Query
	}

	// show_icons is read as the statement that the font has nerd font glyphs,
	// which is what decides whether the badges get their half circles.
	showIcons := p.config.Picker.ShowIcons
	if opts.ShowIcons != nil {
		showIcons = *opts.ShowIcons
	}

	// Refreshing behind the cached rows is the default: the alternative is a
	// picker that shows a title edited yesterday as it was yesterday, and only
	// tells someone who already knew to press ctrl+r.
	autoRefresh := true
	if opts.AutoRefresh != nil {
		autoRefresh = *opts.AutoRefresh
	}

	m := NewWorktreeModel(fetchFunc, WorktreeOptions{
		Prompt:      prompt,
		Placeholder: placeholder,
		Pointer:     pointer,
		ShowIcons:   showIcons,
		Query:       query,
		AutoRefresh: autoRefresh,
	})
	prog := tea.NewProgram(m)
	result, err := prog.Run()
	if err != nil {
		return model.WorktreeEntry{}, false, fmt.Errorf("picker error: %w", err)
	}
	pickerModel, ok := result.(WorktreeModel)
	if !ok {
		return model.WorktreeEntry{}, false, errors.New("unexpected model type")
	}
	if pickerModel.LoadErr() != nil {
		return model.WorktreeEntry{}, false, fmt.Errorf("couldn't list worktrees: %w", pickerModel.LoadErr())
	}
	entry, picked := pickerModel.Chosen()
	return entry, picked, nil
}

func (p *RealPicker) PickURLs(urls []string, preview PreviewFunc) ([]string, error) {
	sessions := model.SeshSessions{Directory: make(map[string]model.SeshSession, len(urls))}
	for _, url := range urls {
		sessions.OrderedIndex = append(sessions.OrderedIndex, url)
		sessions.Directory[url] = model.SeshSession{Src: "url", Name: url}
	}
	fetch := func() (model.SeshSessions, error) { return sessions, nil }

	prompt := cmp.Or(p.config.Picker.Prompt, defaultPrompt)
	m := New(fetch, Options{
		Keys:                  p.config.Picker.Keys,
		Prompt:                prompt,
		Placeholder:           defaultURLPlaceholder,
		Pointer:               cmp.Or(p.config.Picker.Pointer, model.DefaultPointer),
		Preview:               preview != nil,
		PreviewWidth:          previewWidth(p.config.Picker.PreviewWidth),
		PreviewMinWidth:       previewMinWidth(p.config.Picker.PreviewMinWidth),
		PreviewBorder:         p.config.Picker.PreviewBorder,
		PreviewFunc:           preview,
		PreviewFormat:         markdownFormatter(markdownStyle()),
		MultiSelect:           true,
		Numbered:              true,
		NumberJump:            p.config.URL.NumberJump == nil || *p.config.URL.NumberJump,
		AliasAutoConnectDelay: numberJumpDelay(p.config.URL.NumberJumpDelay),
	})
	result, err := tea.NewProgram(m).Run()
	if err != nil {
		return nil, fmt.Errorf("picker error: %w", err)
	}
	pickerModel, ok := result.(Model)
	if !ok {
		return nil, errors.New("unexpected model type")
	}
	if pickerModel.Quit() {
		return nil, nil
	}
	return pickerModel.ChosenAll(), nil
}

// ScriptChoice is the script picked and the action that picked it:
// model.PickerKeep, model.PickerSwap, model.PickerSwapKeep, or "" for accept.
type ScriptChoice struct {
	Name   string
	Action string
}

func scriptSessions(scripts []model.Script) model.SeshSessions {
	sessions := model.SeshSessions{Directory: make(map[string]model.SeshSession, len(scripts))}
	for _, s := range scripts {
		sessions.OrderedIndex = append(sessions.OrderedIndex, s.Name)
		sessions.Directory[s.Name] = model.SeshSession{Src: "script", Name: s.Name, Worktree: &model.WorktreeInfo{Title: s.Description}}
	}
	return sessions
}

func (p *RealPicker) PickScript(scripts []model.Script) (ScriptChoice, error) {
	sessions := scriptSessions(scripts)
	fetch := func() (model.SeshSessions, error) { return sessions, nil }

	m := New(fetch, Options{
		Keys:                  p.config.Picker.Keys,
		Prompt:                cmp.Or(p.config.Picker.Prompt, defaultPrompt),
		Placeholder:           defaultScriptPlaceholder,
		Pointer:               cmp.Or(p.config.Picker.Pointer, model.DefaultPointer),
		Numbered:              true,
		NumberJump:            true,
		AliasAutoConnectDelay: numberJumpDelay(""),
		ScriptActions:         true,
	})
	result, err := tea.NewProgram(m).Run()
	if err != nil {
		return ScriptChoice{}, fmt.Errorf("picker error: %w", err)
	}
	pickerModel, ok := result.(Model)
	if !ok {
		return ScriptChoice{}, errors.New("unexpected model type")
	}
	if pickerModel.Quit() {
		return ScriptChoice{}, nil
	}
	return ScriptChoice{Name: pickerModel.Chosen(), Action: pickerModel.Action()}, nil
}

func markdownStyle() string {
	if lipgloss.HasDarkBackground(os.Stdin, os.Stdout) {
		return styles.DarkStyle
	}
	return styles.LightStyle
}

func markdownFormatter(style string) func(string, int) string {
	return func(content string, width int) string {
		r, err := glamour.NewTermRenderer(glamour.WithStandardStyle(style), glamour.WithWordWrap(width))
		if err != nil {
			return content
		}
		out, err := r.Render(content)
		if err != nil {
			return content
		}
		return out
	}
}
