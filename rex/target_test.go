package rex

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/oswrap"
	"github.com/joshmedeski/sesh/v2/shell"
)

const (
	testBlock  = "block:01a2c29d-26d2-74da-90fa-414936608eb9"
	testWindow = "window:01a2c29d-26dd-7708-aa37-894f97d9425f"
)

const targetSnapshotJSON = `{"sessions":[
  {"id":"session:first","label":"api","windows":[{"window_id":"window:other","block_ids":["block:other"]}]},
  {"id":"session:second","label":"api","windows":[{"window_id":"` + testWindow + `","block_ids":["block:left","` + testBlock + `"]}]}
]}`

func TestResolveTargetByID(t *testing.T) {
	for name, tt := range map[string]struct {
		target string
		want   model.MuxTarget
	}{
		"block":  {testBlock, model.MuxTarget{Session: "api", Window: testWindow, Pane: testBlock}},
		"window": {testWindow, model.MuxTarget{Session: "api", Window: testWindow}},
	} {
		t.Run(name, func(t *testing.T) {
			sh := shell.NewMockShell(t)
			sh.EXPECT().CmdCapture("env", "-u", "REX_BLOCK", "rex", "--autostart=false", "do", "-e", snapshotScript, "--json").Return(targetSnapshotJSON, nil)

			got, found, err := New(oswrap.NewMockOs(t), sh, false).ResolveTarget(tt.target)

			require.NoError(t, err)
			assert.True(t, found)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestResolveTargetMissingBlockFails(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("env", "-u", "REX_BLOCK", "rex", "--autostart=false", "do", "-e", snapshotScript, "--json").Return(targetSnapshotJSON, nil)

	_, found, err := New(oswrap.NewMockOs(t), sh, false).ResolveTarget("block:00000000-26d2-74da-90fa-414936608eb9")

	require.ErrorContains(t, err, "not found")
	assert.False(t, found)
}

func TestFocusTargetUsesTheOwningSessionWhenNamesRepeat(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("env", "-u", "REX_BLOCK", "rex", "--autostart=false", "do", "-e", snapshotScript, "--json").Return(targetSnapshotJSON, nil)
	sh.EXPECT().CmdCapture("rex", "window", "focus", "-s", "session:second", testWindow).Return("", nil)
	sh.EXPECT().CmdCapture("rex", "block", "focus", "-s", "session:second", "-w", testWindow, testBlock).Return("", nil)
	r := New(oswrap.NewMockOs(t), sh, false)

	target, _, err := r.ResolveTarget(testBlock)
	require.NoError(t, err)
	require.NoError(t, r.FocusTarget(target))
}

func TestResolveTargetByIndex(t *testing.T) {
	for name, tt := range map[string]struct {
		target  string
		want    model.MuxTarget
		found   bool
		wantErr bool
	}{
		"window":          {target: "current:2", want: model.MuxTarget{Session: "current", Window: "window:2"}, found: true},
		"missing window":  {target: "current:9", wantErr: true},
		"unknown session": {target: "nope:1"},
	} {
		t.Run(name, func(t *testing.T) {
			sh := shell.NewMockShell(t)
			sh.EXPECT().CmdCapture("rex", "--autostart=false", "session", "ls", "--json", "--short=false").Return(lsJSON, nil)
			sh.EXPECT().CmdCapture("rex", "--autostart=false", "window", "ls", "-s", "session:c", "--json", "--short=false").
				Return(`{"windows":[{"window_id":"window:1"},{"window_id":"window:2"}]}`, nil).Maybe()

			got, found, err := New(oswrap.NewMockOs(t), sh, false).ResolveTarget(tt.target)

			assert.Equal(t, tt.wantErr, err != nil)
			assert.Equal(t, tt.found, found)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestResolveTargetIgnoresPlainNames(t *testing.T) {
	_, found, err := New(oswrap.NewMockOs(t), shell.NewMockShell(t), false).ResolveTarget("nu/w/12181")

	require.NoError(t, err)
	assert.False(t, found)
}
