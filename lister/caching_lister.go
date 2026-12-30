package lister

import (
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/joshmedeski/sesh/v2/cache"
	"github.com/joshmedeski/sesh/v2/model"
)

const softTTL = 5 * time.Second

func (cl *CachingLister) cachedSources() []string {
	sources := cl.inner.CustomSources()
	if !cl.liveZoxide {
		sources = append(sources, "zoxide")
	}
	if cl.cacheMux {
		sources = append(sources, "running")
	}
	return sources
}

// CachingLister wraps a SourceLister with stale-while-revalidate caching of the
// slow sources. It implements Lister: List serves the slow sources from the
// cache and lists everything else live, and all other methods delegate to the
// inner lister.
type CachingLister struct {
	inner      SourceLister
	cache      cache.Cache
	wg         sync.WaitGroup
	skipRead   bool
	cacheMux   bool
	liveZoxide bool
	detached   func()
}

// NewCachingLister creates a CachingLister that decorates inner with file-based caching.
func NewCachingLister(inner SourceLister, c cache.Cache) *CachingLister {
	return &CachingLister{inner: inner, cache: c}
}

// List implements Lister. The cached sources come from the cache when it can be
// read, and a cache older than the soft TTL triggers a background refresh. The
// inner lister assembles the list, so source order, blacklist, HideAttached,
// HideDuplicates and formatting are exactly those of an uncached list.
func (cl *CachingLister) List(opts ListOptions) (model.SeshSessions, error) {
	// A list that shows no cached source has nothing to read from the cache,
	// and its result must not depend on whether the slow sources work.
	if !cl.requestsCachedSource(opts) {
		if cl.skipRead {
			cl.RefreshCache()
		}
		return cl.inner.ListWith(opts, nil)
	}

	if cl.skipRead {
		slog.Debug("cache: read skipped")
		return cl.listLive(opts)
	}

	cached, err := cl.cache.Read()
	if err == nil {
		age := time.Since(cached.Timestamp)
		if age < softTTL {
			slog.Debug("cache: hit (fresh)", "age", age)
		} else {
			// Stale -- use it now but revalidate in background
			slog.Debug("cache: hit (stale, revalidating)", "age", age)
			cl.RefreshCache()
		}
		return cl.inner.ListWith(opts, splitBySource(cached.Sessions, cl.cachedSources()))
	}

	// Cold start -- fetch synchronously
	slog.Debug("cache: miss (cold start)")
	return cl.listLive(opts)
}

// listLive fetches the cached sources, writes them to the cache and lists with them.
func (cl *CachingLister) listLive(opts ListOptions) (model.SeshSessions, error) {
	fetched, err := cl.fetchAndStore()
	if err != nil {
		if cl.requestsEveryCachedSource(opts) {
			return model.SeshSessions{}, err
		}
		// The failing source may not be one this list shows. The uncached list
		// decides: it fails only when a source it needs fails. A cached source
		// the list does show is fetched a second time there, which only happens
		// while a cached source fails.
		slog.Debug("cache: fetching the cached sources failed, listing uncached", "error", err)
		return cl.inner.ListWith(opts, nil)
	}
	return cl.inner.ListWith(opts, fetched)
}

// fetchAndStore fetches the cached sources and writes them to the cache under
// the cache lock.
func (cl *CachingLister) fetchAndStore() (SourceResults, error) {
	if unlock, err := cl.cache.Lock(); err != nil {
		slog.Warn("cache: lock failed", "error", err)
	} else {
		defer unlock()
	}
	cachedSources := cl.cachedSources()
	fetched, err := cl.inner.ListSources(cachedSources)
	if err != nil {
		return nil, err
	}
	if err := cl.cache.Write(flatten(fetched, cachedSources)); err != nil {
		slog.Warn("cache: write failed", "error", err)
	}
	return fetched, nil
}

// CacheMux makes the cache also hold the multiplexer's sessions.
func (cl *CachingLister) CacheMux() {
	cl.cacheMux = true
}

// ListZoxideLive leaves zoxide out of the cache, for the built-in frecency
// store, which is a file read and as fast as the cache itself.
func (cl *CachingLister) ListZoxideLive() {
	cl.liveZoxide = true
}

// SkipRead makes List always fetch live data, still writing it to the cache.
func (cl *CachingLister) SkipRead() {
	cl.skipRead = true
}

// requestsCachedSource reports whether opts ask for any cached source.
func (cl *CachingLister) requestsCachedSource(opts ListOptions) bool {
	cachedSources := cl.cachedSources()
	return slices.ContainsFunc(cl.inner.RequestedSources(opts), func(src string) bool {
		return slices.Contains(cachedSources, src)
	})
}

// requestsEveryCachedSource reports whether opts ask for all of the cached sources.
func (cl *CachingLister) requestsEveryCachedSource(opts ListOptions) bool {
	requested := cl.inner.RequestedSources(opts)
	return !slices.ContainsFunc(cl.cachedSources(), func(src string) bool {
		return !slices.Contains(requested, src)
	})
}

