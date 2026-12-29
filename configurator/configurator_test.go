package configurator

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/pathwrap"
	"github.com/joshmedeski/sesh/v2/runtimewrap"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testOs implements oswrap.Os for testing
type testOs struct {
	homeDir     string
	homeDirErr  error
	configDir   string
	configErr   error
	files       map[string][]byte
	readFileErr map[string]error
	envVars     map[string]string
}

func (o *testOs) UserHomeDir() (string, error) {
	return o.homeDir, o.homeDirErr
}

func (o *testOs) UserConfigDir() (string, error) {
	return o.configDir, o.configErr
}

func (o *testOs) ReadFile(name string) ([]byte, error) {
	// Slash normalization for Windows compatibility.
	cleanName := filepath.ToSlash(filepath.Clean(name))

	if o.readFileErr != nil {
		if err, ok := o.readFileErr[cleanName]; ok {
			return nil, err
		}
	}
	if o.files != nil {
		if data, ok := o.files[cleanName]; ok {
			return data, nil
		}
	}
	return nil, &os.PathError{Op: "open", Path: name, Err: os.ErrNotExist}
}

func (o *testOs) Getenv(key string) string {
	if o.envVars != nil {
		return o.envVars[key]
	}
	return ""
}

func (o *testOs) ExpandEnv(s string) string {
	return os.Expand(s, func(key string) string {
		if o.envVars != nil {
			return o.envVars[key]
		}
		return ""
	})
}

func (o *testOs) Stat(name string) (os.FileInfo, error) {
	return nil, nil
}

func (o *testOs) MkdirAll(path string, perm os.FileMode) error {
	return nil
}

func (o *testOs) Getwd() (string, error) {
	return "", nil
}

func (o *testOs) ReadDir(name string) ([]os.DirEntry, error) {
	return nil, nil
}

func testdataPath(name string) string {
	abs, _ := filepath.Abs(filepath.Join("testdata", name))
	// Slash normalization for Windows compatibility.
	return filepath.ToSlash(abs)
}

func TestGetConfig_DefaultPath(t *testing.T) {
	mockOs := &testOs{
		homeDir: "/home/testuser",
		files:   map[string][]byte{},
	}
	mockPath := pathwrap.NewPath()
	mockRuntime := &runtimewrap.MockRunTime{}

	c := NewConfigurator(mockOs, mockPath, mockRuntime)
	config, err := c.GetConfig()

	assert.NoError(t, err)
	assert.Equal(t, 1, config.DirLength) // default
}

func TestGetConfig_CustomPathValid(t *testing.T) {
	configFile := testdataPath("sesh.toml")
	data, err := os.ReadFile(configFile)
	require.NoError(t, err)

	mockOs := &testOs{
		homeDir: "/home/testuser",
		files: map[string][]byte{
			configFile: data,
		},
	}
	mockPath := pathwrap.NewPath()
	mockRuntime := &runtimewrap.MockRunTime{}

	c := NewConfiguratorWithPath(mockOs, mockPath, mockRuntime, configFile)
	config, err := c.GetConfig()

	assert.NoError(t, err)
	assert.Equal(t, "echo test", config.DefaultSessionConfig.StartupCommand)
	assert.Len(t, config.SessionConfigs, 1)
	assert.Equal(t, "test-session", config.SessionConfigs[0].Name)
	assert.Equal(t, "/tmp/test", config.SessionConfigs[0].Path)
}

func TestGetConfig_CustomPathNotFound(t *testing.T) {
	mockOs := &testOs{
		homeDir: "/home/testuser",
		files:   map[string][]byte{},
	}
	mockPath := pathwrap.NewPath()
	mockRuntime := &runtimewrap.MockRunTime{}

	c := NewConfiguratorWithPath(mockOs, mockPath, mockRuntime, "/nonexistent/sesh.toml")
	_, err := c.GetConfig()

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "couldn't read config file")
	assert.Contains(t, err.Error(), "/nonexistent/sesh.toml")
}

