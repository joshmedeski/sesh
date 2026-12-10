package lister

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/joshmedeski/sesh/v2/execwrap"
	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/shell"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func sourceLister(t *testing.T, config model.Config, sources SourceSet) (*RealLister, *shell.MockShell) {
	t.Helper()
	sh := shell.NewMockShell(t)
	return NewLister(config, iconTestHome(t), nil, nil, sh, sources, nil, nil, nil).(*RealLister), sh
}

func enabled(sources ...model.SourceConfig) SourceSet {
	return SourceSet{Enabled: sources}
}

func listOutput(sh *shell.MockShell, cmd string, out string, err error) {
	sh.EXPECT().ShellCmdContext(mock.Anything, cmd, map[string]string(nil)).Return(out, err)
}

func rows(sessions model.SeshSessions) []model.SeshSession {
	out := make([]model.SeshSession, 0, len(sessions.OrderedIndex))
	for _, key := range sessions.OrderedIndex {
		out = append(out, sessions.Directory[key])
	}
	return out
}

func TestListSource_PlainText(t *testing.T) {
	l, sh := sourceLister(t, model.Config{}, enabled(model.SourceConfig{Name: "devbox", ListCommand: "hosts"}))
	listOutput(sh, "hosts", "  web  \n\ndb\nweb\n", nil)

	got, err := l.ListSources([]string{"devbox"})

	require.NoError(t, err)
	assert.Equal(t, []string{"devbox:web", "devbox:db"}, got["devbox"].OrderedIndex)
	assert.Equal(t, []model.SeshSession{{Src: "devbox", Name: "web"}, {Src: "devbox", Name: "db"}}, rows(got["devbox"]))
}

func TestListSource_JSON(t *testing.T) {
	l, sh := sourceLister(t, model.Config{}, enabled(model.SourceConfig{Name: "mono", ListCommand: "discover"}))
	listOutput(sh, "discover", `[
		{"name": "api", "path": "~/mono/api", "owner": "me"},
		{"path": "/nameless"},
		{"name": 5},
		{"name": "web"},
		{"name": "api", "path": "/second"}
	]`, nil)

	got, err := l.ListSources([]string{"mono"})

	require.NoError(t, err)
	assert.Equal(t, []model.SeshSession{
		{Src: "mono", Name: "api", Path: "/home/user/mono/api"},
		{Src: "mono", Name: "web"},
	}, rows(got["mono"]))
}

func TestListSource_FailureGivesAnEmptySourceWithoutFailingTheList(t *testing.T) {
	config := model.Config{SessionConfigs: []model.SessionConfig{{Name: "notes", Path: "/notes"}}}
	l, sh := sourceLister(t, config, enabled(model.SourceConfig{Name: "devbox", ListCommand: "missing-binary"}))
	listOutput(sh, "missing-binary", "", exec.ErrNotFound)

	got, err := l.List(ListOptions{Config: true, Sources: []string{"devbox"}})

	require.NoError(t, err)
	assert.Equal(t, []string{"config:notes"}, got.OrderedIndex)
}

func TestListSource_RunsWithATimeout(t *testing.T) {
	l, sh := sourceLister(t, model.Config{}, enabled(model.SourceConfig{Name: "devbox", ListCommand: "hosts"}))
	withDeadline := mock.MatchedBy(func(ctx context.Context) bool {
		deadline, ok := ctx.Deadline()
		return ok && time.Until(deadline) <= sourceListTimeout && time.Until(deadline) > sourceListTimeout-time.Second
	})
	sh.EXPECT().ShellCmdContext(withDeadline, "hosts", map[string]string(nil)).Return("", context.DeadlineExceeded)

	got, err := l.ListSources([]string{"devbox"})

	require.NoError(t, err)
	assert.Empty(t, got["devbox"].OrderedIndex)
}

func TestListSources_DisabledSourceListsNothing(t *testing.T) {
	l, _ := sourceLister(t, model.Config{}, SourceSet{Disabled: []string{"tmuxinator"}})

	got, err := l.ListSources([]string{"tmuxinator"})

	require.NoError(t, err)
	assert.Empty(t, got["tmuxinator"].OrderedIndex)
}

func TestListSources_UnknownSourceFails(t *testing.T) {
	l, _ := sourceLister(t, model.Config{}, SourceSet{})

	_, err := l.ListSources([]string{"nope"})

	assert.ErrorContains(t, err, `unknown source "nope"`)
}

func TestRequestedSources(t *testing.T) {
	sources := SourceSet{
		Enabled:  []model.SourceConfig{{Name: "tmuxinator"}, {Name: "devbox"}},
		Disabled: []string{"tmuxifier"},
	}
	tests := []struct {
		name           string
		defaultSources []string
		opts           ListOptions
		want           []string
	}{
		{"default", nil, ListOptions{}, []string{"running", "config", "tmuxinator", "devbox", "zoxide"}},
		{"default_sources", []string{"devbox", "tmux", "zoxide"}, ListOptions{}, []string{"devbox", "running", "zoxide"}},
		{"default_sources skips disabled sources", []string{"running", "tmuxifier", "devbox"}, ListOptions{}, []string{"running", "devbox"}},
		{"--source", []string{"zoxide"}, ListOptions{Sources: []string{"devbox"}}, []string{"devbox"}},
		{"--source with flags", nil, ListOptions{Running: true, Zoxide: true, Sources: []string{"devbox", "tmuxinator"}}, []string{"running", "devbox", "tmuxinator", "zoxide"}},
		{"--source repeated", nil, ListOptions{Running: true, Sources: []string{"tmux", "devbox", "devbox"}}, []string{"running", "devbox"}},
		{"--source keeps disabled and unknown names", nil, ListOptions{Sources: []string{"tmuxifier", "nope"}}, []string{"tmuxifier", "nope"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := &RealLister{config: model.Config{DefaultSources: tt.defaultSources}, sources: sources}
			assert.Equal(t, tt.want, l.RequestedSources(tt.opts))
		})
	}
}

