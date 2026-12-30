package seshcli

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joshmedeski/sesh/v2/connector"
	"github.com/joshmedeski/sesh/v2/home"
	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/mux"
	"github.com/joshmedeski/sesh/v2/oswrap"
	"github.com/joshmedeski/sesh/v2/shell"
)

const justDumpJSON = `{
  "recipes": {
    "_helper": {"namepath": "_helper", "private": true},
    "test": {"namepath": "test", "doc": "Run tests"},
    "build": {"namepath": "build"}
  },
  "modules": {
    "db": {"recipes": {"migrate": {"namepath": "db::migrate"}}}
  }
}`

const makefile = `CC := gcc
VERSION ?= 1.0
.PHONY: build lint
build: deps ## compile
	$(CC) -o app main.c
lint fmt:
%.o: %.c
	$(CC) -c $<
$(BIN): build
release:: build
build:
`

const packageJSON = `{"scripts": {"dev": "vite", "build": "vite build"}}`

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(dir, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	}
}

func names(scripts []model.Script) []string {
	out := make([]string, len(scripts))
	for i, s := range scripts {
		out[i] = s.Name + " " + s.Source
	}
	return out
}

func TestListScripts(t *testing.T) {
	t.Run("nothing to run", func(t *testing.T) {
		session := model.SeshSession{Name: "proj", Path: t.TempDir()}
		assert.Empty(t, listScripts(model.Config{}, oswrap.NewOs(), home.NewMockHome(t), shell.NewMockShell(t), session))
	})

	t.Run("every source in priority order, the first with a name winning", func(t *testing.T) {
		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{
			"justfile":       "",
			"Makefile":       makefile,
			"package.json":   packageJSON,
			"pnpm-lock.yaml": "",
		})
		sh := shell.NewMockShell(t)
		sh.EXPECT().CmdInDir(dir, "just", "--dump", "--dump-format", "json").Return(justDumpJSON, nil)
		config := model.Config{SessionConfigs: []model.SessionConfig{
			{Name: "proj", Scripts: map[string]string{"test": "go test ./...", "dev": "air"}},
			{Name: "other", Scripts: map[string]string{"build": "nope"}},
		}}

		got := listScripts(config, oswrap.NewOs(), home.NewMockHome(t), sh, model.SeshSession{Name: "proj", Path: dir})

		assert.Equal(t, []string{
			"dev config", "test config",
			"build just", "db::migrate just",
			"lint make", "fmt make", "release make",
		}, names(got))
		assert.Equal(t, model.Script{Name: "dev", Source: "config", Command: "air"}, got[0])
		assert.Equal(t, model.Script{Name: "db::migrate", Source: "just", Command: "just 'db::migrate'"}, got[3])
	})

	t.Run("a renamed session finds its config by path", func(t *testing.T) {
		dir := t.TempDir()
		h := home.NewMockHome(t)
		h.EXPECT().ExpandPath("~/other").Return(filepath.Join(dir, "other"), nil)
		h.EXPECT().ExpandPath("~/proj").Return(dir, nil)
		config := model.Config{SessionConfigs: []model.SessionConfig{
			{Name: "nameless", Scripts: map[string]string{"build": "nope"}},
			{Name: "other", Path: "~/other", Scripts: map[string]string{"build": "nope"}},
			{Name: "proj", Path: "~/proj", Scripts: map[string]string{"hud": "hud"}},
		}}

		got := listScripts(config, oswrap.NewOs(), h, shell.NewMockShell(t), model.SeshSession{Name: "renamed", Path: dir})

		assert.Equal(t, []model.Script{{Name: "hud", Source: "config", Command: "hud"}}, got)
	})

	t.Run("a worktree block's scripts reach its checkout and worktrees, under session scripts", func(t *testing.T) {
		repo := t.TempDir()
		config := model.Config{
			WorktreeConfigs: []model.WorktreeConfig{
				{Path: "~/other", Scripts: map[string]string{"build": "nope"}},
				{Path: "~/repo", WorktreeDir: "w", Scripts: map[string]string{"hud": "hud", "dev": "air"}},
			},
			SessionConfigs: []model.SessionConfig{{Name: "repo", Scripts: map[string]string{"hud": "hud --page repo"}}},
		}
		tests := []struct {
			name    string
			session model.SeshSession
			want    []model.Script
		}{
			{"worktree", model.SeshSession{Name: "12", Path: filepath.Join(repo, "w", "12")}, []model.Script{
				{Name: "dev", Source: "config", Command: "air"},
				{Name: "hud", Source: "config", Command: "hud"},
			}},
			{"checkout, overridden by its session", model.SeshSession{Name: "repo", Path: repo}, []model.Script{
				{Name: "dev", Source: "config", Command: "air"},
				{Name: "hud", Source: "config", Command: "hud --page repo"},
			}},
			{"elsewhere", model.SeshSession{Name: "x", Path: filepath.Dir(repo)}, nil},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				h := home.NewMockHome(t)
				h.EXPECT().ExpandPath("~/other").Return(filepath.Join(filepath.Dir(repo), "elsewhere-other"), nil)
				h.EXPECT().ExpandPath("~/repo").Return(repo, nil)

				got := listScripts(config, oswrap.NewOs(), h, shell.NewMockShell(t), tt.session)

				assert.Equal(t, tt.want, got)
			})
		}
	})

	t.Run("defaults reach a session with no config", func(t *testing.T) {
		config := model.Config{Scripts: model.ScriptsConfig{Defaults: map[string]string{"hud": "hud", "git": "lazygit"}}}

		got := listScripts(config, oswrap.NewOs(), home.NewMockHome(t), shell.NewMockShell(t), model.SeshSession{Name: "proj", Path: t.TempDir()})

		assert.Equal(t, []model.Script{
			{Name: "git", Source: "defaults", Command: "lazygit"},
			{Name: "hud", Source: "defaults", Command: "hud"},
		}, got)
	})

	t.Run("defaults rank below session, worktree and detected scripts", func(t *testing.T) {
		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{
			"justfile":     "",
			"Makefile":     "lint:\n",
			"package.json": `{"scripts": {"dev": "vite"}}`,
		})
		sh := shell.NewMockShell(t)
		sh.EXPECT().CmdInDir(dir, "just", "--dump", "--dump-format", "json").Return(`{"recipes": {"build": {"namepath": "build"}}}`, nil)
		h := home.NewMockHome(t)
		h.EXPECT().ExpandPath("~/proj").Return(dir, nil)
		config := model.Config{
			SessionConfigs:  []model.SessionConfig{{Name: "proj", Scripts: map[string]string{"hud": "session hud"}}},
			WorktreeConfigs: []model.WorktreeConfig{{Path: "~/proj", Scripts: map[string]string{"logs": "worktree logs"}}},
			Scripts: model.ScriptsConfig{Defaults: map[string]string{
				"hud": "nope", "logs": "nope", "build": "nope", "lint": "nope", "dev": "nope", "git": "lazygit",
			}},
		}

		got := listScripts(config, oswrap.NewOs(), h, sh, model.SeshSession{Name: "proj", Path: dir})

		assert.Equal(t, []model.Script{
			{Name: "hud", Source: "config", Command: "session hud"},
			{Name: "logs", Source: "config", Command: "worktree logs"},
			{Name: "build", Source: "just", Command: "just 'build'"},
			{Name: "lint", Source: "make", Command: "make 'lint'"},
			{Name: "dev", Source: "package.json", Command: "npm run 'dev'", Description: "vite"},
			{Name: "git", Source: "defaults", Command: "lazygit"},
		}, got)
	})

	t.Run("a name match wins over a path match", func(t *testing.T) {
		dir := t.TempDir()
		config := model.Config{SessionConfigs: []model.SessionConfig{
			{Name: "here", Path: "~/proj", Scripts: map[string]string{"build": "nope"}},
			{Name: "proj", Scripts: map[string]string{"hud": "hud"}},
		}}

		got := listScripts(config, oswrap.NewOs(), home.NewMockHome(t), shell.NewMockShell(t), model.SeshSession{Name: "proj", Path: dir})

		assert.Equal(t, []string{"hud config"}, names(got))
	})

	t.Run("just docs are kept", func(t *testing.T) {
		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{"justfile": ""})
		sh := shell.NewMockShell(t)
		sh.EXPECT().CmdInDir(dir, "just", "--dump", "--dump-format", "json").Return(justDumpJSON, nil)

		got := listScripts(model.Config{}, oswrap.NewOs(), home.NewMockHome(t), sh, model.SeshSession{Path: dir})

		assert.Equal(t, model.Script{Name: "test", Source: "just", Command: "just 'test'", Description: "Run tests"}, got[1])
	})

	t.Run("a failing just is skipped", func(t *testing.T) {
		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{"justfile": "", "package.json": packageJSON})
		sh := shell.NewMockShell(t)
		sh.EXPECT().CmdInDir(dir, "just", "--dump", "--dump-format", "json").Return("", errors.New("not installed"))

		got := listScripts(model.Config{}, oswrap.NewOs(), home.NewMockHome(t), sh, model.SeshSession{Path: dir})

		assert.Equal(t, []string{"build package.json", "dev package.json"}, names(got))
		assert.Equal(t, model.Script{Name: "build", Source: "package.json", Command: "npm run 'build'", Description: "vite build"}, got[0])
	})
}

