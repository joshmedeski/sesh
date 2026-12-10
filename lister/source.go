package lister

import (
	"context"
	"encoding/json"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/joshmedeski/sesh/v2/model"
)

const sourceListTimeout = 5 * time.Second

// SourceSet is the custom sources the lister knows about. Enabled sources are
// listed and connected to. Disabled ones are known names that list nothing, so
// asking for one by name is not an error.
type SourceSet struct {
	Enabled  []model.SourceConfig
	Disabled []string
}

// ResolveSources merges the built-in sources with the configured ones and
// enables those that run under muxName. A built-in is also disabled when its
// command is not on the PATH.
func ResolveSources(configured []model.SourceConfig, muxName string, lookPath func(string) (string, error)) SourceSet {
	var set SourceSet
	for _, src := range model.Sources(configured) {
		builtin := !slices.ContainsFunc(configured, func(c model.SourceConfig) bool { return c.Name == src.Name })
		enabled := src.Mux == "" || src.Mux == muxName
		if enabled && builtin {
			_, err := lookPath(src.Name)
			enabled = err == nil
		}
		if enabled {
			set.Enabled = append(set.Enabled, src)
		} else {
			set.Disabled = append(set.Disabled, src.Name)
		}
	}
	return set
}

func (s SourceSet) names() []string {
	names := make([]string, len(s.Enabled))
	for i, src := range s.Enabled {
		names[i] = src.Name
	}
	return names
}

func sourceKey(source, name string) string {
	return source + ":" + name
}

func emptySessions() model.SeshSessions {
	return model.SeshSessions{Directory: make(model.SeshSessionMap), OrderedIndex: []string{}}
}

func listNothing(*RealLister) (model.SeshSessions, error) {
	return emptySessions(), nil
}

func (l *RealLister) strategy(name string) (srcStrategy, bool) {
	if s, ok := srcStrategies[model.Src(name)]; ok {
		return s, true
	}
	for _, src := range l.sources.Enabled {
		if src.Name == name {
			return func(l *RealLister) (model.SeshSessions, error) { return l.listSource(src), nil }, true
		}
	}
	if slices.Contains(l.sources.Disabled, name) {
		return listNothing, true
	}
	return nil, false
}

func (l *RealLister) isEnabled(name string) bool {
	if _, core := srcStrategies[model.Src(name)]; core {
		return true
	}
	return slices.Contains(l.sources.names(), name)
}

// CustomSources returns the names of the enabled custom sources in config order.
func (l *RealLister) CustomSources() []string {
	return l.sources.names()
}

func (l *RealLister) listSource(src model.SourceConfig) model.SeshSessions {
	ctx, cancel := context.WithTimeout(context.Background(), sourceListTimeout)
	defer cancel()
	out, err := l.shell.ShellCmdContext(ctx, src.ListCommand, nil)
	if err != nil {
		slog.Warn("source: list_command failed", "source", src.Name, "error", err)
		return emptySessions()
	}
	return l.parseSourceOutput(src.Name, out)
}

type sourceRow struct {
	name string
	path string
}

func parseSourceRows(out string) []sourceRow {
	var objects []map[string]any
	if err := json.Unmarshal([]byte(out), &objects); err == nil {
		rows := make([]sourceRow, 0, len(objects))
		for _, object := range objects {
			name, _ := object["name"].(string)
			path, _ := object["path"].(string)
			rows = append(rows, sourceRow{name: name, path: path})
		}
		return rows
	}
	var rows []sourceRow
	for line := range strings.Lines(out) {
		rows = append(rows, sourceRow{name: strings.TrimSpace(line)})
	}
	return rows
}

func (l *RealLister) parseSourceOutput(source, out string) model.SeshSessions {
	sessions := emptySessions()
	for _, row := range parseSourceRows(out) {
		if row.name == "" {
			continue
		}
		key := sourceKey(source, row.name)
		if _, seen := sessions.Directory[key]; seen {
			continue
		}
		path := row.path
		if path != "" {
			if expanded, err := l.home.ExpandPath(path); err == nil {
				path = expanded
			}
		}
		sessions.OrderedIndex = append(sessions.OrderedIndex, key)
		sessions.Directory[key] = model.SeshSession{Src: model.Src(source), Name: row.name, Path: path}
	}
	return sessions
}

func (l *RealLister) FindSourceSession(name string) (model.SeshSession, bool) {
	sources := l.sources.names()
	if len(sources) == 0 {
		return model.SeshSession{}, false
	}
	results, _ := l.ListSources(sources)
	return findSourceSession(results, sources, name)
}

func findSourceSession(results SourceResults, sources []string, name string) (model.SeshSession, bool) {
	for _, src := range sources {
		if session, ok := results[src].Directory[sourceKey(src, name)]; ok {
			return session, true
		}
	}
	return model.SeshSession{}, false
}
