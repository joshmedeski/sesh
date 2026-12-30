package lister

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type paneFollowingMux struct {
	*mux.MockMux
	current string
}

func (m *paneFollowingMux) PathFollowsPane() {}

func (m *paneFollowingMux) GetCurrentSession() (string, error) { return m.current, nil }

func TestFindMuxSessionByPath(t *testing.T) {
	dir := t.TempDir()
	other := t.TempDir()
	newMux := func(t *testing.T, sessions ...*model.MuxSession) *mux.MockMux {
		m := mux.NewMockMux(t)
		m.EXPECT().ListSessions().Return(sessions, nil).Maybe()
		return m
	}

	t.Run("finds a renamed session", func(t *testing.T) {
		l := &RealLister{mux: newMux(t,
			&model.MuxSession{Name: "elsewhere", Path: other},
			&model.MuxSession{Name: "renamed", Path: dir},
		)}
		got, ok := l.FindMuxSessionByPath(dir)
		assert.True(t, ok)
		assert.Equal(t, "renamed", got.Name)
	})

	t.Run("prefers the most recently used session", func(t *testing.T) {
		l := &RealLister{mux: newMux(t,
			&model.MuxSession{Name: "recent", Path: dir},
			&model.MuxSession{Name: "older", Path: dir},
		)}
		got, ok := l.FindMuxSessionByPath(dir)
		assert.True(t, ok)
		assert.Equal(t, "recent", got.Name)
	})

	t.Run("matches through a symlink", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("creating symlinks needs elevated rights on Windows")
		}
		link := filepath.Join(t.TempDir(), "link")
		require.NoError(t, os.Symlink(dir, link))
		l := &RealLister{mux: newMux(t, &model.MuxSession{Name: "renamed", Path: dir})}
		_, ok := l.FindMuxSessionByPath(link)
		assert.True(t, ok)
	})

	t.Run("does not match a parent, a subdirectory or an unknown path", func(t *testing.T) {
		sub := filepath.Join(dir, "sub")
		require.NoError(t, os.Mkdir(sub, 0o755))
		l := &RealLister{mux: newMux(t,
			&model.MuxSession{Name: "sub", Path: sub},
			&model.MuxSession{Name: "parent", Path: filepath.Dir(dir)},
			&model.MuxSession{Name: "unknown"},
		)}
		_, ok := l.FindMuxSessionByPath(dir)
		assert.False(t, ok)
	})

	t.Run("a missing directory matches nothing", func(t *testing.T) {
		missing := filepath.Join(dir, "missing")
		l := &RealLister{mux: newMux(t, &model.MuxSession{Name: "gone", Path: missing})}
		_, ok := l.FindMuxSessionByPath(missing)
		assert.False(t, ok)
	})

	t.Run("skips a session named in the config", func(t *testing.T) {
		config := model.Config{SessionConfigs: []model.SessionConfig{{Name: "scratch"}}}
		l := &RealLister{config: config, mux: newMux(t, &model.MuxSession{Name: "scratch", Path: dir})}
		_, ok := l.FindMuxSessionByPath(dir)
		assert.False(t, ok)
	})

	t.Run("asks only this machine", func(t *testing.T) {
		m := &targetedMux{MockMux: mux.NewMockMux(t)}
		l := &RealLister{mux: m}
		_, ok := l.FindMuxSessionByPath(dir)
		assert.False(t, ok)
		assert.Equal(t, []string{""}, m.targets)
	})

	t.Run("skips the current session when its path follows the pane", func(t *testing.T) {
		for _, current := range []string{"here", ""} {
			m := newMux(t,
				&model.MuxSession{Name: "here", Path: dir, Attached: 1},
				&model.MuxSession{Name: "renamed", Path: dir},
			)
			m.EXPECT().IsAttached().Return(true)
			l := &RealLister{mux: &paneFollowingMux{MockMux: m, current: current}}
			got, ok := l.FindMuxSessionByPath(dir)
			assert.True(t, ok)
			assert.Equal(t, "renamed", got.Name)
		}
	})

	t.Run("finds the session on screen when run from outside the multiplexer", func(t *testing.T) {
		m := newMux(t, &model.MuxSession{Name: "renamed", Path: dir, Attached: 1})
		m.EXPECT().IsAttached().Return(false)
		l := &RealLister{mux: &paneFollowingMux{MockMux: m}}
		_, ok := l.FindMuxSessionByPath(dir)
		assert.True(t, ok)
	})
}
