package tmux

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/shell"
)

func TestResolveTarget(t *testing.T) {
	inPane := "@4::1::%63::2::sesh"
	pane := model.MuxTarget{Session: "sesh", Window: "@4", Pane: "%63"}
	window := model.MuxTarget{Session: "sesh", Window: "@4"}

	for name, tt := range map[string]struct {
		target  string
		lookups map[string]string
		want    model.MuxTarget
		found   bool
		wantErr bool
	}{
		"pane ID":               {target: "%63", lookups: map[string]string{"%63": inPane}, want: pane, found: true},
		"window ID":             {target: "@4", lookups: map[string]string{"@4": inPane}, want: window, found: true},
		"window index":          {target: "sesh:1", lookups: map[string]string{"=sesh:": inPane, "=sesh:1": inPane}, want: window, found: true},
		"pane index":            {target: "sesh:1.2", lookups: map[string]string{"=sesh:": inPane, "=sesh:1.2": inPane}, want: pane, found: true},
		"missing pane ID":       {target: "%99", lookups: map[string]string{"%99": "::::::::"}, wantErr: true},
		"missing window index":  {target: "sesh:7", lookups: map[string]string{"=sesh:": inPane, "=sesh:7": inPane}, wantErr: true},
		"missing pane index":    {target: "sesh:1.7", lookups: map[string]string{"=sesh:": inPane, "=sesh:1.7": inPane}, wantErr: true},
		"session isn't running": {target: "other:1", lookups: map[string]string{"=other:": "::::::::"}},
		"plain name":            {target: "dotfiles"},
		"name like an ID":       {target: "@notes"},
	} {
		t.Run(name, func(t *testing.T) {
			s := shell.NewMockShell(t)
			for target, out := range tt.lookups {
				s.EXPECT().Cmd("tmux", "display-message", "-p", "-t", target, targetFormat).Return(out, nil)
			}

			got, found, err := (&RealTmux{shell: s, bin: "tmux"}).ResolveTarget(tt.target)

			assert.Equal(t, tt.wantErr, err != nil)
			assert.Equal(t, tt.found, found)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestFocusTarget(t *testing.T) {
	t.Run("selects the window and the pane", func(t *testing.T) {
		s := shell.NewMockShell(t)
		s.EXPECT().Cmd("tmux", "select-window", "-t", "@4").Return("", nil)
		s.EXPECT().Cmd("tmux", "select-pane", "-t", "%63").Return("", nil)

		require.NoError(t, (&RealTmux{shell: s, bin: "tmux"}).FocusTarget(model.MuxTarget{Window: "@4", Pane: "%63"}))
	})

	t.Run("stops when the window is gone", func(t *testing.T) {
		s := shell.NewMockShell(t)
		s.EXPECT().Cmd("tmux", "select-window", "-t", "@4").Return("", errors.New("can't find window"))

		require.Error(t, (&RealTmux{shell: s, bin: "tmux"}).FocusTarget(model.MuxTarget{Window: "@4", Pane: "%63"}))
	})
}
