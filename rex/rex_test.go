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
	sh.EXPECT().CmdCapture("env", "-u", "REX_BLOCK", "rex", "--autostart=false", "do", "-e", snapshotScript, "--json").Return(snapshotJSON, nil)

	sessions, err := New(oswrap.NewMockOs(t), sh, false).ListSessions()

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
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "client", "ls", "--json").
		Return(`{"clients":[{"client_id":"client:x","info":{"kind":"app","label":"MacBook"}}]}`, nil)
	sh.EXPECT().CmdCapture("rex", "do", "session.select", "session_id=session:a").Return("", nil)
	os := oswrap.NewMockOs(t)
	os.EXPECT().Getenv("SESH_REX_CLIENT").Return("")

	msg, err := New(os, sh, false).SwitchOrAttach("old", model.ConnectOpts{})

	require.NoError(t, err)
	assert.Equal(t, "switching to rex session: old", msg)
}

func TestSwitchWithSeveralAppsSelectsThroughLocalApp(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "session", "ls", "--json", "--short=false").Return(lsJSON, nil)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "client", "ls", "--json").
		Return(`{"clients":[
			{"client_id":"client:mini","info":{"kind":"app","label":"Mac mini"},"principal":{"transport":"tailscale"}},
			{"client_id":"client:mbp","info":{"kind":"app","label":"MacBook"},"principal":{"transport":"unix"}}
		]}`, nil)
	sh.EXPECT().CmdCapture("rex", "-C", "client:mbp", "do", "session.select", "session_id=session:a").Return("", nil)
	os := oswrap.NewMockOs(t)
	os.EXPECT().Getenv("SESH_REX_CLIENT").Return("")

	_, err := New(os, sh, false).SwitchClient("old")

	require.NoError(t, err)
}

func TestSwitchClientTargetPassesClient(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "session", "ls", "--json", "--short=false").Return(lsJSON, nil)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "client", "ls", "--json").
		Return(`{"clients":[{"client_id":"client:x","info":{"kind":"app","label":"MacBook"}}]}`, nil)
	sh.EXPECT().CmdCapture("rex", "-C", "MacBook", "do", "session.select", "session_id=session:c").Return("", nil)

	_, err := New(oswrap.NewMockOs(t), sh, false).SwitchClientTarget("client:x", "current:")

	require.NoError(t, err)
}

func TestSwitchUnknownSessionFails(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("rex", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(lsJSON, nil)

	_, err := New(oswrap.NewMockOs(t), sh, false).SwitchClient("missing")

	assert.ErrorContains(t, err, `no rex session named "missing"`)
}

func TestSendKeysStripsTmuxTargetColon(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("rex", "send", "-s", "proj", "nvim\n").Return("", nil)

	_, err := New(oswrap.NewMockOs(t), sh, false).SendKeys("proj:", "nvim")

	require.NoError(t, err)
}

func TestListClientsKeepsOnlyApps(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "api", "call", "client.list").Return(
		`{"clients":[{"client_id":"client:app","info":{"kind":"app"}},{"client_id":"client:cli","info":{"kind":"cli"}},{"client_id":"client:anon"}]}`, nil)

	clients, err := New(oswrap.NewMockOs(t), sh, false).ListClients()

	require.NoError(t, err)
	assert.Equal(t, []model.MuxClient{{Name: "client:app"}}, clients)
}

func TestCapturePaneUsesTiledBlockNotFocusedLayer(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("env", "-u", "REX_BLOCK", "rex", "--autostart=false", "do", "-e", snapshotScript, "--json").Return(snapshotJSON, nil)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "capture", "-s", "session:c", "-b", "block:base", "--format", "vt").Return("screen", nil)

	out, err := New(oswrap.NewMockOs(t), sh, false).CapturePane("current:")

	require.NoError(t, err)
	assert.Equal(t, "screen", out)
}

func TestCapturePaneKeepsOnlyTheScreen(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("env", "-u", "REX_BLOCK", "rex", "--autostart=false", "do", "-e", snapshotScript, "--json").
		Return(`{"sessions":[{"id":"session:c","label":"current","block_id":"block:base","rows":2}]}`, nil)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "capture", "-s", "session:c", "-b", "block:base", "--format", "vt").
		Return("banner\r\nhist\r\nprompt\r\n\r", nil)

	out, err := New(oswrap.NewMockOs(t), sh, false).CapturePane("current:")

	require.NoError(t, err)
	assert.Equal(t, "prompt\r\n\r", out)
}

