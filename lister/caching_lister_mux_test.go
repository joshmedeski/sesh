package lister_test

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joshmedeski/sesh/v2/lister"
	"github.com/joshmedeski/sesh/v2/model"
)

func (f *fixture) cachedMux() *lister.CachingLister {
	cl, _ := f.cached()
	cl.CacheMux()
	return cl
}

func (f *fixture) switchTo(first, second string) {
	f.tmux.set(
		&model.MuxSession{Name: first, Path: "/home/user/" + first, Attached: 1},
		&model.MuxSession{Name: second, Path: "/home/user/" + second},
	)
}

func refresh(cl *lister.CachingLister) {
	cl.RefreshCache()
	cl.Wait()
}

func TestCachingLister_CacheMuxServesTheMuxSessionsFromTheCache(t *testing.T) {
	f := newFixture(t, nil)
	refresh(f.cachedMux())
	f.switchTo("dev", "main")
	before := f.tmux.sessionCalls.Load()

	cl := f.cachedMux()
	got := listNames(t, cl, lister.ListOptions{Running: true, HideAttached: true})

	assert.Equal(t, []string{"dev"}, got, "main is attached in the cache, so it is hidden")
	assert.Equal(t, before, f.tmux.sessionCalls.Load(), "the list never asked tmux")
}

func TestCachingLister_CacheMuxRefreshKeepsTheSwitchOrder(t *testing.T) {
	f := newFixture(t, nil)
	refresh(f.cachedMux())

	f.switchTo("dev", "main")
	refresh(f.cachedMux())

	assert.Equal(t, []string{"dev", "main"}, listNames(t, f.cachedMux(), lister.ListOptions{Running: true}))
}

func TestCachingLister_CacheMuxNoCacheListsTheMuxLive(t *testing.T) {
	f := newFixture(t, nil)
	refresh(f.cachedMux())
	f.switchTo("dev", "main")

	cl := f.cachedMux()
	cl.SkipRead()

	assert.Equal(t, []string{"dev", "main"}, listNames(t, cl, lister.ListOptions{Running: true}))
	assert.Equal(t, []string{"dev", "main"}, listNames(t, f.cachedMux(), lister.ListOptions{Running: true}), "the live list was written back")
}

func TestCachingLister_CacheMuxOverlappingRefreshesWriteTheLatestState(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the cache lock is unix-only")
	}
	f := newFixture(t, nil)
	started, release := f.zoxide.hold()
	first, second := f.cachedMux(), f.cachedMux()

	first.RefreshCache()
	<-started
	f.switchTo("dev", "main")
	second.RefreshCache()
	release()
	first.Wait()
	second.Wait()

	stored, err := listWithin(t, f.cachedMux(), lister.ListOptions{Running: true})
	require.NoError(t, err)
	assert.Equal(t, []string{"dev", "main"}, names(stored))
}
