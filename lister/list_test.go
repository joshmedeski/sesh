package lister

import (
	"fmt"
	"testing"

	"github.com/joshmedeski/sesh/v2/home"
	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/tmux"
	"github.com/joshmedeski/sesh/v2/tmuxinator"
	"github.com/joshmedeski/sesh/v2/zoxide"
	"github.com/stretchr/testify/assert"
)

func TestHideDuplicates(t *testing.T) {
	tests := []struct {
		name              string
		tmuxSessions      []*model.MuxSession
		zoxideResults     []*model.ZoxideResult
		configSessions    []model.SessionConfig
		tmuxinatorConfigs []*model.TmuxinatorConfig
		homeShortenHome   map[string]string
		expectedNames     []string
	}{
		{
			name: "no duplicates",
			tmuxSessions: []*model.MuxSession{
				{Name: "session1", Path: "/path/to/session1"},
			},
			zoxideResults: []*model.ZoxideResult{
				{Path: "/path/to/session2", Score: 1.0},
			},
			homeShortenHome: map[string]string{
				"/path/to/session2": "session2",
			},
			expectedNames: []string{"session1", "session2"},
		},
		{
			name: "name_collision_kept_when_paths_differ",
			tmuxSessions: []*model.MuxSession{
				{Name: "dev", Path: "/path/to/dev1"},
			},
			zoxideResults: []*model.ZoxideResult{
				{Path: "/path/to/dev2", Score: 1.0},
			},
			homeShortenHome: map[string]string{
				"/path/to/dev2": "dev",
			},
			expectedNames: []string{"dev", "dev"},
		},
		{
			name: "path duplicates only",
			tmuxSessions: []*model.MuxSession{
				{Name: "dev1", Path: "/path/to/dev"},
			},
			zoxideResults: []*model.ZoxideResult{
				{Path: "/path/to/dev", Score: 1.0},
			},
			homeShortenHome: map[string]string{
				"/path/to/dev": "dev2",
			},
			expectedNames: []string{"dev1"},
		},
		{
			name: "tmuxinator_and_zoxide_kept_no_rule_between_them",
			tmuxinatorConfigs: []*model.TmuxinatorConfig{
				{Name: "dev"},
			},
			zoxideResults: []*model.ZoxideResult{
				{Path: "/path/to/dev", Score: 1.0},
			},
			homeShortenHome: map[string]string{
				"/path/to/dev": "dev",
			},
			expectedNames: []string{"dev", "dev"},
		},
		{
			name: "order preservation",
			tmuxSessions: []*model.MuxSession{
				{Name: "a", Path: "/path/to/a"},
			},
			zoxideResults: []*model.ZoxideResult{
				{Path: "/path/to/b", Score: 1.0},
			},
			configSessions: []model.SessionConfig{
				{Name: "a", Path: "/path/to/c"},
			},
			homeShortenHome: map[string]string{
				"/path/to/b": "b",
			},
			expectedNames: []string{"a", "b"},
		},
		{
			name:              "empty input",
			tmuxSessions:      []*model.MuxSession{},
			zoxideResults:     []*model.ZoxideResult{},
			configSessions:    []model.SessionConfig{},
			tmuxinatorConfigs: []*model.TmuxinatorConfig{},
			expectedNames:     []string{},
		},
		{
			name: "single session",
			tmuxSessions: []*model.MuxSession{
				{Name: "single", Path: "/path/to/single"},
			},
			expectedNames: []string{"single"},
		},
		{
			name: "all duplicates",
			tmuxSessions: []*model.MuxSession{
				{Name: "dup", Path: "/path/to/dup"},
			},
			zoxideResults: []*model.ZoxideResult{
				{Path: "/path/to/dup", Score: 1.0},
			},
			configSessions: []model.SessionConfig{
				{Name: "dup", Path: "/path/to/dup"},
			},
			homeShortenHome: map[string]string{
				"/path/to/dup": "dup",
			},
			expectedNames: []string{"dup"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup mocks
			mockTmux := new(tmux.MockTmux)
			mockZoxide := new(zoxide.MockZoxide)
			mockHome := new(home.MockHome)
			mockTmuxinator := new(tmuxinator.MockTmuxinator)

			// Set up mocks for all sources that have data (including empty data)
			if tt.tmuxSessions != nil {
				mockTmux.On("ListSessions").Return(tt.tmuxSessions, nil)
			}
			if tt.zoxideResults != nil {
				mockZoxide.On("ListResults").Return(tt.zoxideResults, nil)
				for path, shortened := range tt.homeShortenHome {
					mockHome.On("ShortenHome", path).Return(shortened, nil)
				}
			}
			if tt.configSessions != nil {
				for _, session := range tt.configSessions {
					mockHome.On("ExpandPath", session.Path).Return(session.Path, nil)
				}
			}
			if tt.tmuxinatorConfigs != nil {
				mockTmuxinator.On("List").Return(tt.tmuxinatorConfigs, nil)
			}

			config := model.Config{
				SessionConfigs: tt.configSessions,
			}

			lister := NewLister(config, mockHome, mockTmux, mockZoxide, mockTmuxinator, nil, nil, nil)

			// Call the actual List function with HideDuplicates
			result, err := lister.List(ListOptions{
				Running:        tt.tmuxSessions != nil,
				Zoxide:         tt.zoxideResults != nil,
				Config:         tt.configSessions != nil,
				Tmuxinator:     tt.tmuxinatorConfigs != nil,
				HideDuplicates: true,
			})

			assert.NoError(t, err)
			assert.Equal(t, len(tt.expectedNames), len(result.OrderedIndex))

			for i, expectedName := range tt.expectedNames {
				if i < len(result.OrderedIndex) {
					session := result.Directory[result.OrderedIndex[i]]
					assert.Equal(t, expectedName, session.Name)
				}
			}

			// Verify all mocks were called
			mockTmux.AssertExpectations(t)
			mockZoxide.AssertExpectations(t)
			mockTmuxinator.AssertExpectations(t)
		})
	}
}