func TestGetConfig_CustomPathInvalidTOML(t *testing.T) {
	invalidFile := testdataPath("invalid.toml")
	data, err := os.ReadFile(invalidFile)
	require.NoError(t, err)

	mockOs := &testOs{
		homeDir: "/home/testuser",
		files: map[string][]byte{
			invalidFile: data,
		},
	}
	mockPath := pathwrap.NewPath()
	mockRuntime := &runtimewrap.MockRunTime{}

	c := NewConfiguratorWithPath(mockOs, mockPath, mockRuntime, invalidFile)
	_, err = c.GetConfig()

	assert.ErrorContains(t, err, "invalid config file "+invalidFile+": line ")
	var configErr *ConfigError
	assert.True(t, errors.As(err, &configErr))
	assert.NotEmpty(t, configErr.Human())
}

func TestGetConfig_ValidationErrorNamesConfigFile(t *testing.T) {
	mockOs := &testOs{
		homeDir: "/home/testuser",
		files: map[string][]byte{
			"/main/sesh.toml": []byte("[[session]]\nname = \"a\"\nalias = \"x\"\n[[session]]\nname = \"b\"\nalias = \"x\"\n"),
		},
	}
	c := NewConfiguratorWithPath(mockOs, pathwrap.NewPath(), &runtimewrap.MockRunTime{}, "/main/sesh.toml")
	_, err := c.GetConfig()

	assert.ErrorContains(t, err, "invalid config file /main/sesh.toml: duplicate alias")
}

func TestGetConfig_InvalidDefaultConfigNamesFile(t *testing.T) {
	mockOs := &testOs{
		homeDir: "/home/testuser",
		files: map[string][]byte{
			"/home/testuser/.config/sesh/sesh.toml": []byte("[[session]\n"),
		},
	}
	c := NewConfigurator(mockOs, pathwrap.NewPath(), &runtimewrap.MockRunTime{})
	_, err := c.GetConfig()

	assert.ErrorContains(t, err, "invalid config file "+filepath.FromSlash("/home/testuser/.config/sesh/sesh.toml")+": line 1")
}

func TestGetConfig_EmptyConfigPath(t *testing.T) {
	// Empty configPath should fall back to default behavior
	mockOs := &testOs{
		homeDir: "/home/testuser",
		files:   map[string][]byte{},
	}
	mockPath := pathwrap.NewPath()
	mockRuntime := &runtimewrap.MockRunTime{}

	c := NewConfiguratorWithPath(mockOs, mockPath, mockRuntime, "")
	config, err := c.GetConfig()

	assert.NoError(t, err)
	assert.Equal(t, 1, config.DirLength)
}

func TestGetConfig_XDGConfigHome(t *testing.T) {
	configFile := testdataPath("sesh.toml")
	data, err := os.ReadFile(configFile)
	require.NoError(t, err)

	mockOs := &testOs{
		homeDir: "/home/testuser",
		envVars: map[string]string{
			"XDG_CONFIG_HOME": "/custom/config",
		},
		files: map[string][]byte{
			"/custom/config/sesh/sesh.toml": data,
		},
	}
	mockPath := pathwrap.NewPath()
	mockRuntime := &runtimewrap.MockRunTime{}

	c := NewConfigurator(mockOs, mockPath, mockRuntime)
	config, err := c.GetConfig()

	assert.NoError(t, err)
	assert.Equal(t, "echo test", config.DefaultSessionConfig.StartupCommand)
	assert.Len(t, config.SessionConfigs, 1)
	assert.Equal(t, "test-session", config.SessionConfigs[0].Name)
}

func TestGetConfig_ImportPathWithEnvVar(t *testing.T) {
	// Import path uses $VAR syntax — should be env-expanded via oswrap
	importFile := testdataPath("sesh.toml")
	importData, err := os.ReadFile(importFile)
	require.NoError(t, err)

	mainTOML := []byte(`import = ["$CONFIGS/imported.toml"]` + "\n")

	// Windows-compatible absolute path (with drive letter on Windows)
	importPath, _ := filepath.Abs("/custom/dir/imported.toml")

	mockOs := &testOs{
		homeDir: "/home/testuser",
		envVars: map[string]string{
			"CONFIGS": "/custom/dir",
		},
		files: map[string][]byte{
			"/main/sesh.toml":            mainTOML,
			filepath.ToSlash(importPath): importData,
		},
	}
	mockPath := pathwrap.NewPath()
	mockRuntime := &runtimewrap.MockRunTime{}

	c := NewConfiguratorWithPath(mockOs, mockPath, mockRuntime, "/main/sesh.toml")
	config, err := c.GetConfig()

	assert.NoError(t, err)
	// The imported config contributes "test-session"; its presence proves the env var
	// expanded to resolve /custom/dir/imported.toml
	assert.Len(t, config.SessionConfigs, 1)
	assert.Equal(t, "test-session", config.SessionConfigs[0].Name)
}

