package lister

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/mux"
)

func muxKey(name string) string {
	return fmt.Sprintf("running:%s", name)
}

// aliasesByName builds a map from configured session name to its alias.
func aliasesByName(config model.Config) map[string]string {
	aliases := make(map[string]string)
	for _, session := range config.SessionConfigs {
		if session.Alias != "" && session.Name != "" {
			aliases[session.Name] = session.Alias
		}
	}
	return aliases
}

// muxToSesh maps a tmux session onto a SeshSession, copying the time fields
// nil-safely so the two models never alias mutable pointers. If the tmux
// session shares a name with a configured session that has an alias, the alias
// is copied over.
func muxToSesh(session *model.MuxSession, aliases map[string]string) model.SeshSession {
	return model.SeshSession{
		Src:          "running",
		Name:         session.Name,
		Alias:        aliases[session.Name],
		Path:         session.Path,
		Attached:     session.Attached,
		Windows:      session.Windows,
		Created:      cloneTime(session.Created),
		LastAttached: cloneTime(session.LastAttached),
		Activity:     cloneTime(session.Activity),
		Alerts:       session.Alerts,
	}
}

// cloneTime returns a fresh copy of t, or nil when t is nil.
func cloneTime(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	c := *t
	return &c
}

func listMux(l *RealLister) (model.SeshSessions, error) {
	return muxSessionsToSesh(l, l.mux.ListSessions)
}

func listMuxFor(l *RealLister, target string) (model.SeshSessions, error) {
	targeted, ok := l.mux.(mux.TargetedLister)
	if !ok {
		return listMux(l)
	}
	return muxSessionsToSesh(l, func() ([]*model.MuxSession, error) {
		return targeted.ListSessionsFor(target)
	})
}

func muxSessionsToSesh(l *RealLister, list func() ([]*model.MuxSession, error)) (model.SeshSessions, error) {
	tmuxSessions, err := list()
	if err != nil {
		return model.SeshSessions{}, fmt.Errorf("couldn't list tmux sessions: %q", err)
	}

	aliases := aliasesByName(l.config)
	directory := make(map[string]model.SeshSession)
	orderedIndex := []string{}

	for _, session := range tmuxSessions {
		key := muxKey(session.Name)
		orderedIndex = append(orderedIndex, key)
		directory[key] = muxToSesh(session, aliases)
	}

	return model.SeshSessions{
		Directory:    directory,
		OrderedIndex: orderedIndex,
	}, nil
}

// muxWindowNames fetches the window names of every live tmux session in a
// single tmux call. Failures are non-fatal: the picker simply renders sessions
// without their window names.
func muxWindowNames(l *RealLister) map[string][]string {
	windowNames, err := l.mux.ListAllWindowNames(l.config.Picker.WindowNameFormat)
	if err != nil {
		return nil
	}
	return windowNames
}

// attachWindowNames fills in WindowNames for tmux sessions from a session name
// keyed map. Sessions from other sources keep whatever they already have.
func attachWindowNames(sessions model.SeshSessions, windowNames map[string][]string) {
	if len(windowNames) == 0 {
		return
	}
	for _, key := range sessions.OrderedIndex {
		session, ok := sessions.Directory[key]
		if !ok || session.Src != "running" {
			continue
		}
		if names, ok := windowNames[session.Name]; ok {
			session.WindowNames = names
			sessions.Directory[key] = session
		}
	}
}

func (l *RealLister) FindMuxSession(name string) (model.SeshSession, bool) {
	sessions, err := listMuxFor(l, name)
	if err != nil {
		return model.SeshSession{}, false
	}
	key := muxKey(name)
	if session, exists := sessions.Directory[key]; exists {
		return session, exists
	} else {
		return model.SeshSession{}, false
	}
}

// FindMuxSessionByBase finds a live tmux session for a namer-produced base
// name. It prefers an exact name match; failing that it returns the first
// session whose name is the base followed by the enrichment separator
// (e.g. "base — issue title"). A base containing "." also matches a session
// created before dots were allowed, when "." was converted to "_".
func (l *RealLister) FindMuxSessionByBase(base string) (model.SeshSession, bool) {
	sessions, err := listMuxFor(l, base)
	if err != nil {
		return model.SeshSession{}, false
	}
	if session, exists := findByBase(sessions, base); exists {
		return session, true
	}
	if strings.Contains(base, ".") {
		return findByBase(sessions, strings.ReplaceAll(base, ".", "_"))
	}
	return model.SeshSession{}, false
}