func TestHideAttachedBeforeHideDuplicates(t *testing.T) {
	mockTmux := new(tmux.MockTmux)
	mockZoxide := new(zoxide.MockZoxide)
	mockHome := new(home.MockHome)
	mockTmuxinator := new(tmuxinator.MockTmuxinator)

	mockTmux.On("ListSessions").Return([]*model.MuxSession{
		{Name: "project", Path: "/p", Attached: 1},
	}, nil)
	mockHome.On("ExpandPath", "/p").Return("/p", nil)

	config := model.Config{
		SessionConfigs: []model.SessionConfig{{Name: "project", Path: "/p"}},
	}
	l := NewLister(config, mockHome, mockTmux, mockZoxide, mockTmuxinator, nil, nil, nil)

	result, err := l.List(ListOptions{
		Running:        true,
		Config:         true,
		HideAttached:   true,
		HideDuplicates: true,
	})
	assert.NoError(t, err)
	assert.Equal(t, 1, len(result.OrderedIndex))
	kept := result.Directory[result.OrderedIndex[0]]
	assert.Equal(t, "config", kept.Src)
	assert.Equal(t, "project", kept.Name)
}

func TestHideAttachedHidesMatchingZoxideWhenDeduping(t *testing.T) {
	for _, hideDuplicates := range []bool{true, false} {
		t.Run(fmt.Sprintf("hideDuplicates=%v", hideDuplicates), func(t *testing.T) {
			mockTmux := new(tmux.MockTmux)
			mockZoxide := new(zoxide.MockZoxide)
			mockHome := new(home.MockHome)
			mockTmuxinator := new(tmuxinator.MockTmuxinator)

			mockTmux.On("ListSessions").Return([]*model.MuxSession{
				{Name: "project", Path: "/p", Attached: 1},
			}, nil)
			mockZoxide.On("ListResults").Return([]*model.ZoxideResult{
				{Path: "/p", Score: 1},
				{Path: "/other", Score: 1},
			}, nil)
			mockHome.On("ShortenHome", "/p").Return("/p", nil)
			mockHome.On("ShortenHome", "/other").Return("/other", nil)

			l := NewLister(model.Config{}, mockHome, mockTmux, mockZoxide, mockTmuxinator, nil, nil, nil)

			result, err := l.List(ListOptions{
				Running:        true,
				Zoxide:         true,
				HideAttached:   true,
				HideDuplicates: hideDuplicates,
			})
			assert.NoError(t, err)
			var paths []string
			for _, idx := range result.OrderedIndex {
				paths = append(paths, result.Directory[idx].Path)
			}
			if hideDuplicates {
				assert.Equal(t, []string{"/other"}, paths)
			} else {
				assert.Equal(t, []string{"/p", "/other"}, paths)
			}
		})
	}
}

