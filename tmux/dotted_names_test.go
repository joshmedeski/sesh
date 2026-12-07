package tmux

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/joshmedeski/sesh/v2/cache"
	"github.com/joshmedeski/sesh/v2/execwrap"
	"github.com/joshmedeski/sesh/v2/oswrap"
	"github.com/joshmedeski/sesh/v2/shell"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVersionKeepsDottedNames(t *testing.T) {
	cases := map[string]bool{
		"tmux 3.8\n":     true,
		"tmux 3.7":       true,
		"tmux 3.7a":      true,
		"tmux 3.10":      true,
		"tmux 4.0":       true,
		"tmux next-3.7":  true,
		"tmux master":    true,
		"tmux 3.6a":      false,
		"tmux 3.5a":      false,
		"tmux 2.9":       false,
		"tmux openbsd-7": false,
		"psmux":          false,
		"":               false,
	}
	for out, want := range cases {
		assert.Equal(t, want, versionKeepsDottedNames(out), out)
	}
}

func TestKeepsDottedNamesCachesPerBinary(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "tmux")
	require.NoError(t, os.WriteFile(bin, nil, 0o755))
	ns := cache.NewNamespaceInDir[bool](t.TempDir(), dottedNamesCacheName, dottedNamesCacheVersion, 0)

	exec := execwrap.NewMockExec(t)
	exec.EXPECT().LookPath("tmux").Return(bin, nil)
	sh := shell.NewMockShell(t)
	sh.EXPECT().Cmd("tmux", "-V").Return("tmux 3.8\n", nil).Once()

	assert.True(t, keepsDottedNames(ns, exec, oswrap.NewOs(), sh, ""))
	assert.True(t, keepsDottedNames(ns, exec, oswrap.NewOs(), sh, ""))
}

func TestKeepsDottedNamesRechecksAfterUpgrade(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "tmux")
	require.NoError(t, os.WriteFile(bin, nil, 0o755))
	ns := cache.NewNamespaceInDir[bool](t.TempDir(), dottedNamesCacheName, dottedNamesCacheVersion, 0)

	exec := execwrap.NewMockExec(t)
	exec.EXPECT().LookPath("tmux").Return(bin, nil)
	sh := shell.NewMockShell(t)
	sh.EXPECT().Cmd("tmux", "-V").Return("tmux 3.6a", nil).Once()
	assert.False(t, keepsDottedNames(ns, exec, oswrap.NewOs(), sh, "tmux"))

	info, err := os.Stat(bin)
	require.NoError(t, err)
	later := info.ModTime().Add(1e9)
	require.NoError(t, os.Chtimes(bin, later, later))
	sh.EXPECT().Cmd("tmux", "-V").Return("tmux 3.7", nil).Once()
	assert.True(t, keepsDottedNames(ns, exec, oswrap.NewOs(), sh, "tmux"))
}

func TestKeepsDottedNamesConvertsWhenTmuxIsMissing(t *testing.T) {
	ns := cache.NewNamespaceInDir[bool](t.TempDir(), dottedNamesCacheName, dottedNamesCacheVersion, 0)
	exec := execwrap.NewMockExec(t)
	exec.EXPECT().LookPath("tmux").Return("", os.ErrNotExist)

	assert.False(t, keepsDottedNames(ns, exec, oswrap.NewOs(), shell.NewMockShell(t), "tmux"))
}

func TestKeepsDottedNamesRechecksWhenSymlinkTargetChanges(t *testing.T) {
	dir := t.TempDir()
	old := filepath.Join(dir, "tmux-3.6a")
	upgraded := filepath.Join(dir, "tmux-3.7")
	link := filepath.Join(dir, "tmux")
	for _, f := range []string{old, upgraded} {
		require.NoError(t, os.WriteFile(f, nil, 0o755))
		require.NoError(t, os.Chtimes(f, time.Unix(1, 0), time.Unix(1, 0)))
	}
	require.NoError(t, os.Symlink(old, link))
	ns := cache.NewNamespaceInDir[bool](t.TempDir(), dottedNamesCacheName, dottedNamesCacheVersion, 0)

	exec := execwrap.NewMockExec(t)
	exec.EXPECT().LookPath("tmux").Return(link, nil)
	sh := shell.NewMockShell(t)
	sh.EXPECT().Cmd("tmux", "-V").Return("tmux 3.6a", nil).Once()
	assert.False(t, keepsDottedNames(ns, exec, oswrap.NewOs(), sh, "tmux"))

	require.NoError(t, os.Remove(link))
	require.NoError(t, os.Symlink(upgraded, link))
	sh.EXPECT().Cmd("tmux", "-V").Return("tmux 3.7", nil).Once()
	assert.True(t, keepsDottedNames(ns, exec, oswrap.NewOs(), sh, "tmux"))
}