func TestGetConfig_ImportPathWithTilde(t *testing.T) {
	// Import path uses ~ syntax — resolved against UserHomeDir via c.path.Join
	importFile := testdataPath("sesh.toml")
	importData, err := os.ReadFile(importFile)
	require.NoError(t, err)

	mainTOML := []byte(`import = ["~/imports/imported.toml"]` + "\n")

	mockOs := &testOs{
		homeDir: "/home/testuser",
		files: map[string][]byte{
			"/main/sesh.toml":                      mainTOML,
			"/home/testuser/imports/imported.toml": importData,
		},
	}
	mockPath := pathwrap.NewPath()
	mockRuntime := &runtimewrap.MockRunTime{}

	c := NewConfiguratorWithPath(mockOs, mockPath, mockRuntime, "/main/sesh.toml")
	config, err := c.GetConfig()

	assert.NoError(t, err)
	assert.Len(t, config.SessionConfigs, 1)
	assert.Equal(t, "test-session", config.SessionConfigs[0].Name)
}

func TestGetConfig_ImportsWorktreeConfigs(t *testing.T) {
	mockOs := &testOs{
		homeDir: "/home/testuser",
		files: map[string][]byte{
			"/main/sesh.toml":                []byte(`import = ["~/imports/wt.toml"]` + "\n"),
			"/home/testuser/imports/wt.toml": []byte("[[worktree]]\nrepo = \"owner/repo\"\npath = \"~/c/repo\"\n"),
		},
	}
	c := NewConfiguratorWithPath(mockOs, pathwrap.NewPath(), &runtimewrap.MockRunTime{}, "/main/sesh.toml")
	config, err := c.GetConfig()

	require.NoError(t, err)
	require.Len(t, config.WorktreeConfigs, 1)
	assert.Equal(t, "owner/repo", config.WorktreeConfigs[0].Repo)
	assert.Equal(t, model.ForgeGithub, config.WorktreeConfigs[0].Forge)
}

func TestGetConfig_ImportAbsolutePathResolvesPlatformRoot(t *testing.T) {
	importPath, err := filepath.Abs("/imports/abs.toml")
	require.NoError(t, err)

	mockOs := &testOs{
		homeDir: "/home/testuser",
		files: map[string][]byte{
			"/main/sesh.toml":            []byte(`import = ["/imports/abs.toml"]` + "\n"),
			filepath.ToSlash(importPath): []byte("[[session]]\nname = \"abs\"\npath = \"~/abs\"\n"),
		},
	}
	c := NewConfiguratorWithPath(mockOs, pathwrap.NewPath(), &runtimewrap.MockRunTime{}, "/main/sesh.toml")
	config, err := c.GetConfig()

	require.NoError(t, err)
	require.Len(t, config.SessionConfigs, 1)
	assert.Equal(t, "abs", config.SessionConfigs[0].Name)
}

// configFromTOML loads a config straight from TOML content, going through the
// same defaults and validation as a real config file.
func configFromTOML(t *testing.T, contents string) (model.Config, error) {
	t.Helper()
	mockOs := &testOs{
		homeDir: "/home/testuser",
		files:   map[string][]byte{"/main/sesh.toml": []byte(contents)},
	}
	c := NewConfiguratorWithPath(mockOs, pathwrap.NewPath(), &runtimewrap.MockRunTime{}, "/main/sesh.toml")
	return c.GetConfig()
}

func TestGetConfig_AliasAutoConnectDelayDefault(t *testing.T) {
	config, err := configFromTOML(t, "")
	assert.NoError(t, err)
	assert.Equal(t, "150ms", config.Picker.AliasAutoConnectDelay)
}

func TestGetConfig_AliasAutoConnectDelayOverride(t *testing.T) {
	config, err := configFromTOML(t, "[picker]\nalias_auto_connect_delay = \"300ms\"\n")
	assert.NoError(t, err)
	assert.Equal(t, "300ms", config.Picker.AliasAutoConnectDelay)
}

func TestGetConfig_AliasAutoConnectDelayInvalid(t *testing.T) {
	_, err := configFromTOML(t, "[picker]\nalias_auto_connect_delay = \"soon\"\n")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid alias_auto_connect_delay")
}

