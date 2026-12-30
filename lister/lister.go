package lister

import (
	"sync"

	"github.com/joshmedeski/sesh/v2/cache"
	"github.com/joshmedeski/sesh/v2/forge"
	"github.com/joshmedeski/sesh/v2/formatter"
	"github.com/joshmedeski/sesh/v2/home"
	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/mux"
	"github.com/joshmedeski/sesh/v2/shell"
	"github.com/joshmedeski/sesh/v2/zoxide"
)

type Lister interface {
	List(opts ListOptions) (model.SeshSessions, error)
	ListPanes() (model.SeshSessions, error)
	FindMuxSession(name string) (model.SeshSession, bool)
	FindMuxSessionByBase(base string) (model.SeshSession, bool)
	FindMuxSessionByPath(path string) (model.SeshSession, bool)
	GetAttachedMuxSession() (model.SeshSession, bool)
	GetLastMuxSession() (model.SeshSession, bool)
	FindConfigSession(name string) (model.SeshSession, bool)
	FindConfigWildcard(path string) (model.WildcardConfig, bool)
	FindZoxideSession(name string) (model.SeshSession, bool)
	FindSourceSession(name string) (model.SeshSession, bool)
	Format(sessions model.SeshSessions, opts ListOptions) (model.SeshSessions, error)
}

// SourceResults holds what individual sources returned, keyed by source name
// ("running", "config", "zoxide", "pane", or a custom source).
type SourceResults map[string]model.SeshSessions

// SourceLister is a Lister that can fetch sources one by one and assemble a
// list from sources fetched earlier. A caller that keeps some sources in a
// cache uses it to list the others live.
type SourceLister interface {
	Lister
	// ListSources fetches the named sources concurrently.
	ListSources(sources []string) (SourceResults, error)
	// ListWith is List where every requested source that is a key of fetched
	// is taken from fetched instead of being fetched.
	ListWith(opts ListOptions, fetched SourceResults) (model.SeshSessions, error)
	// RequestedSources is the sources opts ask for, in list order.
	RequestedSources(opts ListOptions) []string
	// CustomSources is the enabled custom sources in config order.
	CustomSources() []string
}

type RealLister struct {
	config    model.Config
	home      home.Home
	mux       mux.Mux
	zoxide    zoxide.Zoxide
	shell     shell.Shell
	sources   SourceSet
	formatter formatter.Formatter
	forges    forge.Resolver
	issues    *cache.Namespace[forge.Issue]

	// wildcards caches config.WildcardConfigs with their patterns expanded, so
	// resolving a wildcard for every session in a list expands each pattern
	// once. See expandedWildcards.
	wildcardsOnce sync.Once
	wildcards     []expandedWildcard
}

func NewLister(
	config model.Config,
	home home.Home,
	m mux.Mux,
	zoxide zoxide.Zoxide,
	sh shell.Shell,
	sources SourceSet,
	formatter formatter.Formatter,
	forges forge.Resolver,
	issues *cache.Namespace[forge.Issue],
) SourceLister {
	return &RealLister{
		config:    config,
		home:      home,
		mux:       m,
		zoxide:    zoxide,
		shell:     sh,
		sources:   sources,
		formatter: formatter,
		forges:    forges,
		issues:    issues,
	}
}