func TestPackageManager(t *testing.T) {
	pkg := filepath.Join("packages", "web")
	tests := []struct {
		name    string
		files   []string
		session string
		want    string
	}{
		{name: "npm by default", want: "npm"},
		{name: "pnpm", files: []string{"pnpm-lock.yaml"}, want: "pnpm"},
		{name: "yarn", files: []string{"yarn.lock"}, want: "yarn"},
		{name: "bun", files: []string{"bun.lockb"}, want: "bun"},
		{name: "monorepo lockfile in a parent folder", files: []string{"pnpm-lock.yaml"}, session: pkg, want: "pnpm"},
		{name: "nearest lockfile wins", files: []string{"pnpm-lock.yaml", filepath.Join(pkg, "package-lock.json")}, session: pkg, want: "npm"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			files := map[string]string{filepath.Join(tt.session, "package.json"): packageJSON}
			for _, f := range tt.files {
				files[f] = ""
			}
			writeFiles(t, dir, files)

			assert.Equal(t, tt.want, packageManager(oswrap.NewOs(), filepath.Join(dir, tt.session)))
		})
	}
}

func TestScriptWithArgs(t *testing.T) {
	tests := []struct {
		name   string
		script model.Script
		args   []string
		want   string
	}{
		{name: "no args", script: model.Script{Source: "just", Command: "just 'test'"}, want: "just 'test'"},
		{name: "as-is for just", script: model.Script{Source: "just", Command: "just 'test'"}, args: []string{"./lister/..."}, want: "just 'test' './lister/...'"},
		{name: "after -- for package managers", script: model.Script{Source: "package.json", Command: "pnpm run 'dev'"}, args: []string{"--port", "3000"}, want: "pnpm run 'dev' -- '--port' '3000'"},
		{name: "appended to configured script", script: model.Script{Source: "config", Command: "go build ./..."}, args: []string{"-v"}, want: "go build ./... '-v'"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, scriptWithArgs(tt.script, tt.args))
		})
	}
}

