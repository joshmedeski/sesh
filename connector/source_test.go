package connector

import (
	"errors"
	"testing"

	"github.com/joshmedeski/sesh/v2/home"
	"github.com/joshmedeski/sesh/v2/lister"
	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/shell"
	"github.com/joshmedeski/sesh/v2/startup"
	"github.com/joshmedeski/sesh/v2/tmux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	tmuxinatorSource = model.SourceConfig{
		Name:           "tmuxinator",
		ListCommand:    "tmuxinator list -n | tail -n +2",
		ConnectCommand: "tmuxinator start --no-attach --name {} {}",
	}
	devboxSource = model.SourceConfig{Name: "devbox", ListCommand: "hosts", StartupCommand: "ssh {}"}
)

type sourceMocks struct {
	lister  *lister.MockLister
	tmux    *tmux.MockTmux
	shell   *shell.MockShell
	startup *startup.MockStartup
	home    *home.MockHome
}

func sourceConnector(t *testing.T) (*RealConnector, sourceMocks) {
	m := sourceMocks{
		lister:  lister.NewMockLister(t),
		tmux:    tmux.NewMockTmux(t),
		shell:   shell.NewMockShell(t),
		startup: startup.NewMockStartup(t),
		home:    home.NewMockHome(t),
	}
	c := NewConnector(
		model.Config{}, nil, m.home, m.lister, nil, m.startup, m.tmux, nil, m.shell,
		[]model.SourceConfig{tmuxinatorSource, devboxSource}, nil,
	).(*RealConnector)
	return c, m
}

func TestConnect_SourceWithConnectCommand(t *testing.T) {
	c, m := sourceConnector(t)
	session := model.SeshSession{Src: "tmuxinator", Name: "sys"}
	m.tmux.EXPECT().IsAttached().Return(true)
	m.lister.EXPECT().FindMuxSession("sys").Return(model.SeshSession{}, false).Once()
	m.lister.EXPECT().FindSourceSession("sys").Return(session, true)
	m.shell.EXPECT().ShellCmd(tmuxinatorSource.ConnectCommand, map[string]string{"{}": "sys"}).Return("", nil)
	m.lister.EXPECT().FindMuxSession("sys").Return(model.SeshSession{Src: "running", Name: "sys"}, true).Once()
	m.tmux.EXPECT().SwitchOrAttach("sys", model.ConnectOpts{}).Return("switching to tmux session: sys", nil)

	out, err := c.Connect("sys", model.ConnectOpts{})

	require.NoError(t, err)
	assert.Equal(t, "switching to tmux session: sys", out)
}

func TestConnectToSource_BackgroundSkipsTheSwitch(t *testing.T) {
	c, m := sourceConnector(t)
	m.shell.EXPECT().ShellCmd(tmuxinatorSource.ConnectCommand, map[string]string{"{}": "sys"}).Return("", nil)
	m.lister.EXPECT().FindMuxSession("sys").Return(model.SeshSession{Name: "sys"}, true)

	out, err := connectToSource(c, sourceConnection("tmuxinator", "sys"), model.ConnectOpts{Background: true})

	require.NoError(t, err)
	assert.Equal(t, "sys", out)
}

func TestConnectToSource_SwitchesToTheSessionTheCommandPrints(t *testing.T) {
	c, m := sourceConnector(t)
	m.shell.EXPECT().ShellCmd(tmuxinatorSource.ConnectCommand, map[string]string{"{}": "box"}).Return("creating\nhome@box\n", nil)
	m.lister.EXPECT().FindMuxSession("home@box").Return(model.SeshSession{Name: "home@box"}, true)
	m.tmux.EXPECT().SwitchOrAttach("home@box", model.ConnectOpts{}).Return("", nil)

	_, err := connectToSource(c, sourceConnection("tmuxinator", "box"), model.ConnectOpts{})

	require.NoError(t, err)
}

func TestConnectToSource_IgnoresPrintedTextThatIsNotASession(t *testing.T) {
	c, m := sourceConnector(t)
	m.shell.EXPECT().ShellCmd(tmuxinatorSource.ConnectCommand, map[string]string{"{}": "sys"}).Return("Starting project\n", nil)
	m.lister.EXPECT().FindMuxSession("Starting project").Return(model.SeshSession{}, false)
	m.lister.EXPECT().FindMuxSession("sys").Return(model.SeshSession{Name: "sys"}, true)

	out, err := connectToSource(c, sourceConnection("tmuxinator", "sys"), model.ConnectOpts{Background: true})

	require.NoError(t, err)
	assert.Equal(t, "sys", out)
}

func TestEnsureSession_ReturnsTheSessionTheCommandPrints(t *testing.T) {
	c, m := sourceConnector(t)
	m.tmux.EXPECT().IsAttached().Return(true)
	m.lister.EXPECT().FindMuxSession("box").Return(model.SeshSession{}, false).Once()
	m.lister.EXPECT().FindSourceSession("box").Return(model.SeshSession{Src: "tmuxinator", Name: "box"}, true)
	m.shell.EXPECT().ShellCmd(tmuxinatorSource.ConnectCommand, map[string]string{"{}": "box"}).Return("home@box", nil)
	m.lister.EXPECT().FindMuxSession("home@box").Return(model.SeshSession{Name: "home@box"}, true)

	got, err := c.ensureSession("box")

	require.NoError(t, err)
	assert.Equal(t, "home@box", got.Name)
}