func TestGetConfig_NumberJump(t *testing.T) {
	config, err := configFromTOML(t, "")
	assert.NoError(t, err)
	assert.Nil(t, config.URL.NumberJump)
	assert.Equal(t, "150ms", config.URL.NumberJumpDelay)

	config, err = configFromTOML(t, "[url]\nnumber_jump = false\nnumber_jump_delay = \"400ms\"\n")
	assert.NoError(t, err)
	assert.False(t, *config.URL.NumberJump)
	assert.Equal(t, "400ms", config.URL.NumberJumpDelay)

	_, err = configFromTOML(t, "[url]\nnumber_jump_delay = \"soon\"\n")
	assert.ErrorContains(t, err, "invalid number_jump_delay")
}

func TestGetConfig_WindowPanes(t *testing.T) {
	const pane = "[[pane]]\nname = \"logs\"\n"

	t.Run("accepts a preset layout and defined panes", func(t *testing.T) {
		config, err := configFromTOML(t, pane+"[[window]]\nname = \"dev\"\npanes = [\"logs\"]\nlayout = \"main-vertical\"\n")
		assert.NoError(t, err)
		assert.Equal(t, []string{"logs"}, config.WindowConfigs[0].Panes)
	})

	t.Run("accepts a custom layout string", func(t *testing.T) {
		const layout = "bb62,80x24,0,0{40x24,0,0,0,39x24,41,0,1}"
		config, err := configFromTOML(t, pane+"[[window]]\nname = \"dev\"\npanes = [\"logs\"]\nlayout = \""+layout+"\"\n")
		assert.NoError(t, err)
		assert.Equal(t, layout, config.WindowConfigs[0].Layout)
	})

	t.Run("rejects a pane that is not defined", func(t *testing.T) {
		_, err := configFromTOML(t, "[[window]]\nname = \"dev\"\npanes = [\"logs\"]\n")
		assert.ErrorContains(t, err, `window "dev" uses pane "logs", which is not defined in config`)
	})
}

func TestGetConfig_AliasFilterPrefixDefault(t *testing.T) {
	config, err := configFromTOML(t, "")
	assert.NoError(t, err)
	require.NotNil(t, config.Picker.AliasFilterPrefix, "an absent key is filled in with the default")
	assert.Equal(t, "/", *config.Picker.AliasFilterPrefix)
}

func TestGetConfig_AliasFilterPrefixOverride(t *testing.T) {
	config, err := configFromTOML(t, "[picker]\nalias_filter_prefix = \"@\"\n")
	assert.NoError(t, err)
	require.NotNil(t, config.Picker.AliasFilterPrefix)
	assert.Equal(t, "@", *config.Picker.AliasFilterPrefix)
}

func TestGetConfig_AliasFilterPrefixDisabled(t *testing.T) {
	config, err := configFromTOML(t, "[picker]\nalias_filter_prefix = \"\"\n")
	assert.NoError(t, err)
	require.NotNil(t, config.Picker.AliasFilterPrefix,
		"an explicit empty string disables the mode and must survive the defaults")
	assert.Equal(t, "", *config.Picker.AliasFilterPrefix)
}

func TestGetConfig_AliasFilterPrefixInvalid(t *testing.T) {
	_, err := configFromTOML(t, "[picker]\nalias_filter_prefix = \"//\"\n")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "must be a single character")

	_, err = configFromTOML(t, "[picker]\nalias_filter_prefix = \" \"\n")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "must not be whitespace")
}

func TestGetConfig_SessionAliases(t *testing.T) {
	config, err := configFromTOML(t, `
[[session]]
name = "wallpaper"
path = "~/c/wallpaper"
alias = "wp"
alias_auto_connect = true

[[session]]
name = "dotfiles"
path = "~/.config"
alias = "dot"
`)
	assert.NoError(t, err)
	require.Len(t, config.SessionConfigs, 2)
	assert.Equal(t, "wp", config.SessionConfigs[0].Alias)
	assert.True(t, config.SessionConfigs[0].AliasAutoConnect)
	assert.Equal(t, "dot", config.SessionConfigs[1].Alias)
	assert.False(t, config.SessionConfigs[1].AliasAutoConnect,
		"alias_auto_connect is opt-in per session")
}