func findByBase(sessions model.SeshSessions, base string) (model.SeshSession, bool) {
	if session, exists := sessions.Directory[muxKey(base)]; exists {
		return session, true
	}
	prefix := base + model.SessionNameSeparator
	for _, key := range sessions.OrderedIndex {
		session := sessions.Directory[key]
		if strings.HasPrefix(session.Name, prefix) {
			return session, true
		}
	}
	return model.SeshSession{}, false
}

// FindMuxSessionByPath finds the most recently used live session on this
// machine whose directory is path, whatever the session is called. Sessions
// named in the config are skipped, since their names were chosen on purpose.
// On a mux.PanePathFollower the current session is skipped too: its path only
// says where the user has cd'd to.
func (l *RealLister) FindMuxSessionByPath(path string) (model.SeshSession, bool) {
	target, err := os.Stat(path)
	if err != nil {
		return model.SeshSession{}, false
	}
	sessions, err := listMuxFor(l, "")
	if err != nil {
		return model.SeshSession{}, false
	}
	_, pathFollowsPane := l.mux.(mux.PanePathFollower)
	skipCurrent := pathFollowsPane && l.mux.IsAttached()
	current := ""
	if skipCurrent {
		current = currentSessionName(l.mux)
	}
	for _, key := range sessions.OrderedIndex {
		session := sessions.Directory[key]
		if session.Path == "" || l.isConfigured(session.Name) {
			continue
		}
		if skipCurrent && (session.Name == current || current == "" && session.Attached != 0) {
			continue
		}
		if info, err := os.Stat(session.Path); err == nil && os.SameFile(target, info) {
			return session, true
		}
	}
	return model.SeshSession{}, false
}

func (l *RealLister) isConfigured(name string) bool {
	return slices.ContainsFunc(l.config.SessionConfigs, func(session model.SessionConfig) bool {
		return session.Name == name
	})
}

func (l *RealLister) GetLastMuxSession() (model.SeshSession, bool) {
	sessions, err := listMux(l)
	if err != nil {
		return model.SeshSession{}, false
	}

	filtered := sessions.OrderedIndex
	if len(l.config.Blacklist) > 0 {
		compiled := compileBlacklist(l.config.Blacklist)
		filtered = make([]string, 0, len(sessions.OrderedIndex))
		for _, index := range sessions.OrderedIndex {
			session := sessions.Directory[index]
			if !isBlacklisted(compiled, session.Name) {
				filtered = append(filtered, index)
			}
		}
	}

	if _, stale := l.mux.(mux.StaleSessionOrderer); stale {
		current := muxKey(currentSessionName(l.mux))
		if _, found := sessions.Directory[current]; found {
			for _, index := range filtered {
				if index != current {
					return sessions.Directory[index], true
				}
			}
			return model.SeshSession{}, false
		}
	}

	if len(filtered) < 2 {
		return model.SeshSession{}, false
	}
	secondSessionIndex := filtered[1]
	return sessions.Directory[secondSessionIndex], true
}

func (l *RealLister) GetAttachedMuxSession() (model.SeshSession, bool) {
	return GetAttachedMuxSession(l)
}

func GetAttachedMuxSession(l *RealLister) (model.SeshSession, bool) {
	tmuxSessions, err := l.mux.ListSessions()
	if err != nil {
		return model.SeshSession{}, false
	}
	aliases := aliasesByName(l.config)
	if current := currentSessionName(l.mux); current != "" {
		for _, session := range tmuxSessions {
			if session.Name == current {
				return muxToSesh(session, aliases), true
			}
		}
	}
	for _, session := range tmuxSessions {
		if session.Attached != 0 {
			return muxToSesh(session, aliases), true
		}
	}
	return model.SeshSession{}, false
}

func currentSessionName(m mux.Mux) string {
	getter, ok := m.(mux.CurrentSessionGetter)
	if !ok || !m.IsAttached() {
		return ""
	}
	name, err := getter.GetCurrentSession()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(name)
}