func TestCapturePaneExpandsCursorForwardIntoUnstyledSpaces(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("env", "-u", "REX_BLOCK", "rex", "--autostart=false", "do", "-e", snapshotScript, "--json").
		Return(`{"sessions":[{"id":"session:c","label":"current","block_id":"block:base","rows":2}]}`, nil)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "capture", "-s", "session:c", "-b", "block:base", "--format", "vt").
		Return("\x1b[48;5;0m\u2588\x1b[3C\x1b[0m\x1b[1mClaude\x1b[1CCode\x1b[C!\x1b[0m\r\nplain\x1b[2Cgap", nil)

	out, err := New(oswrap.NewMockOs(t), sh, false).CapturePane("current:")

	require.NoError(t, err)
	assert.Equal(t, "\x1b[48;5;0m\u2588\x1b[0m   \x1b[48;5;0m\x1b[0m\x1b[1mClaude\x1b[0m \x1b[1mCode\x1b[0m \x1b[1m!\x1b[0m\r\nplain  gap", out)
}

func TestCaptureCurrentPaneKeepsScreenPlusHistory(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "whoami", "--json").Return(`{"session_id":"session:c"}`, nil)
	sh.EXPECT().CmdCapture("env", "-u", "REX_BLOCK", "rex", "--autostart=false", "do", "-e", snapshotScript, "--json").
		Return(`{"sessions":[{"id":"session:c","label":"current","cwd":"/cur","block_id":"block:base","rows":2}]}`, nil)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "capture", "-s", "session:c", "-b", "block:base", "--unwrap").Return("old\nolder\nhist\nprompt\n", nil)

	out, err := New(oswrap.NewMockOs(t), sh, false).CaptureCurrentPane(1)

	require.NoError(t, err)
	assert.Equal(t, "hist\nprompt\n", out)
}

func TestCurrentPanePathOutsideRexFails(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "whoami", "--json").Return(`{}`, nil)

	_, err := New(oswrap.NewMockOs(t), sh, false).CurrentPanePath()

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

	windows, err := New(oswrap.NewMockOs(t), sh, false).ListWindows("proj")

	require.NoError(t, err)
	assert.Equal(t, []*model.MuxWindow{
		{Name: "editor", Index: 1},
		{Name: "tests", Index: 2, Active: true},
	}, windows)
}

func TestListAllWindowsReadsSnapshot(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("env", "-u", "REX_BLOCK", "rex", "--autostart=false", "do", "-e", snapshotScript, "--json").Return(snapshotJSON, nil)

	all, err := New(oswrap.NewMockOs(t), sh, false).ListAllWindows()

	require.NoError(t, err)
	assert.Equal(t, []model.MuxWindow{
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

	target, err := New(oswrap.NewMockOs(t), sh, false).NewWindowInSession(model.MuxWindowOpts{
		Name: "tests", StartDir: "/p", TargetSession: "proj", Command: "npm test", Background: true,
	})

	require.NoError(t, err)
	assert.Equal(t, "proj:2", target)
}

func TestSendKeysToWindowTarget(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("rex", "send", "-s", "proj", "-w", "2", "nvim\n").Return("", nil)

	_, err := New(oswrap.NewMockOs(t), sh, false).SendKeys("proj:2", "nvim")

	require.NoError(t, err)
}

func TestSelectWindowFocusesByPosition(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("rex", "window", "focus", "-s", "proj", "2").Return("", nil)

	_, err := New(oswrap.NewMockOs(t), sh, false).SelectWindow("proj:2")

	require.NoError(t, err)
}

const hostsJSON = `{"hosts":[{"host":{"label":"mini"}}]}`

func TestListSessionsAllHostsMergesRemoteByShown(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("env", "-u", "REX_BLOCK", "rex", "--autostart=false", "do", "-e", snapshotScript, "--json").Return(snapshotJSON, nil)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "hosts", "--json").Return(hostsJSON, nil)
	sh.EXPECT().CmdCapture("env", "-u", "REX_BLOCK", "rex", "-S", "mini", "--timeout", "2s", "--autostart=false", "do", "-e", snapshotScript, "--json").
		Return(`{"sessions":[{"id":"session:r","label":"remote","shown_at":"2026-12-02T15:30:00Z"}]}`, nil)

	sessions, err := New(oswrap.NewMockOs(t), sh, true).ListSessions()

	require.NoError(t, err)
	names := []string{}
	for _, s := range sessions {
		names = append(names, s.Name)
	}
	assert.Equal(t, []string{"current", "remote@mini", "old", "never"}, names)
}

func TestListSessionsAllHostsSkipsFailingHost(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("env", "-u", "REX_BLOCK", "rex", "--autostart=false", "do", "-e", snapshotScript, "--json").Return(snapshotJSON, nil)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "hosts", "--json").Return(hostsJSON, nil)
	sh.EXPECT().CmdCapture("env", "-u", "REX_BLOCK", "rex", "-S", "mini", "--timeout", "2s", "--autostart=false", "do", "-e", snapshotScript, "--json").Return("", errors.New("offline"))

	sessions, err := New(oswrap.NewMockOs(t), sh, true).ListSessions()

	require.NoError(t, err)
	assert.Len(t, sessions, 3)
}

