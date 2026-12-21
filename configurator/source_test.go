package configurator

import (
	"testing"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/pathwrap"
	"github.com/joshmedeski/sesh/v2/runtimewrap"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func loadTestConfig(t *testing.T, files map[string]string) (model.Config, error) {
	t.Helper()
	contents := make(map[string][]byte, len(files))
	for path, content := range files {
		contents[path] = []byte(content)
	}
	mockOs := &testOs{homeDir: "/home/testuser", files: contents}
	return NewConfiguratorWithPath(mockOs, pathwrap.NewPath(), &runtimewrap.MockRunTime{}, "/main/sesh.toml").GetConfig()
}

func TestGetConfig_Sources(t *testing.T) {
	config, err := loadTestConfig(t, map[string]string{"/main/sesh.toml": `
default_sources = ["tmux", "devbox", "tmuxinator", "zoxide"]

[[source]]
name = "devbox"
list_command = "grep '^Host ' ~/.ssh/config | awk '{print $2}'"
startup_command = "ssh {}"
mux = "tmux"

[icons.devbox]
icon = "D"
color = "cyan"
`})

	require.NoError(t, err)
	assert.Equal(t, []string{"tmux", "devbox", "tmuxinator", "zoxide"}, config.DefaultSources)
	assert.Equal(t, []model.SourceConfig{{
		Name:           "devbox",
		ListCommand:    "grep '^Host ' ~/.ssh/config | awk '{print $2}'",
		StartupCommand: "ssh {}",
		Mux:            "tmux",
	}}, config.SourceConfigs)
}

func TestGetConfig_ImportsSourceConfigs(t *testing.T) {
	config, err := loadTestConfig(t, map[string]string{
		"/main/sesh.toml":                       "import = [\"~/imports/tmuxifier.toml\"]\n[[source]]\nname = \"devbox\"\nlist_command = \"hosts\"\n",
		"/home/testuser/imports/tmuxifier.toml": "[[source]]\nname = \"tmuxifier\"\nlist_command = \"tmuxifier list-sessions\"\n",
	})

	require.NoError(t, err)
	require.Len(t, config.SourceConfigs, 2)
	assert.Equal(t, "devbox", config.SourceConfigs[0].Name)
	assert.Equal(t, "tmuxifier", config.SourceConfigs[1].Name)
}

func TestGetConfig_UserSourceMayReplaceBuiltinTmuxinator(t *testing.T) {
	_, err := loadTestConfig(t, map[string]string{
		"/main/sesh.toml": "[[source]]\nname = \"tmuxinator\"\nlist_command = \"ls ~/.tmuxinator\"\n",
	})

	assert.NoError(t, err)
}

func TestGetConfig_SourceValidation(t *testing.T) {
	tests := []struct {
		name   string
		config string
		want   string
	}{
		{"missing name", "[[source]]\nlist_command = \"x\"\n", "[[source]] block 1 has no name"},
		{"missing list_command", "[[source]]\nname = \"devbox\"\n", `source "devbox" has no list_command`},
		{"core name", "[[source]]\nname = \"zoxide\"\nlist_command = \"x\"\n", `source "zoxide" is a built-in source name`},
		{"legacy alias", "[[source]]\nname = \"tmux\"\nlist_command = \"x\"\n", `source "tmux" is a built-in source name`},
		{"pane alias", "[[source]]\nname = \"tmux-pane\"\nlist_command = \"x\"\n", `source "tmux-pane" is a built-in source name`},
		{"duplicate", "[[source]]\nname = \"a\"\nlist_command = \"x\"\n[[source]]\nname = \"a\"\nlist_command = \"y\"\n", `source "a" is defined more than once`},
		{"unknown default source", "default_sources = [\"running\", \"nope\"]\n", `default_sources: unknown source "nope"`},
		{"unknown icon source", "[icons.nope]\nicon = \"N\"\n", `icons: unknown source "nope"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := loadTestConfig(t, map[string]string{"/main/sesh.toml": tt.config})
			assert.ErrorContains(t, err, tt.want)
		})
	}
}
