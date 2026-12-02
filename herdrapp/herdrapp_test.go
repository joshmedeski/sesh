package herdrapp

import (
	"errors"
	"testing"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/oswrap"
	"github.com/joshmedeski/sesh/v2/shell"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const liveListing = `{"spaces":[
 {"id":"spA","name":"~","folder":"/Users/dev","machine":null,"active":true,"tabs":[
  {"id":"tbA1","name":"1","active":true,"settled":false,"terminals":[{"terminal":"t1","pane":"pA","status":"working","app":"claude-code","name":null,"sub_agents":[]}]}]},
 {"id":"spB","name":"sesh","folder":"/Users/dev/c/sesh","machine":null,"active":false,"tabs":[
  {"id":"tbB1","name":"editor","active":false,"settled":false,"terminals":[{"terminal":"t2"}]},
  {"id":"tbB2","name":"logs","active":true,"settled":false,"terminals":[{"terminal":"t3"},{"terminal":"t4"}]}]}
],"recent":[]}`

func newTestApp(t *testing.T) (*App, *shell.MockShell, *oswrap.MockOs) {
	sh := shell.NewMockShell(t)
	os := oswrap.NewMockOs(t)
	sh.EXPECT().Cmd("herdr-app", "ls").Return(liveListing, nil).Maybe()
	return NewApp(os, sh), sh, os
}

func TestListSessions(t *testing.T) {
	a, _, _ := newTestApp(t)

	sessions, err := a.ListSessions()

	require.NoError(t, err)
	assert.Equal(t, []*model.TmuxSession{
		{ID: "spA", Name: "~", Path: "/Users/dev", Attached: 1, Windows: 1},
		{ID: "spB", Name: "sesh", Path: "/Users/dev/c/sesh", Attached: 0, Windows: 2},
	}, sessions)
}

func TestNewSession(t *testing.T) {
	a, sh, _ := newTestApp(t)
	sh.EXPECT().CmdCapture("herdr-app", "do", "space.new", `{"focus":false,"folder":"/tmp/x","name":"x"}`).
		Return(`{"space":"spNew","tab":"tbNew","terminal":"t9"}`, nil)

	id, err := a.NewSession("x", "/tmp/x")

	require.NoError(t, err)
	assert.Equal(t, "spNew", id)
}

func TestDoReportsAppError(t *testing.T) {
	a, sh, _ := newTestApp(t)
	sh.EXPECT().CmdCapture("herdr-app", "do", "space.select", `{"id":"spB"}`).
		Return(`{ "error": "no such space" }`, errors.New("exit status 1"))

	_, err := a.SwitchClient("sesh")

	assert.EqualError(t, err, "herdr-app space.select: no such space")
}

func TestSendKeysTargets(t *testing.T) {
	cases := map[string]string{
		"sesh:":  "t3",
		"sesh":   "t3",
		"sesh:1": "t2",
		"tbB2":   "t3",
		"t4":     "t4",
	}
	for target, address := range cases {
		t.Run(target, func(t *testing.T) {
			a, sh, _ := newTestApp(t)
			sh.EXPECT().Cmd("hc", "send", address, "nvim").Return("", nil)

			_, err := a.SendKeys(target, "nvim")

			require.NoError(t, err)
		})
	}
}

func TestNewWindowInSessionTypesCommand(t *testing.T) {
	a, sh, _ := newTestApp(t)
	sh.EXPECT().CmdCapture("herdr-app", "do", "tab.new", `{"focus":true,"folder":"/srv","name":"logs","space":"spB"}`).
		Return(`{"tab":"tbNew","terminal":"t9"}`, nil)
	sh.EXPECT().Cmd("hc", "send", "t9", "tail -f log").Return("", nil)

	id, err := a.NewWindowInSession(model.TmuxWindowOpts{TargetSession: "sesh", Name: "logs", StartDir: "/srv", Command: "tail -f log"})

	require.NoError(t, err)
	assert.Equal(t, "tbNew", id)
}

func TestNextWindowInSessionWraps(t *testing.T) {
	a, sh, _ := newTestApp(t)
	sh.EXPECT().CmdCapture("herdr-app", "do", "tab.select", `{"id":"tbB1"}`).Return(`{}`, nil)

	_, err := a.NextWindowInSession("sesh")

	require.NoError(t, err)
}

func TestSwitchOrAttachRaisesWindowFromOutside(t *testing.T) {
	a, sh, os := newTestApp(t)
	os.EXPECT().Getenv("HC_TERMINAL_ID").Return("")
	sh.EXPECT().CmdCapture("herdr-app", "do", "space.select", `{"id":"spB"}`).Return(`{}`, nil)
	sh.EXPECT().Cmd("herdr-app").Return("", nil)

	_, err := a.SwitchOrAttach("sesh", model.ConnectOpts{})

	require.NoError(t, err)
}

func TestSwitchOrAttachInsideAppOnlySelects(t *testing.T) {
	a, sh, os := newTestApp(t)
	os.EXPECT().Getenv("HC_TERMINAL_ID").Return("t1")
	sh.EXPECT().CmdCapture("herdr-app", "do", "space.select", `{"id":"spB"}`).Return(`{}`, nil)

	_, err := a.SwitchOrAttach("sesh", model.ConnectOpts{})

	require.NoError(t, err)
}
