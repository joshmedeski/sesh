package lister

import (
	"cmp"
	"fmt"
	"slices"
	"sync"

	"github.com/joshmedeski/sesh/v2/model"
)

type (
	ListOptions struct {
		Config         bool
		HideAttached   bool
		Icons          bool
		NoColor        bool
		Json           bool
		Running        bool
		Zoxide         bool
		Sources        []string
		HideDuplicates bool
		Panes          bool
		Blacklisted    bool
		Format         string
		FormatSet      bool
		IconExcludes   []string
		SortOrder      model.SortOrder
	}
	srcStrategy func(*RealLister) (model.SeshSessions, error)
)

type strategyResult struct {
	source   string
	sessions model.SeshSessions
	err      error
}

var srcStrategies = map[string]srcStrategy{
	"running": listMux,
	"config":  listConfig,
	"zoxide":  listZoxide,
	"pane":    listPanes,
}

// ListSources runs the strategies of the named sources concurrently. A name
// that is not a source fails the call before any strategy starts.
func (l *RealLister) ListSources(sources []string) (SourceResults, error) {
	strategies := make(map[string]srcStrategy, len(sources))
	for _, src := range sources {
		strategy, ok := l.strategy(src)
		if !ok {
			return nil, fmt.Errorf("unknown source %q", src)
		}
		strategies[src] = strategy
	}

	resultsChan := make(chan strategyResult, len(sources))
	var wg sync.WaitGroup
	for _, src := range sources {
		wg.Add(1)
		go func(s string) {
			defer wg.Done()
			sessions, err := strategies[s](l)
			resultsChan <- strategyResult{source: s, sessions: sessions, err: err}
		}(src)
	}
	wg.Wait()
	close(resultsChan)

	results := make(SourceResults, len(sources))
	for res := range resultsChan {
		if res.err != nil {
			return nil, res.err
		}
		results[res.source] = res.sessions
	}
	return results, nil
}

func (l *RealLister) List(opts ListOptions) (model.SeshSessions, error) {
	return l.ListWith(opts, nil)
}

// ListWith lists the sources opts request. A requested source that is a key of
// fetched is taken from there, even when its result is empty; the others are
// fetched. Keys of fetched that opts do not request are never read, so a result
// fetched for one view cannot leak into the ordering of another.
func (l *RealLister) ListWith(opts ListOptions, fetched SourceResults) (model.SeshSessions, error) {
	fullDirectory := make(model.SeshSessionMap)
	fullOrderedIndex := make([]string, 0)

	sortOrder := l.config.SortOrder
	if opts.SortOrder != nil {
		sortOrder = opts.SortOrder
	}
	srcGroups := groupSources(l.RequestedSources(opts), sortOrder)
	srcsOrderedIndex := slices.Concat(srcGroups...)

	var missing []string
	for _, src := range srcsOrderedIndex {
		if _, ok := fetched[src]; !ok {
			missing = append(missing, src)
		}
	}

	// Window names are display-only and fetched once for all sessions, in
	// parallel with the source strategies, so they never cost a tmux call per
	// session.
	var windowNames map[string][]string
	var windowsWg sync.WaitGroup
	if l.config.Picker.ShowWindows && slices.Contains(srcsOrderedIndex, "running") {
		windowsWg.Add(1)
		go func() {
			defer windowsWg.Done()
			windowNames = muxWindowNames(l)
		}()
	}

	fetchedNow, err := l.ListSources(missing)
	// The window name lookup must not outlive the call, whether or not a
	// source failed.
	windowsWg.Wait()
	if err != nil {
		return model.SeshSessions{}, err
	}

	// Collect results into a map for easy lookup
	resultsMap := make(map[string]model.SeshSessions)
	for _, src := range srcsOrderedIndex {
		if sessions, ok := fetched[src]; ok {
			resultsMap[src] = sessions
		} else {
			resultsMap[src] = fetchedNow[src]
		}
	}

	// The directory is filled first so a merged group can look a session up by
	// key while it orders the group.
	for _, src := range srcsOrderedIndex {
		sessions := resultsMap[src]
		for _, i := range sessions.OrderedIndex {
			fullDirectory[i] = sessions.Directory[i]
		}
	}

	scores := zoxideScores(resultsMap["zoxide"])
	for group, sources := range srcGroups {
		for _, key := range groupOrder(sources, resultsMap, fullDirectory, scores) {
			session := fullDirectory[key]
			session.Group = group
			fullDirectory[key] = session
			fullOrderedIndex = append(fullOrderedIndex, key)
		}
	}

	if len(l.config.Blacklist) > 0 || opts.Blacklisted {
		compiled := compileBlacklist(l.config.Blacklist)
		filteredIndex := make([]string, 0, len(fullOrderedIndex))
		filteredDirectory := make(model.SeshSessionMap)
		for _, index := range fullOrderedIndex {
			session := fullDirectory[index]
			if isBlacklisted(compiled, session.Name) == opts.Blacklisted {
				filteredIndex = append(filteredIndex, index)
				filteredDirectory[index] = session
			}
		}
		fullOrderedIndex = filteredIndex
		fullDirectory = filteredDirectory
	}

	if opts.HideAttached {
		if attached, ok := l.attachedSession(fetched); ok {
			fullOrderedIndex = slices.DeleteFunc(fullOrderedIndex, func(index string) bool {
				s := fullDirectory[index]
				if s.Src == "running" {
					return s.Name == attached.Name
				}
				return opts.HideDuplicates && s.Src == "zoxide" && s.Path == attached.Path
			})
		}
	}

	if opts.HideDuplicates {
		fullOrderedIndex = applyDedup(model.SeshSessions{
			OrderedIndex: fullOrderedIndex,
			Directory:    fullDirectory,
		})
	}

	sessions := model.SeshSessions{
		OrderedIndex: fullOrderedIndex,
		Directory:    fullDirectory,
	}
	attachWindowNames(sessions, windowNames)

	return l.Format(sessions, opts)
}

