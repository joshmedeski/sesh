package herdr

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
		"pane ID":         {target: "wK:p1", want: model.MuxTarget{Session: "sesh", SessionID: "wK", Window: "wK:t1", Pane: "wK:p1"}, found: true},
		"tab ID":          {target: "wK:t2", want: model.MuxTarget{Session: "sesh", SessionID: "wK", Window: "wK:t2"}, found: true},
		"tab index":       {target: "sesh:2", want: model.MuxTarget{Session: "sesh", SessionID: "wK", Window: "wK:t2"}, found: true},
		"missing pane":    {target: "wK:p9", wantErr: true},
		"missing tab":     {target: "sesh:9", wantErr: true},
		"unknown session": {target: "nope:1"},
		"plain name":      {target: "sesh"},
	} {
		t.Run(name, func(t *testing.T) {
			h, _, _, _ := newTestHerdr(t)

			got, found, err := h.ResolveTarget(tt.target)

			assert.Equal(t, tt.wantErr, err != nil)
			assert.Equal(t, tt.found, found)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestFocusTarget(t *testing.T) {
	h, client, _, _ := newTestHerdr(t)
	client.EXPECT().Call("tab.focus", map[string]any{"tab_id": "wK:t1"}).Return(ok(), nil)
	client.EXPECT().Call("pane.focus", map[string]any{"pane_id": "wK:p1"}).Return(ok(), nil)

	require.NoError(t, h.FocusTarget(model.MuxTarget{Window: "wK:t1", Pane: "wK:p1"}))
}