func TestSwitchToRemoteSessionSelectsThroughHostWithAppLabel(t *testing.T) {
	sh := shell.NewMockShell(t)
	os := oswrap.NewMockOs(t)
	os.EXPECT().Getenv("SESH_REX_CLIENT").Return("")
	os.EXPECT().Getenv("REX_BLOCK").Return("block:me")
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "hosts", "--json").Return(hostsJSON, nil)
	sh.EXPECT().CmdCapture("rex", "-S", "mini", "--autostart=false", "session", "ls", "--json", "--short=false").
		Return(`{"sessions":[{"session_id":"session:r","label":"remote"}]}`, nil)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "client", "ls", "--json", "-s", "block:me").
		Return(`{"clients":[{"client_id":"client:cli","info":{"kind":"cli"}},{"client_id":"client:app","info":{"kind":"app","label":"MacBook"}}]}`, nil)
	sh.EXPECT().CmdCapture("rex", "-S", "mini", "-C", "MacBook", "do", "session.select", "session_id=session:r").Return("", nil)

	_, err := New(os, sh, true).SwitchOrAttach("remote@mini", model.ConnectOpts{})

	require.NoError(t, err)
}

func TestAtSignInLocalSessionNameStaysLocal(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "hosts", "--json").Return(hostsJSON, nil)
	sh.EXPECT().CmdCapture("rex", "kill", "me@work").Return("", nil)

	_, err := New(oswrap.NewMockOs(t), sh, true).KillSession("me@work")

	require.NoError(t, err)
}

func TestRemoteNewWindowReturnsQualifiedTarget(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "hosts", "--json").Return(hostsJSON, nil)
	sh.EXPECT().CmdCapture("rex", "-S", "mini", "window", "new", "-s", "remote", "--json", "--focus=false").Return(`{"window_id":"window:9"}`, nil)
	sh.EXPECT().CmdCapture("rex", "-S", "mini", "--autostart=false", "window", "ls", "-s", "remote", "--json", "--short=false").
		Return(`{"windows":[{"window_id":"window:1"},{"window_id":"window:9"}]}`, nil)

	target, err := New(oswrap.NewMockOs(t), sh, true).NewWindowInSession(model.MuxWindowOpts{TargetSession: "remote@mini:", Background: true})

	require.NoError(t, err)
	assert.Equal(t, "remote@mini:2", target)
}

func TestSwitchUsesAppFromSeshRexClient(t *testing.T) {
	sh := shell.NewMockShell(t)
	os := oswrap.NewMockOs(t)
	os.EXPECT().Getenv("SESH_REX_CLIENT").Return("client:mbp")
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "session", "ls", "--json", "--short=false").Return(lsJSON, nil)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "client", "ls", "--json").
		Return(`{"clients":[{"client_id":"client:mini","info":{"kind":"app","label":"Mac mini"}},{"client_id":"client:mbp","info":{"kind":"app","label":"MacBook"}}]}`, nil)
	sh.EXPECT().CmdCapture("rex", "-C", "MacBook", "do", "session.select", "session_id=session:a").Return("", nil)

	_, err := New(os, sh, false).SwitchClient("old")

	require.NoError(t, err)
}

func TestSwitchFindsAppIDFromAnotherServer(t *testing.T) {
	sh := shell.NewMockShell(t)
	os := oswrap.NewMockOs(t)
	os.EXPECT().Getenv("SESH_REX_CLIENT").Return("client:mbp-home")
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "session", "ls", "--json", "--short=false").Return(lsJSON, nil)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "hosts", "--json").Return(hostsJSON, nil)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "client", "ls", "--json").
		Return(`{"clients":[{"client_id":"client:mbp-here","info":{"kind":"app","label":"MacBook"}}]}`, nil)
	sh.EXPECT().CmdCapture("rex", "-S", "mini", "--autostart=false", "client", "ls", "--json").
		Return(`{"clients":[{"client_id":"client:mbp-home","info":{"kind":"app","label":"MacBook"}}]}`, nil)
	sh.EXPECT().CmdCapture("rex", "-C", "MacBook", "do", "session.select", "session_id=session:a").Return("", nil)

	_, err := New(os, sh, true).SwitchClient("old")

	require.NoError(t, err)
}

