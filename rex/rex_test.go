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
  {"id":"session:a","label":"old","cwd":"/old","windows":[{"window_id":"window:1","label":"w"}],"shown_at":"2026-12-02T15:00:00Z"},
  {"id":"session:b","label":"never"},
  {"id":"session:c","label":"current","cwd":"/cur","active_window_id":"window:2","windows":[{"window_id":"window:1","label":"editor"},{"window_id":"window:2","label":"tests"},{"window_id":"window:3","label":"logs"}],"block_id":"block:base","shown_at":"2026-12-02T16:00:00Z"}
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

const windowLsJSON = `{"active_window_id":"window:b","windows":[{"window_id":"window:a","label":"editor"},{"window_id":"window:b","label":"tests"}]}`

func TestListWindowsUsesOneBasedPositions(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "window", "ls", "-s", "proj", "--json", "--short=false").Return(windowLsJSON, nil)

	windows, err := New(oswrap.NewMockOs(t), sh).ListWindows("proj")

	require.NoError(t, err)
	assert.Equal(t, []*model.TmuxWindow{
		{Name: "editor", Index: 1},
		{Name: "tests", Index: 2, Active: true},
	}, windows)
}

func TestListAllWindowsReadsSnapshot(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "do", "-e", snapshotScript, "--json").Return(snapshotJSON, nil)

	all, err := New(oswrap.NewMockOs(t), sh).ListAllWindows()

	require.NoError(t, err)
	assert.Equal(t, []model.TmuxWindow{
		{Name: "editor", Index: 1},
		{Name: "tests", Index: 2, Active: true},
		{Name: "logs", Index: 3},
	}, all["current"])
	assert.Empty(t, all["never"])
}

func TestNewWindowRunsCommandAndReturnsIndexTarget(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("rex", "window", "new", "-s", "proj", "--json", "--focus=false", "-c", "/p", "tests", "--", "sh", "-c", "npm test").
		Return(`{"window_id":"window:b"}`, nil)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "window", "ls", "-s", "proj", "--json", "--short=false").Return(windowLsJSON, nil)

	target, err := New(oswrap.NewMockOs(t), sh).NewWindowInSession(model.TmuxWindowOpts{
		Name: "tests", StartDir: "/p", TargetSession: "proj", Command: "npm test", Background: true,
	})

	require.NoError(t, err)
	assert.Equal(t, "proj:2", target)
}

func TestSendKeysToWindowTarget(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("rex", "send", "-s", "proj", "-w", "2", "nvim\n").Return("", nil)

	_, err := New(oswrap.NewMockOs(t), sh).SendKeys("proj:2", "nvim")

	require.NoError(t, err)
}

func TestSelectWindowFocusesByPosition(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("rex", "window", "focus", "-s", "proj", "2").Return("", nil)

	_, err := New(oswrap.NewMockOs(t), sh).SelectWindow("proj:2")

	require.NoError(t, err)
}
