package seshcli

import (
	"testing"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/oswrap"
	"github.com/joshmedeski/sesh/v2/shell"
	"github.com/stretchr/testify/assert"
)

func TestSelectMuxRex(t *testing.T) {
	cases := []struct {
		name        string
		multiplexer string
		env         map[string]string
		want        string
	}{
		{name: "auto picks rex inside a rex terminal", env: map[string]string{"REX_BLOCK": "block:1"}, want: "rex"},
		{name: "tmux running inside rex stays tmux", env: map[string]string{"REX_BLOCK": "block:1", "TMUX": "/tmp/tmux"}, want: "tmux"},
		{name: "config pins rex outside rex", multiplexer: "rex", want: "rex"},
		{name: "config pins tmux inside rex", multiplexer: "tmux", env: map[string]string{"REX_BLOCK": "block:1"}, want: "tmux"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			os := &oswrap.MockOs{}
			os.On("Getenv", "REX_BLOCK").Return(tc.env["REX_BLOCK"]).Maybe()
			os.On("Getenv", "TMUX").Return(tc.env["TMUX"]).Maybe()
			os.On("Getenv", "HERDR_ENV").Return("").Maybe()
			os.On("Getenv", "HERDR_WORKSPACE_ID").Return("").Maybe()
			os.On("Getenv", "HC_TERMINAL_ID").Return("").Maybe()

			got := selectMux(model.Config{Multiplexer: tc.multiplexer}, os, &shell.MockShell{})

			assert.Equal(t, tc.want, got.Name())
		})
	}
}