func TestGetConfig_SessionIcons(t *testing.T) {
	config, err := configFromTOML(t, `
[[session]]
name = "notes"
path = "~/second-brain"
icon = "📓"

[[session]]
name = "dotfiles"
path = "~/.config"
`)
	assert.NoError(t, err)
	require.Len(t, config.SessionConfigs, 2)
	assert.Equal(t, "📓", config.SessionConfigs[0].Icon)
	assert.Equal(t, "", config.SessionConfigs[1].Icon,
		"a session without an icon keeps its source glyph")
}

func TestGetConfig_SourceIcons(t *testing.T) {
	config, err := configFromTOML(t, `
[icons]
tmux = { icon = "T", color = "magenta" }

[icons.zoxide]
icon = "📁"
`)
	assert.NoError(t, err)
	assert.Equal(t, map[string]model.SourceIcon{
		"tmux":   {Icon: "T", Color: "magenta"},
		"zoxide": {Icon: "📁"},
	}, config.Icons)
}

func TestGetConfig_SourceIconInvalidColor(t *testing.T) {
	_, err := configFromTOML(t, "[icons]\ntmux = { color = \"purple\" }\n")
	assert.ErrorContains(t, err, `icons.tmux.color: unknown color "purple"`)
}

func TestGetConfig_SourceIconUnknownSource(t *testing.T) {
	_, err := configFromTOML(t, "[icons]\nzoxdie = { icon = \"Z\" }\n")
	assert.ErrorContains(t, err, `icons: unknown source "zoxdie"`)
}

func TestGetConfig_DuplicateAliases(t *testing.T) {
	_, err := configFromTOML(t, `
[[session]]
name = "wallpaper"
alias = "wp"

[[session]]
name = "wordpress"
alias = "WP"
`)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "duplicate alias")
	assert.Contains(t, err.Error(), "wordpress")
}

func TestGetConfig_OverlappingAliasPrefixesAllowed(t *testing.T) {
	// `w` and `wp` share a prefix on purpose: the auto-connect delay is what
	// makes them usable together.
	config, err := configFromTOML(t, `
[[session]]
name = "wallpaper"
alias = "wp"

[[session]]
name = "work"
alias = "w"
`)
	assert.NoError(t, err)
	assert.Len(t, config.SessionConfigs, 2)
}

func TestGetConfig_XDGConfigHomeNotSet(t *testing.T) {
	// When XDG_CONFIG_HOME is not set, should fall back to $HOME/.config
	configFile := testdataPath("sesh.toml")
	data, err := os.ReadFile(configFile)
	require.NoError(t, err)

	mockOs := &testOs{
		homeDir: "/home/testuser",
		// envVars not set, so XDG_CONFIG_HOME will return ""
		files: map[string][]byte{
			"/home/testuser/.config/sesh/sesh.toml": data,
		},
	}
	mockPath := pathwrap.NewPath()
	mockRuntime := &runtimewrap.MockRunTime{}

	c := NewConfigurator(mockOs, mockPath, mockRuntime)
	config, err := c.GetConfig()

	assert.NoError(t, err)
	assert.Equal(t, "echo test", config.DefaultSessionConfig.StartupCommand)
	assert.Len(t, config.SessionConfigs, 1)
	assert.Equal(t, "test-session", config.SessionConfigs[0].Name)
}

func TestValidateNameSubstitutions(t *testing.T) {
	tests := []struct {
		name    string
		rules   []model.NameSubstitution
		wantErr string
	}{
		{
			name:  "no rules is valid",
			rules: nil,
		},
		{
			name: "literal rule is valid",
			rules: []model.NameSubstitution{
				{Find: "~/c/dotfiles/.config/", Replace: ""},
			},
		},
		{
			name: "valid regex rule",
			rules: []model.NameSubstitution{
				{Find: `.*/workspace/(.*)`, Replace: "ws-$1", Regex: true},
			},
		},
		{
			name: "empty find is rejected",
			rules: []model.NameSubstitution{
				{Find: "", Replace: "x"},
			},
			wantErr: "name_substitution rule 1 has an empty find",
		},
		{
			name: "invalid regex is rejected",
			rules: []model.NameSubstitution{
				{Find: `(unterminated`, Replace: "x", Regex: true},
			},
			wantErr: "invalid name_substitution regex",
		},
		{
			name: "an invalid find that is not a regex is allowed as a literal",
			rules: []model.NameSubstitution{
				{Find: `(unterminated`, Replace: "x"},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateNameSubstitutions(&model.Config{NameSubstitutions: test.rules})
			if test.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), test.wantErr)
		})
	}
}