func TestRunScriptInWindow(t *testing.T) {
	conn := connector.NewMockConnector(t)
	conn.EXPECT().ConnectWindow(model.WindowConnectOpts{
		Name:    "dev",
		New:     true,
		Session: "proj",
		Path:    "/proj",
		Command: holdOutput("pnpm run 'dev'", false),
	}).Return("proj:2", nil)

	err := runScript(&Deps{Connector: conn}, model.SeshSession{Name: "proj", Path: "/proj"}, model.Script{Name: "dev"}, "pnpm run 'dev'", model.ScriptWindow, false)

	require.NoError(t, err)
}

func TestRunScriptInForeground(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().ShellRun("/proj", holdOutput("just 'hud'", true)).Return(nil)

	err := runScript(&Deps{BaseDeps: BaseDeps{Shell: sh}}, model.SeshSession{Name: "proj", Path: "/proj"}, model.Script{Name: "hud"}, "just 'hud'", model.ScriptForeground, true)

	require.NoError(t, err)
}

type fakeSplitter struct {
	mux.Mux
	opts model.MuxPaneOpts
}

func (f *fakeSplitter) SplitPane(opts model.MuxPaneOpts) (string, error) {
	f.opts = opts
	return "%2", nil
}

func TestRunScriptInSplit(t *testing.T) {
	splitter := &fakeSplitter{}

	err := runScript(&Deps{Mux: splitter}, model.SeshSession{Name: "proj", Path: "/proj"}, model.Script{Name: "test"}, "just 'test'", model.ScriptSplit, true)

	require.NoError(t, err)
	assert.Equal(t, model.MuxPaneOpts{TargetWindow: "proj", StartDir: "/proj", Command: holdOutput("just 'test'", true)}, splitter.opts)
}