func TestBlacklistedFlag(t *testing.T) {
	tests := []struct {
		name          string
		blacklist     []string
		tmuxSessions  []*model.MuxSession
		blacklisted   bool
		expectedNames []string
	}{
		{
			name:      "flag on, some sessions match patterns",
			blacklist: []string{"^scratch$", "^temp"},
			tmuxSessions: []*model.MuxSession{
				{Name: "scratch", Path: "/path/to/scratch"},
				{Name: "work", Path: "/path/to/work"},
				{Name: "temporary", Path: "/path/to/temporary"},
			},
			blacklisted:   true,
			expectedNames: []string{"scratch", "temporary"},
		},
		{
			name:      "flag on, no sessions match patterns",
			blacklist: []string{"^nomatch$"},
			tmuxSessions: []*model.MuxSession{
				{Name: "alpha", Path: "/path/to/alpha"},
				{Name: "beta", Path: "/path/to/beta"},
			},
			blacklisted:   true,
			expectedNames: []string{},
		},
		{
			name:      "flag on, empty blacklist in config",
			blacklist: []string{},
			tmuxSessions: []*model.MuxSession{
				{Name: "alpha", Path: "/path/to/alpha"},
			},
			blacklisted:   true,
			expectedNames: []string{},
		},
		{
			name:      "flag off preserves existing hide-blacklisted behavior",
			blacklist: []string{"^scratch$"},
			tmuxSessions: []*model.MuxSession{
				{Name: "scratch", Path: "/path/to/scratch"},
				{Name: "work", Path: "/path/to/work"},
			},
			blacklisted:   false,
			expectedNames: []string{"work"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockTmux := new(tmux.MockTmux)
			mockZoxide := new(zoxide.MockZoxide)
			mockHome := new(home.MockHome)
			mockTmuxinator := new(tmuxinator.MockTmuxinator)

			mockTmux.On("ListSessions").Return(tt.tmuxSessions, nil)

			config := model.Config{Blacklist: tt.blacklist}
			lister := NewLister(config, mockHome, mockTmux, mockZoxide, mockTmuxinator, nil, nil, nil)

			result, err := lister.List(ListOptions{
				Running:     true,
				Blacklisted: tt.blacklisted,
			})

			assert.NoError(t, err)
			assert.Equal(t, len(tt.expectedNames), len(result.OrderedIndex))
			for i, expectedName := range tt.expectedNames {
				if i < len(result.OrderedIndex) {
					session := result.Directory[result.OrderedIndex[i]]
					assert.Equal(t, expectedName, session.Name)
				}
			}

			mockTmux.AssertExpectations(t)
		})
	}
}

func TestList_ShowWindows(t *testing.T) {
	newLister := func(showWindows bool, mockTmux *tmux.MockTmux) Lister {
		config := model.Config{}
		config.TUI.ShowWindows = showWindows
		return NewLister(config, new(home.MockHome), mockTmux, new(zoxide.MockZoxide), new(tmuxinator.MockTmuxinator), nil, nil, nil)
	}

	t.Run("attaches window names when enabled", func(t *testing.T) {
		mockTmux := new(tmux.MockTmux)
		mockTmux.On("ListSessions").Return([]*model.MuxSession{
			{Name: "sesh", Path: "/p"},
		}, nil)
		mockTmux.EXPECT().ListAllWindowNames("").Return(map[string][]string{
			"sesh": {"editor", "server"},
		}, nil).Once()

		result, err := newLister(true, mockTmux).List(ListOptions{Running: true})
		assert.NoError(t, err)
		session := result.Directory[result.OrderedIndex[0]]
		assert.Equal(t, []string{"editor", "server"}, session.WindowNames)
		// One tmux call for all sessions, not one per session.
		mockTmux.AssertExpectations(t)
	})

	t.Run("does not call tmux when disabled", func(t *testing.T) {
		mockTmux := new(tmux.MockTmux)
		mockTmux.On("ListSessions").Return([]*model.MuxSession{
			{Name: "sesh", Path: "/p"},
		}, nil)

		result, err := newLister(false, mockTmux).List(ListOptions{Running: true})
		assert.NoError(t, err)
		session := result.Directory[result.OrderedIndex[0]]
		assert.Nil(t, session.WindowNames)
		mockTmux.AssertNotCalled(t, "ListAllWindowNames")
	})

	t.Run("does not call tmux when tmux is not a listed source", func(t *testing.T) {
		mockTmux := new(tmux.MockTmux)

		_, err := newLister(true, mockTmux).List(ListOptions{Config: true})
		assert.NoError(t, err)
		mockTmux.AssertNotCalled(t, "ListAllWindowNames")
	})
}