func TestSplitPaneAnchorsOnPopupOrigin(t *testing.T) {
	sh := shell.NewMockShell(t)
	os := oswrap.NewMockOs(t)
	os.EXPECT().Getenv("SESH_REX_BLOCK").Return("block:origin")
	os.EXPECT().Getenv("REX_BLOCK").Return("block:picker")
	sh.EXPECT().CmdCapture("rex", "split", "--json", "-b", "block:origin", "-c", "/p", "--", "sh", "-c", "npm test").Return(`{}`, nil)

	_, err := New(os, sh, false).SplitPane(model.MuxPaneOpts{TargetWindow: "proj", StartDir: "/p", Command: "npm test"})

	require.NoError(t, err)
}

func TestSplitPaneAnchorsOnOwnBlock(t *testing.T) {
	sh := shell.NewMockShell(t)
	os := oswrap.NewMockOs(t)
	os.EXPECT().Getenv("SESH_REX_BLOCK").Return("")
	os.EXPECT().Getenv("REX_BLOCK").Return("block:self")
	sh.EXPECT().CmdCapture("rex", "split", "--json", "-b", "block:self", "--", "sh", "-c", "npm test").Return(`{}`, nil)

	_, err := New(os, sh, false).SplitPane(model.MuxPaneOpts{Command: "npm test"})

	require.NoError(t, err)
}

func TestListSessionsForLocalNameSkipsRemoteHosts(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("env", "-u", "REX_BLOCK", "rex", "--autostart=false", "do", "-e", snapshotScript, "--json").Return(snapshotJSON, nil)

	sessions, err := New(oswrap.NewMockOs(t), sh, true).ListSessionsFor("old")

	require.NoError(t, err)
	assert.Len(t, sessions, 3)
	assert.Equal(t, "current", sessions[0].Name)
}

func TestListSessionsForRemoteNameAsksOnlyThatHost(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "hosts", "--json").Return(hostsJSON, nil)
	sh.EXPECT().CmdCapture("env", "-u", "REX_BLOCK", "rex", "-S", "mini", "--timeout", "2s", "--autostart=false", "do", "-e", snapshotScript, "--json").
		Return(`{"sessions":[{"id":"session:r","label":"remote"}]}`, nil)

	sessions, err := New(oswrap.NewMockOs(t), sh, true).ListSessionsFor("remote@mini")

	require.NoError(t, err)
	require.Len(t, sessions, 1)
	assert.Equal(t, "remote@mini", sessions[0].Name)
}

func TestSwitchAfterLookupReusesTheSnapshotID(t *testing.T) {
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("env", "-u", "REX_BLOCK", "rex", "--autostart=false", "do", "-e", snapshotScript, "--json").Return(snapshotJSON, nil)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "client", "ls", "--json").
		Return(`{"clients":[{"client_id":"client:x","info":{"kind":"app","label":"MacBook"}}]}`, nil)
	sh.EXPECT().CmdCapture("rex", "do", "session.select", "session_id=session:a").Return("", nil)
	os := oswrap.NewMockOs(t)
	os.EXPECT().Getenv("SESH_REX_CLIENT").Return("")
	r := New(os, sh, false)

	_, err := r.ListSessionsFor("old")
	require.NoError(t, err)
	_, err = r.SwitchOrAttach("old", model.ConnectOpts{})

	require.NoError(t, err)
}

func TestSwitchToRemoteAfterLookupReusesTheSnapshotID(t *testing.T) {
	sh := shell.NewMockShell(t)
	os := oswrap.NewMockOs(t)
	os.EXPECT().Getenv("SESH_REX_CLIENT").Return("")
	os.EXPECT().Getenv("REX_BLOCK").Return("block:me")
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "hosts", "--json").Return(hostsJSON, nil)
	sh.EXPECT().CmdCapture("env", "-u", "REX_BLOCK", "rex", "-S", "mini", "--timeout", "2s", "--autostart=false", "do", "-e", snapshotScript, "--json").
		Return(`{"sessions":[{"id":"session:r","label":"remote"}]}`, nil)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "client", "ls", "--json", "-s", "block:me").
		Return(`{"clients":[{"client_id":"client:app","info":{"kind":"app","label":"MacBook"}}]}`, nil)
	sh.EXPECT().CmdCapture("rex", "-S", "mini", "-C", "MacBook", "do", "session.select", "session_id=session:r").Return("", nil)
	r := New(os, sh, true)

	_, err := r.ListSessionsFor("remote@mini")
	require.NoError(t, err)
	_, err = r.SwitchOrAttach("remote@mini", model.ConnectOpts{})

	require.NoError(t, err)
}