func TestRunScriptSplitFallsBackToWindow(t *testing.T) {
	conn := connector.NewMockConnector(t)
	conn.EXPECT().ConnectWindow(model.WindowConnectOpts{
		Name:    "test",
		New:     true,
		Session: "proj",
		Path:    "/proj",
		Command: holdOutput("just 'test'", false),
	}).Return("proj:2", nil)

	err := runScript(&Deps{Mux: struct{ mux.Mux }{}, Connector: conn}, model.SeshSession{Name: "proj", Path: "/proj"}, model.Script{Name: "test"}, "just 'test'", model.ScriptSplit, false)

	require.NoError(t, err)
}

func TestScriptTarget(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		config     model.ScriptsConfig
		wantTarget string
		wantKeep   bool
	}{
		{name: "defaults to a split", wantTarget: model.ScriptSplit},
		{name: "config sets the target", config: model.ScriptsConfig{Target: model.ScriptWindow}, wantTarget: model.ScriptWindow},
		{name: "flag beats config", args: []string{"--split"}, config: model.ScriptsConfig{Target: model.ScriptWindow}, wantTarget: model.ScriptSplit},
		{name: "window flag", args: []string{"-w"}, wantTarget: model.ScriptWindow},
		{name: "keep flag", args: []string{"-k"}, wantTarget: model.ScriptSplit, wantKeep: true},
		{name: "keep config", config: model.ScriptsConfig{Keep: true}, wantTarget: model.ScriptSplit, wantKeep: true},
		{name: "foreground flag beats config", args: []string{"-f", "-k"}, config: model.ScriptsConfig{Target: model.ScriptWindow}, wantTarget: model.ScriptForeground, wantKeep: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := newScriptsRunCommand(nil)
			require.NoError(t, cmd.ParseFlags(tt.args))
			target, keep := scriptTarget(cmd, tt.config)
			assert.Equal(t, tt.wantTarget, target)
			assert.Equal(t, tt.wantKeep, keep)
		})
	}
}

func TestApplyPickerAction(t *testing.T) {
	tests := []struct {
		action     string
		target     string
		keep       bool
		wantTarget string
		wantKeep   bool
	}{
		{action: "", target: model.ScriptSplit, wantTarget: model.ScriptSplit},
		{action: model.PickerKeep, target: model.ScriptSplit, wantTarget: model.ScriptSplit, wantKeep: true},
		{action: model.PickerKeep, target: model.ScriptSplit, keep: true, wantTarget: model.ScriptSplit},
		{action: model.PickerSwap, target: model.ScriptSplit, wantTarget: model.ScriptWindow},
		{action: model.PickerSwap, target: model.ScriptWindow, keep: true, wantTarget: model.ScriptSplit, wantKeep: true},
		{action: model.PickerSwapKeep, target: model.ScriptWindow, wantTarget: model.ScriptSplit, wantKeep: true},
		{action: model.PickerSwapKeep, target: model.ScriptSplit, keep: true, wantTarget: model.ScriptWindow},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s %s keep=%v", tt.action, tt.target, tt.keep), func(t *testing.T) {
			target, keep := applyPickerAction(tt.action, tt.target, tt.keep)
			assert.Equal(t, tt.wantTarget, target)
			assert.Equal(t, tt.wantKeep, keep)
		})
	}
}

func TestHoldOutput(t *testing.T) {
	tests := []struct {
		command string
		keep    bool
		held    bool
	}{
		{command: "echo hi", keep: false, held: false},
		{command: "echo hi", keep: true, held: true},
		{command: "echo hi; false", keep: false, held: true},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s keep=%t", tt.command, tt.keep), func(t *testing.T) {
			t.Setenv("SHELL", "")
			out, _ := exec.Command("sh", "-c", holdOutput(tt.command, tt.keep)).Output()
			assert.Contains(t, string(out), "hi")
			assert.Equal(t, tt.held, strings.Contains(string(out), "press q or enter to close"))
		})
	}
}
