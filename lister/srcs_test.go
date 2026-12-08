package lister

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/joshmedeski/sesh/v2/model"
)

func TestSortSources(t *testing.T) {
	defaultSources := []string{"running", "config", "tmuxinator", "zoxide"}
	tests := map[string]struct {
		sortOrder model.SortOrder
		expected  []string
	}{
		"a normal configuration": {
			sortOrder: model.SortOrder{"tmuxinator", "zoxide", "config", "running"},
			expected:  []string{"tmuxinator", "zoxide", "config", "running"},
		},
		"empty configuration": {
			sortOrder: model.SortOrder{},
			expected:  []string{"running", "config", "tmuxinator", "zoxide"},
		},
		"partial configuration": {
			sortOrder: model.SortOrder{"tmuxinator"},
			expected:  []string{"tmuxinator", "running", "config", "zoxide"},
		},
		"superfluous elements": {
			sortOrder: model.SortOrder{"tmuxinator", "apple", "zoxide", "banana", "config", "chocolate", "running"},
			expected:  []string{"tmuxinator", "zoxide", "config", "running"},
		},
		"configuration with capitalization": {
			sortOrder: model.SortOrder{"tMuxiNator", "Zoxide", "conFIg", "running"},
			expected:  []string{"tmuxinator", "zoxide", "config", "running"},
		},
		"configuration with duplicate elements": {
			sortOrder: model.SortOrder{"tmuxinator", "zoxide", "tmuxinator", "config", "tmuxinator", "running", "tmuxinator", "tmuxinator"},
			expected:  []string{"zoxide", "config", "running", "tmuxinator"},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			actual := sortSources(defaultSources, tt.sortOrder)
			assert.Equal(t, tt.expected, actual)
		})
	}
}

func TestGroupSources(t *testing.T) {
	defaultSources := []string{"running", "config", "tmuxinator", "zoxide"}
	tests := map[string]struct {
		sortOrder model.SortOrder
		expected  [][]string
	}{
		"no sort order leaves every source on its own": {
			sortOrder: nil,
			expected:  [][]string{{"running"}, {"config"}, {"tmuxinator"}, {"zoxide"}},
		},
		"a flat sort order leaves every source on its own": {
			sortOrder: model.SortOrder{"zoxide", "running", "config", "tmuxinator"},
			expected:  [][]string{{"zoxide"}, {"running"}, {"config"}, {"tmuxinator"}},
		},
		"a nested entry merges its sources into one group": {
			sortOrder: model.SortOrder{"running", []string{"config", "zoxide"}, "tmuxinator"},
			expected:  [][]string{{"running"}, {"config", "zoxide"}, {"tmuxinator"}},
		},
		"a nested entry decoded from toml merges too": {
			sortOrder: model.SortOrder{"running", []any{"config", "zoxide"}},
			expected:  [][]string{{"running"}, {"config", "zoxide"}, {"tmuxinator"}},
		},
		"unlisted sources trail as groups of one": {
			sortOrder: model.SortOrder{[]string{"zoxide", "running"}},
			expected:  [][]string{{"zoxide", "running"}, {"config"}, {"tmuxinator"}},
		},
		"a source named twice joins the last group that claims it": {
			sortOrder: model.SortOrder{[]string{"running", "zoxide"}, []string{"config", "zoxide"}},
			expected:  [][]string{{"running"}, {"config", "zoxide"}, {"tmuxinator"}},
		},
		"a group naming only inactive sources is skipped": {
			sortOrder: model.SortOrder{[]string{"apple", "banana"}, "zoxide"},
			expected:  [][]string{{"zoxide"}, {"running"}, {"config"}, {"tmuxinator"}},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.expected, groupSources(defaultSources, tt.sortOrder))
		})
	}
}

func TestSrcs(t *testing.T) {
	tests := []struct {
		name     string
		expected []string
		opts     ListOptions
	}{
		{
			name:     "All options are false",
			opts:     ListOptions{},
			expected: []string{"running", "config", "tmuxinator", "zoxide"},
		},
		{
			name:     "Only Tmux is true",
			opts:     ListOptions{Running: true},
			expected: []string{"running"},
		},
		{
			name:     "Only Config is true",
			opts:     ListOptions{Config: true},
			expected: []string{"config"},
		},
		{
			name:     "Only Zoxide is true",
			opts:     ListOptions{Zoxide: true},
			expected: []string{"zoxide"},
		},
		{
			name:     "Tmux and Config are true",
			opts:     ListOptions{Running: true, Config: true},
			expected: []string{"running", "config"},
		},
		{
			name:     "Tmux and Zoxide are true",
			opts:     ListOptions{Running: true, Zoxide: true},
			expected: []string{"running", "zoxide"},
		},
		{
			name:     "Config and Zoxide are true",
			opts:     ListOptions{Config: true, Zoxide: true},
			expected: []string{"config", "zoxide"},
		},
		{
			name:     "All options are true",
			opts:     ListOptions{Running: true, Config: true, Zoxide: true},
			expected: []string{"running", "config", "zoxide"},
		},
		{
			name:     "Only Panes is true",
			opts:     ListOptions{Panes: true},
			expected: []string{"pane"},
		},
		{
			name:     "Panes with Tmux",
			opts:     ListOptions{Panes: true, Running: true},
			expected: []string{"running", "pane"},
		},
		{
			name:     "Panes with Zoxide",
			opts:     ListOptions{Panes: true, Zoxide: true},
			expected: []string{"zoxide", "pane"},
		},
		{
			name:     "Panes with all sources",
			opts:     ListOptions{Panes: true, Running: true, Config: true, Zoxide: true, Sources: []string{"tmuxinator"}},
			expected: []string{"running", "config", "tmuxinator", "zoxide", "pane"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := &RealLister{sources: SourceSet{Enabled: []model.SourceConfig{{Name: "tmuxinator"}}}}
			result := l.RequestedSources(tt.opts)
			assert.Equal(t, tt.expected, result)
		})
	}
}
