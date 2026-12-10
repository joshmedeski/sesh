package model

import "slices"

type Src string

const (
	SrcRunning        Src = "running"
	SrcPane           Src = "pane"
	SrcConfig         Src = "config"
	SrcZoxide         Src = "zoxide"
	SrcDir            Src = "dir"
	SrcConfigWildcard Src = "config_wildcard"
	SrcURL            Src = "url"
)

var CoreSources = []Src{SrcRunning, SrcPane, SrcConfig, SrcZoxide}

var BuiltinSources = []SourceConfig{{
	Name:           "tmuxinator",
	Mux:            "tmux",
	ListCommand:    "tmuxinator list -n | tail -n +2",
	ConnectCommand: "tmuxinator start --no-attach --name {} {}",
}}

func IsCoreSource(name string) bool {
	return slices.Contains(CoreSources, Src(CanonicalSource(name)))
}

// Sources returns the built-in sources followed by the configured ones in
// config order. A configured source replaces the built-in of the same name.
func Sources(configured []SourceConfig) []SourceConfig {
	sources := make([]SourceConfig, 0, len(BuiltinSources)+len(configured))
	for _, builtin := range BuiltinSources {
		if !slices.ContainsFunc(configured, func(s SourceConfig) bool { return s.Name == builtin.Name }) {
			sources = append(sources, builtin)
		}
	}
	return append(sources, configured...)
}
