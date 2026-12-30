package lister

import (
	"fmt"
	"log"
	"testing"
	"time"

	"github.com/joshmedeski/sesh/v2/home"
	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/mux"
	"github.com/joshmedeski/sesh/v2/tmux"
	"github.com/joshmedeski/sesh/v2/zoxide"
	"github.com/stretchr/testify/assert"
)

func TestListMuxSessions(t *testing.T) {
	mockTmux := new(tmux.MockTmux)
	t.Run("should list tmux sessions", func(t *testing.T) {
		const timeFormat = "2006-01-02 15:04:05 -0700 MST"
		createdFA, _ := time.Parse(timeFormat, "2024-04-25 19:02:45 -0500 CDT")
		lastAttachedFA, _ := time.Parse(timeFormat, "2024-04-25 19:30:06 -0500 CDT")
		activityFA, _ := time.Parse(timeFormat, "2024-04-25 19:44:06 -0500 CDT")
		firstAttached := model.MuxSession{
			Created:           &createdFA,
			LastAttached:      &lastAttachedFA,
			Activity:          &activityFA,
			Group:             "",
			Path:              "/Users/joshmedeski/c/sesh/main",
			Name:              "sesh/main",
			ID:                "$1",
			AttachedList:      []string{""},
			GroupList:         []string{""},
			GroupAttachedList: []string{""},
			Stack:             []int{2, 1},
			Alerts:            []string{},
			GroupSize:         0,
			GroupAttached:     0,
			Attached:          0,
			Windows:           2,
			Format:            true,
			GroupManyAttached: false,
			Grouped:           false,
			ManyAttached:      false,
			Marked:            false,
		}

		createdLA, _ := time.Parse(timeFormat, "2024-04-25 19:02:45 -0500 CDT")
		lastAttachedLA, _ := time.Parse(timeFormat, "2024-04-25 19:44:06 -0500 CDT")
		activityLA, _ := time.Parse(timeFormat, "2024-04-25 19:44:06 -0500 CDT")
		lastAttached := model.MuxSession{
			Created:           &createdLA,
			LastAttached:      &lastAttachedLA,
			Activity:          &activityLA,
			Group:             "",
			Path:              "/Users/joshmedeski/c/sesh/v2",
			Name:              "sesh/v2",
			ID:                "$1",
			AttachedList:      []string{""},
			GroupList:         []string{""},
			GroupAttachedList: []string{""},
			Stack:             []int{2, 1},
			Alerts:            []string{},
			GroupSize:         0,
			GroupAttached:     0,
			Attached:          0,
			Windows:           2,
			Format:            true,
			GroupManyAttached: false,
			Grouped:           false,
			ManyAttached:      false,
			Marked:            false,
		}
		mockTmux.On("ListSessions").Return([]*model.MuxSession{&firstAttached, &lastAttached}, nil)

		mockConfig := model.Config{}
		mockHome := new(home.MockHome)
		mockZoxide := new(zoxide.MockZoxide)
		lister := NewLister(mockConfig, mockHome, mockTmux, mockZoxide, nil, SourceSet{}, nil, nil, nil)

		realLister, ok := lister.(*RealLister)
		if !ok {
			log.Fatal("Cannot convert lister to *RealLister")
		}

		sessions, err := listMux(realLister)
		assert.Equal(t, "running:sesh/main", sessions.OrderedIndex[0])
		assert.Equal(t, "sesh/main", sessions.Directory["running:sesh/main"].Name)
		assert.Equal(t, "running:sesh/v2", sessions.OrderedIndex[1])
		assert.Equal(t, nil, err)
	})
}

func makeTmuxSession(name, path string) *model.MuxSession {
	return &model.MuxSession{
		Name:    name,
		Path:    path,
		ID:      "$1",
		Windows: 1,
	}
}

