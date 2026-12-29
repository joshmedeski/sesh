package configurator

import (
	"path/filepath"
	"testing"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/oswrap"
	"github.com/pelletier/go-toml/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWorktreeConfigParsing(t *testing.T) {
	input := `
terminal = "wezterm"

[[worktree]]
repo = "nutiliti/nutiliti"
path = "~/c/nu"
worktree_dir = "w"
branch_template = "jam/{number}-1"
base_branch = "origin/main"
fetch = false
startup_command = "nu_setup"
create_command = "pnpm i"

[[worktree]]
repo = "joshmedeski/sesh"
path = "~/c/sesh"
worktree_dir = "w"

[[worktree]]
repo = "inkscape/inkscape"
forge = "gitlab"
path = "~/c/inkscape"
worktree_dir = "w"

[[worktree]]
repo = "internal/project"
forge = "gitlab"
host = "gitlab.example.com"
path = "~/work/project"
`
	var c model.Config
	require.NoError(t, toml.Unmarshal([]byte(input), &c))

	assert.Equal(t, "wezterm", c.Terminal)
	require.Len(t, c.WorktreeConfigs, 4)

	nu := c.WorktreeConfigs[0]
	assert.Equal(t, "nutiliti/nutiliti", nu.Repo)
	assert.Equal(t, "~/c/nu", nu.Path)
	assert.Equal(t, model.Forge(""), nu.Forge)
	assert.Equal(t, "", nu.Host)
	assert.Equal(t, "w", nu.WorktreeDir)
	assert.Equal(t, "jam/{number}-1", nu.BranchTemplate)
	assert.Equal(t, "origin/main", nu.BaseBranch)
	require.NotNil(t, nu.Fetch)
	assert.False(t, *nu.Fetch)
	assert.Equal(t, "nu_setup", nu.StartupCommand)
	assert.Equal(t, "pnpm i", nu.CreateCommand)

	sesh := c.WorktreeConfigs[1]
	assert.Equal(t, "joshmedeski/sesh", sesh.Repo)
	assert.Nil(t, sesh.Fetch) // absent => nil => treated as true downstream

	gl := c.WorktreeConfigs[2]
	assert.Equal(t, "inkscape/inkscape", gl.Repo)
	assert.Equal(t, "~/c/inkscape", gl.Path)
	assert.Equal(t, model.ForgeGitlab, gl.Forge)
	assert.Equal(t, "", gl.Host)

	selfHosted := c.WorktreeConfigs[3]
	assert.Equal(t, "internal/project", selfHosted.Repo)
	assert.Equal(t, "~/work/project", selfHosted.Path)
	assert.Equal(t, model.ForgeGitlab, selfHosted.Forge)
	assert.Equal(t, "gitlab.example.com", selfHosted.Host)
}

func TestDefaultWorktree(t *testing.T) {
	load := func(input string) (model.Config, error) {
		return (&RealConfigurator{}).loadConfig([]byte(input), "/home/me")
	}

	config, err := load(`
[default_worktree]
worktree_dir = "w"
branch_template = "me/{number}"
fetch = false
startup_command = "nvim"
create_command = "make setup"
icon = "D"

[[worktree]]
repo = "a/inherits"

[[worktree]]
repo = "a/overrides"
worktree_dir = "/abs/trees"
branch_template = "{number}"
fetch = true
startup_command = "claude"
create_command = "npm i"
icon = "O"
`)
	require.NoError(t, err)
	off, on := false, true
	assert.Equal(t, []model.WorktreeConfig{
		{
			Repo: "a/inherits", Forge: model.ForgeGithub, WorktreeDir: "w", BranchTemplate: "me/{number}",
			Fetch: &off, StartupCommand: "nvim", CreateCommand: "make setup", Icon: "D",
		},
		{
			Repo: "a/overrides", Forge: model.ForgeGithub, WorktreeDir: "/abs/trees", BranchTemplate: "{number}",
			Fetch: &on, StartupCommand: "claude", CreateCommand: "npm i", Icon: "O",
		},
	}, config.WorktreeConfigs)

	for _, dir := range []string{"/abs", "~/trees", "../trees"} {
		_, err := load("[default_worktree]\nworktree_dir = \"" + dir + "\"")
		assert.ErrorContains(t, err, "default_worktree", dir)
	}
}

func TestWorktreeInheritsSessionIcon(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	t.Setenv("USERPROFILE", homeDir)

	config, err := (&RealConfigurator{os: oswrap.NewOs()}).loadConfig([]byte(`
[default_worktree]
icon = "D"

[[session]]
name = "sesh"
path = "~/c/sesh"
icon = "S"

[[session]]
name = "plain"
path = "~/c/plain"

[[worktree]]
repo = "a/inherits"
path = "~/c/sesh"

[[worktree]]
repo = "a/spelled-differently"
path = '`+filepath.Join(homeDir, "c", "sesh")+string(filepath.Separator)+`'

[[worktree]]
repo = "a/overrides"
path = "~/c/sesh"
icon = "O"

[[worktree]]
repo = "a/session-without-icon"
path = "~/c/plain"

[[worktree]]
repo = "a/no-session"
path = "~/c/other"
`), homeDir)
	require.NoError(t, err)

	icons := map[string]string{}
	for _, wt := range config.WorktreeConfigs {
		icons[wt.Repo] = wt.Icon
	}
	assert.Equal(t, map[string]string{
		"a/inherits":             "S",
		"a/spelled-differently":  "S",
		"a/overrides":            "O",
		"a/session-without-icon": "D",
		"a/no-session":           "D",
	}, icons)
}