func TestConnectToSource_FailsWhenTheCommandCreatesNoSession(t *testing.T) {
	c, m := sourceConnector(t)
	m.shell.EXPECT().ShellCmd(tmuxinatorSource.ConnectCommand, map[string]string{"{}": "sys"}).Return("", nil)
	m.lister.EXPECT().FindMuxSession("sys").Return(model.SeshSession{}, false)

	_, err := connectToSource(c, sourceConnection("tmuxinator", "sys"), model.ConnectOpts{})

	assert.EqualError(t, err, `source tmuxinator: connect_command did not create session "sys"`)
}

func TestConnectToSource_FailureNamesTheSessionTheCommandPrinted(t *testing.T) {
	c, m := sourceConnector(t)
	m.shell.EXPECT().ShellCmd(tmuxinatorSource.ConnectCommand, map[string]string{"{}": "box"}).Return("shy-prairie@box\n", nil)
	m.lister.EXPECT().FindMuxSession("shy-prairie@box").Return(model.SeshSession{}, false)
	m.lister.EXPECT().FindMuxSession("box").Return(model.SeshSession{}, false)

	_, err := connectToSource(c, sourceConnection("tmuxinator", "box"), model.ConnectOpts{})

	assert.EqualError(t, err, `source tmuxinator: connect_command did not create session "shy-prairie@box" or "box"`)
}

func TestConnectToSource_ReportsAFailingCommand(t *testing.T) {
	c, m := sourceConnector(t)
	m.shell.EXPECT().ShellCmd(tmuxinatorSource.ConnectCommand, map[string]string{"{}": "sys"}).Return("", errors.New("boom"))

	_, err := connectToSource(c, sourceConnection("tmuxinator", "sys"), model.ConnectOpts{})

	assert.ErrorContains(t, err, "source tmuxinator: connect_command")
	assert.ErrorContains(t, err, "boom")
}

func TestConnectToSource_StartupCommandCreatesTheSessionInHome(t *testing.T) {
	c, m := sourceConnector(t)
	m.home.EXPECT().ExpandPath("~").Return("/home/user", nil)
	m.tmux.EXPECT().NewSession("it's", "/home/user").Return("", nil)
	m.startup.EXPECT().Exec(model.SeshSession{
		Src: "devbox", Name: "it's", Path: "/home/user", StartupCommand: `ssh 'it'\''s'`,
	}).Return("", nil)
	m.tmux.EXPECT().SwitchOrAttach("it's", model.ConnectOpts{}).Return("", nil)

	_, err := connectToSource(c, sourceConnection("devbox", "it's"), model.ConnectOpts{})

	require.NoError(t, err)
}

func TestConnectToSource_StartupKeepsTheRowPath(t *testing.T) {
	c, m := sourceConnector(t)
	connection := sourceConnection("devbox", "api")
	connection.Session.Path = "/mono/api"
	m.tmux.EXPECT().NewSession("api", "/mono/api").Return("", nil)
	m.startup.EXPECT().Exec(model.SeshSession{
		Src: "devbox", Name: "api", Path: "/mono/api", StartupCommand: "ssh 'api'",
	}).Return("", nil)

	_, err := connectToSource(c, connection, model.ConnectOpts{Background: true})

	require.NoError(t, err)
}

func TestEnsureSession_SourceConnectCommandDoesNotSwitch(t *testing.T) {
	c, m := sourceConnector(t)
	session := model.SeshSession{Src: "tmuxinator", Name: "sys"}
	m.tmux.EXPECT().IsAttached().Return(true)
	m.lister.EXPECT().FindMuxSession("sys").Return(model.SeshSession{}, false).Once()
	m.lister.EXPECT().FindSourceSession("sys").Return(session, true)
	m.shell.EXPECT().ShellCmd(tmuxinatorSource.ConnectCommand, map[string]string{"{}": "sys"}).Return("", nil)
	m.lister.EXPECT().FindMuxSession("sys").Return(model.SeshSession{Name: "sys"}, true).Once()

	got, err := c.ensureSession("sys")

	require.NoError(t, err)
	assert.Equal(t, session, got)
}

func TestResolve_SourcesComeBeforeConfigAndZoxide(t *testing.T) {
	c, m := sourceConnector(t)
	session := model.SeshSession{Src: "devbox", Name: "notes"}
	m.tmux.EXPECT().IsAttached().Return(false)
	m.lister.EXPECT().FindMuxSession("notes").Return(model.SeshSession{}, false)
	m.lister.EXPECT().FindSourceSession("notes").Return(session, true)

	connection, err := c.Resolve("notes")

	require.NoError(t, err)
	assert.Equal(t, model.Connection{Found: true, Session: session, New: true}, connection)
}

func sourceConnection(src model.Src, name string) model.Connection {
	return model.Connection{Found: true, New: true, Session: model.SeshSession{Src: src, Name: name}}
}