func TestGetLastMuxSession(t *testing.T) {
	tests := []struct {
		name      string
		sessions  []*model.MuxSession
		blacklist []string
		wantName  string
		wantOk    bool
	}{
		{
			name: "no blacklist returns second session",
			sessions: []*model.MuxSession{
				makeTmuxSession("current", "/tmp/current"),
				makeTmuxSession("previous", "/tmp/previous"),
				makeTmuxSession("oldest", "/tmp/oldest"),
			},
			blacklist: nil,
			wantName:  "previous",
			wantOk:    true,
		},
		{
			name: "second session blacklisted skips to next",
			sessions: []*model.MuxSession{
				makeTmuxSession("current", "/tmp/current"),
				makeTmuxSession("blocked", "/tmp/blocked"),
				makeTmuxSession("fallback", "/tmp/fallback"),
			},
			blacklist: []string{"blocked"},
			wantName:  "fallback",
			wantOk:    true,
		},
		{
			name: "all sessions blacklisted returns false",
			sessions: []*model.MuxSession{
				makeTmuxSession("a", "/tmp/a"),
				makeTmuxSession("b", "/tmp/b"),
			},
			blacklist: []string{"a", "b"},
			wantOk:    false,
		},
		{
			name: "only one non-blacklisted session returns false",
			sessions: []*model.MuxSession{
				makeTmuxSession("keep", "/tmp/keep"),
				makeTmuxSession("blocked", "/tmp/blocked"),
			},
			blacklist: []string{"blocked"},
			wantOk:    false,
		},
		{
			name: "regex blacklist pattern matches",
			sessions: []*model.MuxSession{
				makeTmuxSession("current", "/tmp/current"),
				makeTmuxSession("scratch-123", "/tmp/scratch-123"),
				makeTmuxSession("work", "/tmp/work"),
			},
			blacklist: []string{"^scratch-.*"},
			wantName:  "work",
			wantOk:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockTmux := new(tmux.MockTmux)
			mockTmux.On("ListSessions").Return(tt.sessions, nil)

			config := model.Config{Blacklist: tt.blacklist}
			lister := NewLister(config, new(home.MockHome), mockTmux, new(zoxide.MockZoxide), nil, SourceSet{}, nil, nil, nil)

			session, ok := lister.GetLastMuxSession()
			assert.Equal(t, tt.wantOk, ok)
			if tt.wantOk {
				assert.Equal(t, tt.wantName, session.Name)
			}
		})
	}
}

func TestListMuxSessionsError(t *testing.T) {
	mockTmux := new(tmux.MockTmux)
	t.Run("should return error when unable to list tmux sessions", func(t *testing.T) {
		mockTmux.On("ListSessions").Return(nil, fmt.Errorf("some error"))

		mockConfig := model.Config{}
		mockHome := new(home.MockHome)
		mockZoxide := new(zoxide.MockZoxide)
		lister := NewLister(mockConfig, mockHome, mockTmux, mockZoxide, nil, SourceSet{}, nil, nil, nil)

		realLister, ok := lister.(*RealLister)
		if !ok {
			log.Fatal("Cannot convert lister to *RealLister")
		}

		sessions, err := listMux(realLister)
		assert.Equal(t, model.SeshSessions{}, sessions)
		assert.NotNil(t, err)
		assert.Contains(t, err.Error(), "couldn't list tmux sessions")
	})
}

func TestListMuxInheritsAliasFromConfig(t *testing.T) {
	mockTmux := new(tmux.MockTmux)
	mockTmux.On("ListSessions").Return([]*model.MuxSession{
		makeTmuxSession("wallpaper", "/home/user/wallpaper"),
		makeTmuxSession("dotfiles", "/home/user/dotfiles"),
		makeTmuxSession("notes", "/home/user/notes"),
	}, nil)

	config := model.Config{
		SessionConfigs: []model.SessionConfig{
			{Name: "wallpaper", Alias: "wp"},
			{Name: "dotfiles", Alias: "DOT"},
		},
	}
	lister := NewLister(config, new(home.MockHome), mockTmux, new(zoxide.MockZoxide), nil, SourceSet{}, nil, nil, nil)

	realLister, ok := lister.(*RealLister)
	if !ok {
		log.Fatal("Cannot convert lister to *RealLister")
	}

	sessions, err := listMux(realLister)
	assert.Nil(t, err)
	assert.Equal(t, "wp", sessions.Directory["running:wallpaper"].Alias)
	assert.Equal(t, "DOT", sessions.Directory["running:dotfiles"].Alias)
	assert.Equal(t, "", sessions.Directory["running:notes"].Alias)
}

func TestAttachWindowNames(t *testing.T) {
	t.Run("fills in window names for tmux sessions only", func(t *testing.T) {
		sessions := model.SeshSessions{
			OrderedIndex: []string{"running:sesh", "config:sesh", "running:unknown"},
			Directory: model.SeshSessionMap{
				"running:sesh":    {Src: "running", Name: "sesh"},
				"config:sesh":     {Src: "config", Name: "sesh", WindowNames: []string{"configured"}},
				"running:unknown": {Src: "running", Name: "unknown"},
			},
		}
		attachWindowNames(sessions, map[string][]string{
			"sesh": {"editor", "server"},
		})

		assert.Equal(t, []string{"editor", "server"}, sessions.Directory["running:sesh"].WindowNames)
		assert.Equal(t, []string{"configured"}, sessions.Directory["config:sesh"].WindowNames,
			"config sessions keep their configured window names")
		assert.Nil(t, sessions.Directory["running:unknown"].WindowNames)
	})

	t.Run("no-op when there are no window names", func(t *testing.T) {
		sessions := model.SeshSessions{
			OrderedIndex: []string{"running:sesh"},
			Directory:    model.SeshSessionMap{"running:sesh": {Src: "running", Name: "sesh"}},
		}
		attachWindowNames(sessions, nil)
		assert.Nil(t, sessions.Directory["running:sesh"].WindowNames)
	})
}

