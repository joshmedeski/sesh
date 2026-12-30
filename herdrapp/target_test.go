package herdrapp

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joshmedeski/sesh/v2/model"
)

func TestResolveTarget(t *testing.T) {
	for name, tt := range map[string]struct {
		target  string
		want    model.MuxTarget
		found   bool
		wantErr bool
	}{
		"terminal":         {target: "t4", want: model.MuxTarget{Session: "sesh", SessionID: "spB", Window: "tbB2", Pane: "t4"}, found: true},
		"pane":             {target: "pA", want: model.MuxTarget{Session: "~", SessionID: "spA", Window: "tbA1", Pane: "t1"}, found: true},
		"tab ID":           {target: "tbB1", want: model.MuxTarget{Session: "sesh", SessionID: "spB", Window: "tbB1"}, found: true},
		"tab index":        {target: "sesh:2", want: model.MuxTarget{Session: "sesh", SessionID: "spB", Window: "tbB2"}, found: true},
		"missing terminal": {target: "t99", wantErr: true},
		"missing tab":      {target: "sesh:9", wantErr: true},
		"unknown space":    {target: "nope:1"},
		"plain name":       {target: "dotfiles"},
	} {
		t.Run(name, func(t *testing.T) {
			a, _, _ := newTestApp(t)

			got, found, err := a.ResolveTarget(tt.target)

			assert.Equal(t, tt.wantErr, err != nil)
			assert.Equal(t, tt.found, found)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestFocusTarget(t *testing.T) {
	a, sh, _ := newTestApp(t)
	sh.EXPECT().CmdCapture("herdr-app", "do", "tab.select", `{"id":"tbB2"}`).Return(`{}`, nil)
	sh.EXPECT().CmdCapture("herdr-app", "do", "pane.focus", `{"terminal":"t4"}`).Return(`{}`, nil)

	require.NoError(t, a.FocusTarget(model.MuxTarget{Window: "tbB2", Pane: "t4"}))
}