func TestGetConfig_SortOrderFlat(t *testing.T) {
	config, err := configFromTOML(t, "sort_order = [\"tmux\", \"config\", \"zoxide\"]\n")
	assert.NoError(t, err)
	assert.Equal(t, []model.SortGroup{{"running"}, {"config"}, {"zoxide"}}, config.SortOrder.SortGroups())
}

func TestGetConfig_SortOrderNestedGroup(t *testing.T) {
	config, err := configFromTOML(t, "sort_order = [\"tmux\", [\"config\", \"zoxide\"]]\n")
	assert.NoError(t, err)
	assert.Equal(t, []model.SortGroup{{"running"}, {"config", "zoxide"}}, config.SortOrder.SortGroups())
}

func TestGetConfig_SortOrderNestedGroupStrictMode(t *testing.T) {
	config, err := configFromTOML(t, "strict_mode = true\nsort_order = [\"tmux\", [\"config\", \"zoxide\"]]\n")
	assert.NoError(t, err)
	assert.Equal(t, []model.SortGroup{{"running"}, {"config", "zoxide"}}, config.SortOrder.SortGroups())
}

func TestGetConfig_SortOrderIgnoresUnusableEntries(t *testing.T) {
	config, err := configFromTOML(t, "sort_order = [\"tmux\", 7, [], [\"config\", 3]]\n")
	assert.NoError(t, err)
	assert.Equal(t, []model.SortGroup{{"running"}, {"config"}}, config.SortOrder.SortGroups(),
		"a malformed sort_order costs the ordering it asked for, never the sessions")
}

func TestGetConfig_GroupSeparator(t *testing.T) {
	config, err := configFromTOML(t, "")
	assert.NoError(t, err)
	assert.False(t, config.Picker.GroupSeparator, "opt-in")

	config, err = configFromTOML(t, "[picker]\ngroup_separator = true\n")
	assert.NoError(t, err)
	assert.True(t, config.Picker.GroupSeparator)
}

func TestGetConfig_Pointer(t *testing.T) {
	config, err := configFromTOML(t, "")
	assert.NoError(t, err)
	assert.Equal(t, "> ", config.Picker.Pointer, "the default marker")

	config, err = configFromTOML(t, "[picker]\npointer = \"❯ \"\n")
	assert.NoError(t, err)
	assert.Equal(t, "❯ ", config.Picker.Pointer)
}

func TestGetConfig_LegacyTUITable(t *testing.T) {
	config, err := configFromTOML(t, "[tui]\nprompt = \"$ \"\n")
	assert.NoError(t, err)
	assert.Equal(t, "$ ", config.Picker.Prompt)

	config, err = configFromTOML(t, "[tui]\nprompt = \"$ \"\n[picker]\nprompt = \"# \"\n")
	assert.NoError(t, err)
	assert.Equal(t, "# ", config.Picker.Prompt, "[picker] wins over the old [tui] name")
}

func TestGetConfig_PickerKeys(t *testing.T) {
	config, err := configFromTOML(t, "[picker.keys]\nswap = [\"ctrl+d\"]\n")
	assert.NoError(t, err)
	assert.Equal(t, []string{"ctrl+d"}, config.Picker.Keys["swap"])

	_, err = configFromTOML(t, "[picker.keys]\nswpa = [\"ctrl+d\"]\n")
	assert.ErrorContains(t, err, `unknown [picker.keys] action "swpa"`)
}

func TestGetConfig_Scripts(t *testing.T) {
	config, err := configFromTOML(t, "[scripts]\ntarget = \"window\"\nkeep = true\n")
	assert.NoError(t, err)
	assert.Equal(t, model.ScriptsConfig{Target: model.ScriptWindow, Keep: true}, config.Scripts)

	config, err = configFromTOML(t, "strict_mode = true\n[scripts]\ntarget = \"window\"\n[scripts.defaults]\nhud = \"hud --page repo\"\n")
	assert.NoError(t, err)
	assert.Equal(t, model.ScriptsConfig{
		Target:   model.ScriptWindow,
		Defaults: map[string]string{"hud": "hud --page repo"},
	}, config.Scripts)

	_, err = configFromTOML(t, "[scripts]\ntarget = \"pane\"\n")
	assert.ErrorContains(t, err, `invalid [scripts] target "pane"`)
}
