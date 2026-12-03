package rex

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/oswrap"
	"github.com/joshmedeski/sesh/v2/shell"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const snapshotJSON = `{"sessions":[
  {"id":"session:a","label":"old","cwd":"/old","windows":1,"shown_at":"2026-12-02T15:00:00Z"},
  {"id":"session:b","label":"never","windows":1},
  {"id":"session:c","label":"current","cwd":"/cur","windows":3,"block_id":"block:base","shown_at":"2026-12-02T16:00:00Z"}
]}`

const lsJSON = `{"sessions":[{"session_id":"session:c","label":"current"},{"session_id":"session:a","label":"old"}]}`

func TestListSessionsSortsByShownAndMarksCurrent(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "do", "-e", snapshotScript, "--json").Return(snapshotJSON, nil)

	sessions, err := New(oswrap.NewMockOs(t), sh).ListSessions()

	require.NoError(t, err)
	names := []string{}
	for _, s := range sessions {
		names = append(names, s.Name)
	}
	assert.Equal(t, []string{"current", "old", "never"}, names)
	assert.Equal(t, 1, sessions[0].Attached)
	assert.Equal(t, 0, sessions[1].Attached)
	assert.Equal(t, "/cur", sessions[0].Path)
	assert.Equal(t, 3, sessions[0].Windows)
}

func TestSwitchOrAttachSelectsSessionByID(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "session", "ls", "--json", "--short=false").Return(lsJSON, nil)
	sh.EXPECT().CmdCapture("rex", "do", "session.select", "session_id=session:a").Return("", nil)

	msg, err := New(oswrap.NewMockOs(t), sh).SwitchOrAttach("old", model.ConnectOpts{})

	require.NoError(t, err)
	assert.Equal(t, "switching to rex session: old", msg)
}

func TestSwitchClientTargetPassesClient(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "session", "ls", "--json", "--short=false").Return(lsJSON, nil)
	sh.EXPECT().CmdCapture("rex", "-C", "client:x", "do", "session.select", "session_id=session:c").Return("", nil)

	_, err := New(oswrap.NewMockOs(t), sh).SwitchClientTarget("client:x", "current:")

	require.NoError(t, err)
}

func TestSwitchUnknownSessionFails(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("rex", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(lsJSON, nil)

	_, err := New(oswrap.NewMockOs(t), sh).SwitchClient("missing")

	assert.ErrorContains(t, err, `no rex session named "missing"`)
}

func TestSendKeysStripsTmuxTargetColon(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("rex", "send", "-s", "proj", "nvim\n").Return("", nil)

	_, err := New(oswrap.NewMockOs(t), sh).SendKeys("proj:", "nvim")

	require.NoError(t, err)
}

func TestListClientsKeepsOnlyApps(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "api", "call", "client.list").Return(
		`{"clients":[{"client_id":"client:app","info":{"kind":"app"}},{"client_id":"client:cli","info":{"kind":"cli"}},{"client_id":"client:anon"}]}`, nil)

	clients, err := New(oswrap.NewMockOs(t), sh).ListClients()

	require.NoError(t, err)
	assert.Equal(t, []model.TmuxClient{{Name: "client:app"}}, clients)
}

func TestCapturePaneUsesTiledBlockNotFocusedLayer(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "do", "-e", snapshotScript, "--json").Return(snapshotJSON, nil)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "capture", "-b", "block:base", "--format", "vt", "--trim").Return("screen", nil)

	out, err := New(oswrap.NewMockOs(t), sh).CapturePane("current:")

	require.NoError(t, err)
	assert.Equal(t, "screen", out)
}

func TestCaptureCurrentPaneKeepsScreenPlusHistory(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "whoami", "--json").Return(`{"session_id":"session:c"}`, nil)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "do", "-e", snapshotScript, "--json").
		Return(`{"sessions":[{"id":"session:c","label":"current","cwd":"/cur","block_id":"block:base","rows":2}]}`, nil)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "capture", "-b", "block:base", "--unwrap").Return("old\nolder\nhist\nscreen1\nscreen2\n", nil)

	out, err := New(oswrap.NewMockOs(t), sh).CaptureCurrentPane(1)

	require.NoError(t, err)
	assert.Equal(t, "hist\nscreen1\nscreen2", out)
}

func TestCurrentPanePathOutsideRexFails(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "whoami", "--json").Return(`{}`, nil)

	_, err := New(oswrap.NewMockOs(t), sh).CurrentPanePath()

	require.Error(t, err)
}

func TestResolveBinFallsBackToBundledCLI(t *testing.T) {
	bundled := filepath.Join("/home/u", bundledBins[0])
	lookPath := func(name string) (string, error) {
		if name == bundled {
			return name, nil
		}
		return "", errors.New("not found")
	}
	assert.Equal(t, bundled, resolveBin("/home/u", lookPath))
}

func TestResolveBinPrefersPath(t *testing.T) {
	lookPath := func(name string) (string, error) { return "/usr/local/bin/rex", nil }
	assert.Equal(t, "rex", resolveBin("/home/u", lookPath))
}