// flatten joins the results of the cached sources into the one list the cache
// stores, in cachedSources order.
func flatten(fetched SourceResults, cachedSources []string) model.SeshSessions {
	flat := model.SeshSessions{
		OrderedIndex: make([]string, 0),
		Directory:    make(model.SeshSessionMap),
	}
	for _, src := range cachedSources {
		for _, key := range fetched[src].OrderedIndex {
			flat.OrderedIndex = append(flat.OrderedIndex, key)
			flat.Directory[key] = fetched[src].Directory[key]
		}
	}
	return flat
}

// splitBySource is the inverse of flatten. Every cached source gets a result,
// empty when the cache holds no row for it, so that an empty source counts as
// fetched. Rows of any other source are dropped.
func splitBySource(stored model.SeshSessions, cachedSources []string) SourceResults {
	results := make(SourceResults, len(cachedSources))
	for _, src := range cachedSources {
		results[src] = model.SeshSessions{
			OrderedIndex: make([]string, 0),
			Directory:    make(model.SeshSessionMap),
		}
	}
	for _, key := range stored.OrderedIndex {
		session, ok := stored.Directory[key]
		if !ok {
			continue
		}
		result, cachedSource := results[session.Src]
		if !cachedSource {
			continue
		}
		result.OrderedIndex = append(result.OrderedIndex, key)
		result.Directory[key] = session
		results[session.Src] = result
	}
	return results
}

// revalidate fetches the cached sources and writes them to the cache.
func (cl *CachingLister) revalidate() {
	if _, err := cl.fetchAndStore(); err != nil {
		slog.Warn("cache: background revalidation fetch failed", "error", err)
	}
}

// RefreshDetached makes RefreshCache call refresh instead of fetching in a
// goroutine, so a refresh can outlive the process and never delays its exit.
func (cl *CachingLister) RefreshDetached(refresh func()) {
	cl.detached = refresh
}

// Refresh fetches the cached sources and writes them to the cache before it
// returns.
func (cl *CachingLister) Refresh() {
	cl.revalidate()
}

// RefreshCache fetches the cached sources and writes them to the cache in the
// background. It never reads the cache. Without RefreshDetached, call Wait
// before process exit.
func (cl *CachingLister) RefreshCache() {
	if cl.detached != nil {
		cl.detached()
		return
	}
	cl.wg.Add(1)
	go func() {
		defer cl.wg.Done()
		cl.revalidate()
	}()
}

// Wait blocks until all background refresh goroutines have completed.
// Call this before process exit to avoid truncated cache writes.
func (cl *CachingLister) Wait() {
	cl.wg.Wait()
}

// --- Delegate all other Lister methods to inner ---

func (cl *CachingLister) Format(sessions model.SeshSessions, opts ListOptions) (model.SeshSessions, error) {
	return cl.inner.Format(sessions, opts)
}

func (cl *CachingLister) ListPanes() (model.SeshSessions, error) {
	return cl.inner.ListPanes()
}

func (cl *CachingLister) FindMuxSession(name string) (model.SeshSession, bool) {
	return cl.inner.FindMuxSession(name)
}

func (cl *CachingLister) FindMuxSessionByBase(base string) (model.SeshSession, bool) {
	return cl.inner.FindMuxSessionByBase(base)
}

func (cl *CachingLister) FindMuxSessionByPath(path string) (model.SeshSession, bool) {
	return cl.inner.FindMuxSessionByPath(path)
}

func (cl *CachingLister) GetAttachedMuxSession() (model.SeshSession, bool) {
	return cl.inner.GetAttachedMuxSession()
}

func (cl *CachingLister) GetLastMuxSession() (model.SeshSession, bool) {
	return cl.inner.GetLastMuxSession()
}

func (cl *CachingLister) FindConfigSession(name string) (model.SeshSession, bool) {
	return cl.inner.FindConfigSession(name)
}

func (cl *CachingLister) FindConfigWildcard(path string) (model.WildcardConfig, bool) {
	return cl.inner.FindConfigWildcard(path)
}

func (cl *CachingLister) FindZoxideSession(name string) (model.SeshSession, bool) {
	return cl.inner.FindZoxideSession(name)
}

// FindSourceSession looks the name up in the cached snapshot, or asks the
// inner lister when there is no readable cache.
func (cl *CachingLister) FindSourceSession(name string) (model.SeshSession, bool) {
	if cl.skipRead {
		return cl.inner.FindSourceSession(name)
	}
	cached, err := cl.cache.Read()
	if err != nil {
		return cl.inner.FindSourceSession(name)
	}
	sources := cl.inner.CustomSources()
	return findSourceSession(splitBySource(cached.Sessions, sources), sources, name)
}