func TestMergedSortOrderGroup(t *testing.T) {
	mockTmux := new(tmux.MockTmux)
	mockZoxide := new(zoxide.MockZoxide)
	mockHome := new(home.MockHome)
	mockTmuxinator := new(tmuxinator.MockTmuxinator)

	mockTmux.On("ListSessions").Return([]*model.MuxSession{
		{Name: "live", Path: "/live"},
	}, nil)
	mockZoxide.On("ListResults").Return([]*model.ZoxideResult{
		{Path: "/hot", Score: 90},
		{Path: "/notes", Score: 20},
		{Path: "/cold", Score: 1},
	}, nil)
	for path, short := range map[string]string{"/hot": "hot", "/notes": "notes", "/cold": "cold"} {
		mockHome.On("ShortenHome", path).Return(short, nil)
	}
	mockHome.On("ExpandPath", "/notes").Return("/notes", nil)
	mockHome.On("ExpandPath", "/never").Return("/never", nil)

	config := model.Config{
		// "notes" is a config session zoxide also knows: it should sort by the
		// score zoxide has for its path, not by coming from the config source.
		SessionConfigs: []model.SessionConfig{
			{Name: "notes-cfg", Path: "/notes"},
			{Name: "never-cfg", Path: "/never"},
		},
		SortOrder: model.SortOrder{"running", []string{"config", "zoxide"}},
	}
	l := NewLister(config, mockHome, mockTmux, mockZoxide, mockTmuxinator, nil, nil, nil)

	result, err := l.List(ListOptions{Running: true, Config: true, Zoxide: true})
	assert.NoError(t, err)

	names := make([]string, 0, len(result.OrderedIndex))
	groups := make([]int, 0, len(result.OrderedIndex))
	for _, key := range result.OrderedIndex {
		names = append(names, result.Directory[key].Name)
		groups = append(groups, result.Directory[key].Group)
	}

	// tmux stays pinned in its own group; config and zoxide interleave by
	// score, and the config session zoxide has never seen trails the group.
	assert.Equal(t, []string{"live", "hot", "notes-cfg", "notes", "cold", "never-cfg"}, names)
	assert.Equal(t, []int{0, 1, 1, 1, 1, 1}, groups)
}

func TestListOptionsSortOrderOverridesConfig(t *testing.T) {
	mockTmux := new(tmux.MockTmux)
	mockZoxide := new(zoxide.MockZoxide)
	mockHome := new(home.MockHome)
	mockTmuxinator := new(tmuxinator.MockTmuxinator)

	mockTmux.On("ListSessions").Return([]*model.MuxSession{{Name: "live", Path: "/live"}}, nil)
	mockZoxide.On("ListResults").Return([]*model.ZoxideResult{
		{Path: "/hot", Score: 90},
		{Path: "/cold", Score: 1},
	}, nil)
	mockHome.On("ShortenHome", "/hot").Return("hot", nil)
	mockHome.On("ShortenHome", "/cold").Return("cold", nil)
	mockHome.On("ExpandPath", "/hot").Return("/hot", nil)

	config := model.Config{
		SessionConfigs: []model.SessionConfig{{Name: "notes-cfg", Path: "/hot"}},
		SortOrder:      model.SortOrder{"zoxide", "config", "running"},
	}
	l := NewLister(config, mockHome, mockTmux, mockZoxide, mockTmuxinator, nil, nil, nil)

	result, err := l.List(ListOptions{
		Running: true, Config: true, Zoxide: true,
		SortOrder: model.SortOrder{"running", []any{"config", "zoxide"}},
	})
	assert.NoError(t, err)

	names := make([]string, 0, len(result.OrderedIndex))
	groups := make([]int, 0, len(result.OrderedIndex))
	for _, key := range result.OrderedIndex {
		names = append(names, result.Directory[key].Name)
		groups = append(groups, result.Directory[key].Group)
	}
	assert.Equal(t, []string{"live", "notes-cfg", "hot", "cold"}, names)
	assert.Equal(t, []int{0, 1, 1, 1}, groups)
}

func TestFlatSortOrderKeepsSourceBlocks(t *testing.T) {
	mockTmux := new(tmux.MockTmux)
	mockZoxide := new(zoxide.MockZoxide)
	mockHome := new(home.MockHome)
	mockTmuxinator := new(tmuxinator.MockTmuxinator)

	mockZoxide.On("ListResults").Return([]*model.ZoxideResult{
		{Path: "/hot", Score: 90},
	}, nil)
	mockHome.On("ShortenHome", "/hot").Return("hot", nil)
	mockHome.On("ExpandPath", "/never").Return("/never", nil)

	config := model.Config{
		SessionConfigs: []model.SessionConfig{{Name: "never-cfg", Path: "/never"}},
		SortOrder:      model.SortOrder{"config", "zoxide"},
	}
	l := NewLister(config, mockHome, mockTmux, mockZoxide, mockTmuxinator, nil, nil, nil)

	result, err := l.List(ListOptions{Config: true, Zoxide: true})
	assert.NoError(t, err)

	names := make([]string, 0, len(result.OrderedIndex))
	groups := make([]int, 0, len(result.OrderedIndex))
	for _, key := range result.OrderedIndex {
		names = append(names, result.Directory[key].Name)
		groups = append(groups, result.Directory[key].Group)
	}
	// Unmerged, the unscored config session still leads its own block.
	assert.Equal(t, []string{"never-cfg", "hot"}, names)
	assert.Equal(t, []int{0, 1}, groups)
}
