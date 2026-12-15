package seshcli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joshmedeski/sesh/v2/lister"
	"github.com/joshmedeski/sesh/v2/model"
)

func emptyResults(sources ...string) lister.SourceResults {
	results := lister.SourceResults{}
	for _, src := range sources {
		results[src] = model.SeshSessions{Directory: model.SeshSessionMap{}}
	}
	return results
}

func TestNewCachingListerIsNilWhenTheCacheIsOff(t *testing.T) {
	assert.Nil(t, newCachingLister(model.Config{CacheMultiplexer: true}, "tmux", lister.NewMockSourceLister(t)))
}

func TestCacheRefreshWritesTheMuxSessionsOnlyWhenOptedIn(t *testing.T) {
	cases := []struct {
		name             string
		cacheMultiplexer bool
		sources          []string
		file             string
	}{
		{name: "default", sources: []string{"zoxide"}, file: "sessions.v2.gob"},
		{name: "cache_multiplexer", cacheMultiplexer: true, sources: []string{"zoxide", "running"}, file: "sessions.v2.rex.gob"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("XDG_CACHE_HOME", dir)
			inner := lister.NewMockSourceLister(t)
			inner.EXPECT().CustomSources().Return(nil)
			inner.EXPECT().ListSources(tc.sources).Return(emptyResults(tc.sources...), nil).Once()

			cl := newCachingLister(model.Config{Cache: true, CacheMultiplexer: tc.cacheMultiplexer}, "rex", inner)
			cl.RefreshCache()
			cl.Wait()

			entries, err := os.ReadDir(filepath.Join(dir, "sesh"))
			require.NoError(t, err)
			var gobs []string
			for _, e := range entries {
				if filepath.Ext(e.Name()) == ".gob" {
					gobs = append(gobs, e.Name())
				}
			}
			assert.Equal(t, []string{tc.file}, gobs)
		})
	}
}