func TestTmuxWindowNames(t *testing.T) {
	t.Run("returns nil when tmux fails", func(t *testing.T) {
		mockTmux := new(tmux.MockTmux)
		mockTmux.EXPECT().ListAllWindowNames("").Return(nil, assert.AnError)
		l := &RealLister{mux: mockTmux}
		assert.Nil(t, muxWindowNames(l))
	})

	t.Run("returns the window names", func(t *testing.T) {
		mockTmux := new(tmux.MockTmux)
		format := "#{?#{pane_title},#{pane_title},#{window_name}}"
		mockTmux.EXPECT().ListAllWindowNames(format).Return(map[string][]string{"sesh": {"editor"}}, nil)
		l := &RealLister{
			config: model.Config{Picker: model.PickerConfig{WindowNameFormat: format}},
			mux:    mockTmux,
		}
		assert.Equal(t, map[string][]string{"sesh": {"editor"}}, muxWindowNames(l))
	})
}

func TestGetAttachedMuxSessionPrefersCurrentSession(t *testing.T) {
	mockTmux := new(tmux.MockTmux)
	mockTmux.On("ListSessions").Return([]*model.MuxSession{
		{Name: "viewed-elsewhere", Path: "/a", Attached: 1},
		{Name: "mine", Path: "/b", Attached: 1},
	}, nil)
	mockTmux.On("IsAttached").Return(true)
	mockTmux.On("GetCurrentSession").Return("mine\n", nil)
	l := NewLister(model.Config{}, new(home.MockHome), mockTmux, new(zoxide.MockZoxide), nil, SourceSet{}, nil, nil, nil)

	session, ok := l.GetAttachedMuxSession()

	assert.True(t, ok)
	assert.Equal(t, "mine", session.Name)
}

func TestGetAttachedMuxSessionOutsideMuxUsesFirstAttached(t *testing.T) {
	mockTmux := new(tmux.MockTmux)
	mockTmux.On("ListSessions").Return([]*model.MuxSession{
		{Name: "detached", Path: "/a"},
		{Name: "attached", Path: "/b", Attached: 1},
	}, nil)
	mockTmux.On("IsAttached").Return(false)
	l := NewLister(model.Config{}, new(home.MockHome), mockTmux, new(zoxide.MockZoxide), nil, SourceSet{}, nil, nil, nil)

	session, ok := l.GetAttachedMuxSession()

	assert.True(t, ok)
	assert.Equal(t, "attached", session.Name)
}

type staleOrderMux struct {
	*mux.MockMux
	current string
}

func (m *staleOrderMux) SessionOrderMayBeStale() {}

func (m *staleOrderMux) GetCurrentSession() (string, error) { return m.current, nil }

func TestGetLastMuxSessionExcludesCurrentWhenOrderIsStale(t *testing.T) {
	tests := []struct {
		name      string
		current   string
		sessions  []string
		blacklist []string
		want      string
	}{
		{name: "two sessions toggle back", current: "a", sessions: []string{"b", "a"}, want: "b"},
		{name: "current listed first", current: "a", sessions: []string{"a", "b"}, want: "b"},
		{name: "three sessions pick the most recent other", current: "c", sessions: []string{"b", "a", "c"}, want: "b"},
		{name: "blacklisted current", current: "a", sessions: []string{"b", "a", "c"}, blacklist: []string{"a"}, want: "b"},
		{name: "unknown current falls back to order", current: "", sessions: []string{"b", "a"}, want: "a"},
		{name: "only the current session", current: "a", sessions: []string{"a"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sessions := []*model.MuxSession{}
			for _, name := range tt.sessions {
				sessions = append(sessions, &model.MuxSession{Name: name})
			}
			m := mux.NewMockMux(t)
			m.EXPECT().ListSessions().Return(sessions, nil)
			m.EXPECT().IsAttached().Return(true)
			l := &RealLister{config: model.Config{Blacklist: tt.blacklist}, mux: &staleOrderMux{MockMux: m, current: tt.current}}

			got, ok := l.GetLastMuxSession()

			assert.Equal(t, tt.want != "", ok)
			assert.Equal(t, tt.want, got.Name)
		})
	}
}