// attachedSession finds the attached session in fetched, or asks the mux when
// fetched holds no mux sessions.
func (l *RealLister) attachedSession(fetched SourceResults) (model.SeshSession, bool) {
	running, ok := fetched["running"]
	if !ok {
		return GetAttachedMuxSession(l)
	}
	for _, key := range running.OrderedIndex {
		if session := running.Directory[key]; session.Attached != 0 {
			return session, true
		}
	}
	return model.SeshSession{}, false
}

// groupOrder lays out one sort_order group's sessions. A group of one keeps the
// order its source returned. A merged group is reordered by zoxide score,
// highest first, so the block reads as "what am I working on right now" rather
// than "which source did this come from".
func groupOrder(sources []string, results map[string]model.SeshSessions, directory model.SeshSessionMap, scores map[string]float64) []string {
	index := make([]string, 0)
	for _, src := range sources {
		index = append(index, results[src].OrderedIndex...)
	}
	if len(sources) < 2 {
		return index
	}
	// Stable, so the sessions zoxide has never seen keep their source order
	// behind the scored ones instead of being shuffled among themselves.
	slices.SortStableFunc(index, func(a, b string) int {
		return cmp.Compare(sessionScore(directory[b], scores), sessionScore(directory[a], scores))
	})
	return index
}

// zoxideScores indexes the scores already fetched for the zoxide source by
// path, so scoring the other sources in a merged group costs no extra lookups.
func zoxideScores(sessions model.SeshSessions) map[string]float64 {
	scores := make(map[string]float64, len(sessions.OrderedIndex))
	for _, key := range sessions.OrderedIndex {
		session := sessions.Directory[key]
		scores[session.Path] = session.Score
	}
	return scores
}

// sessionScore is the score a session sorts by inside a merged group: its own
// when it came from zoxide, otherwise whatever zoxide has for its path. A path
// zoxide has never seen scores 0 and trails the group, which is the point —
// somewhere never actually visited doesn't belong at the top of a frecency
// ordered list.
func sessionScore(session model.SeshSession, scores map[string]float64) float64 {
	if session.Score != 0 {
		return session.Score
	}
	return scores[session.Path]
}