func TestResolveSources(t *testing.T) {
	onPath := func(string) (string, error) { return "/bin/x", nil }
	notOnPath := func(string) (string, error) { return "", exec.ErrNotFound }
	devbox := model.SourceConfig{Name: "devbox", ListCommand: "hosts"}
	tmuxOnly := model.SourceConfig{Name: "tmuxifier", ListCommand: "tmuxifier list-sessions", Mux: "tmux"}

	t.Run("enables the built-in tmuxinator under tmux when it is on the PATH", func(t *testing.T) {
		got := ResolveSources([]model.SourceConfig{devbox}, "tmux", onPath)
		assert.Equal(t, []model.SourceConfig{model.BuiltinSources[0], devbox}, got.Enabled)
		assert.Empty(t, got.Disabled)
	})

	t.Run("disables the built-in when it is not on the PATH", func(t *testing.T) {
		got := ResolveSources([]model.SourceConfig{devbox}, "tmux", notOnPath)
		assert.Equal(t, []model.SourceConfig{devbox}, got.Enabled)
		assert.Equal(t, []string{"tmuxinator"}, got.Disabled)
	})

	t.Run("gates sources on the multiplexer", func(t *testing.T) {
		got := ResolveSources([]model.SourceConfig{devbox, tmuxOnly}, "herdr", onPath)
		assert.Equal(t, []model.SourceConfig{devbox}, got.Enabled)
		assert.Equal(t, []string{"tmuxinator", "tmuxifier"}, got.Disabled)
	})

	t.Run("a configured source replaces the built-in and skips the PATH check", func(t *testing.T) {
		override := model.SourceConfig{Name: "tmuxinator", ListCommand: "ls ~/.tmuxinator"}
		got := ResolveSources([]model.SourceConfig{devbox, override}, "herdr", notOnPath)
		assert.Equal(t, []model.SourceConfig{devbox, override}, got.Enabled)
		assert.Empty(t, got.Disabled)
	})
}

func TestFindSourceSession_FirstMatchInConfigOrder(t *testing.T) {
	l, sh := sourceLister(t, model.Config{}, enabled(
		model.SourceConfig{Name: "first", ListCommand: "one"},
		model.SourceConfig{Name: "second", ListCommand: "two"},
	))
	listOutput(sh, "one", "a\nshared", nil)
	listOutput(sh, "two", "shared\nb", nil)

	session, ok := l.FindSourceSession("shared")
	require.True(t, ok)
	assert.Equal(t, model.SeshSession{Src: "first", Name: "shared"}, session)

	session, ok = l.FindSourceSession("b")
	require.True(t, ok)
	assert.Equal(t, model.Src("second"), session.Src)

	_, ok = l.FindSourceSession("missing")
	assert.False(t, ok)
}

func TestFindSourceSession_NoSourcesRunsNothing(t *testing.T) {
	l, _ := sourceLister(t, model.Config{}, SourceSet{})

	_, ok := l.FindSourceSession("anything")

	assert.False(t, ok)
}

func TestDedup_CustomSourceLosesToARunningSessionByName(t *testing.T) {
	got := applyDedup(mkSessions(
		mkSess("running", "web", "/srv/web"),
		mkSess("devbox", "web", ""),
		mkSess("devbox", "db", ""),
		mkSess("zoxide", "~/web", "/srv/web"),
	))

	assert.Equal(t, []string{"running:0", "devbox:2"}, got)
}

func fakeTmuxinatorOnPath(t *testing.T, script string) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "tmuxinator"), []byte("#!/bin/sh\n"+script), 0o755))
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("SHELL", "")
	return dir
}

func TestBuiltinTmuxinator_ListsWhatTheOldParserDid(t *testing.T) {
	fakeTmuxinatorOnPath(t, `printf 'tmuxinator projects:\ndotfiles\nsesh\nhome\n\n'`)
	sh := shell.NewShell(execwrap.NewExec(), iconTestHome(t))
	l := NewLister(model.Config{}, iconTestHome(t), nil, nil, sh, enabled(model.BuiltinSources[0]), nil, nil, nil).(*RealLister)

	got, err := l.ListSources([]string{"tmuxinator"})

	require.NoError(t, err)
	assert.Equal(t, []string{"tmuxinator:dotfiles", "tmuxinator:sesh", "tmuxinator:home"}, got["tmuxinator"].OrderedIndex)
}

func TestBuiltinTmuxinator_StartsWithTheOldArguments(t *testing.T) {
	dir := fakeTmuxinatorOnPath(t, `printf '%s|' "$@" > "$(dirname "$0")/args"`)
	sh := shell.NewShell(execwrap.NewExec(), iconTestHome(t))

	_, err := sh.ShellCmd(model.BuiltinSources[0].ConnectCommand, map[string]string{"{}": "sys"})

	require.NoError(t, err)
	args, err := os.ReadFile(filepath.Join(dir, "args"))
	require.NoError(t, err)
	assert.Equal(t, "start|--no-attach|--name|sys|sys|", string(args))
}

func TestListSource_ErrorIsLoggedNotReturned(t *testing.T) {
	l, sh := sourceLister(t, model.Config{}, enabled(model.SourceConfig{Name: "devbox", ListCommand: "hosts"}))
	listOutput(sh, "hosts", "partial", errors.New("exit status 1: permission denied"))

	got, err := l.ListSources([]string{"devbox"})

	require.NoError(t, err)
	assert.Empty(t, got["devbox"].OrderedIndex)
}
