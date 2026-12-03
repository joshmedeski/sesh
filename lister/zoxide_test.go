package lister

import (
	"log"
	"os/exec"
	"testing"

	"github.com/joshmedeski/sesh/v2/home"
	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/tmux"
	"github.com/joshmedeski/sesh/v2/tmuxinator"
	"github.com/joshmedeski/sesh/v2/zoxide"
	"github.com/stretchr/testify/assert"
)

func TestListZoxideSessions(t *testing.T) {
	t.Run("should list zoxide sessions", func(t *testing.T) {
		mockConfig := model.Config{}
		mockHome := new(home.MockHome)
		mockZoxide := new(zoxide.MockZoxide)
		mockTmux := new(tmux.MockTmux)
		mockTmuxinator := new(tmuxinator.MockTmuxinator)
		mockHome.On("ShortenHome", "/Users/joshmedeski/.config/sesh").Return("~/.config/sesh", nil)
		mockHome.On("ShortenHome", "/Users/joshmedeski/.config/fish").Return("~/.config/fish", nil)
		mockZoxide.On("ListResults").Return([]*model.ZoxideResult{
			{
				Score: 0.5,
				Path:  "/Users/joshmedeski/.config/sesh",
			},
			{
				Score: 0.3,
				Path:  "/Users/joshmedeski/.config/fish",
			},
		}, nil)

		lister := NewLister(mockConfig, mockHome, mockTmux, mockZoxide, mockTmuxinator, nil, nil, nil)

		realLister, ok := lister.(*RealLister)
		if !ok {
			log.Fatal("Cannot convert lister to *RealLister")
		}
		sessions, err := listZoxide(realLister)
		assert.Equal(t, "zoxide:~/.config/sesh", sessions.OrderedIndex[0])
		assert.Equal(t, "zoxide:~/.config/fish", sessions.OrderedIndex[1])
		assert.Nil(t, err)
	})
}

func TestListZoxideWithoutZoxideInstalled(t *testing.T) {
	mockZoxide := new(zoxide.MockZoxide)
	mockZoxide.On("ListResults").Return(nil, &exec.Error{Name: "zoxide", Err: exec.ErrNotFound})
	realLister := NewLister(model.Config{}, new(home.MockHome), new(tmux.MockTmux), mockZoxide, new(tmuxinator.MockTmuxinator), nil, nil, nil).(*RealLister)

	sessions, err := listZoxide(realLister)

	assert.NoError(t, err)
	assert.Empty(t, sessions.OrderedIndex)
}
