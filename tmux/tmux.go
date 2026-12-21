package tmux

import (
	"strconv"
	"strings"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/mux"
	"github.com/joshmedeski/sesh/v2/oswrap"
	"github.com/joshmedeski/sesh/v2/shell"
)

// sessionTarget adds a trailing colon so tmux reads a dotted name as a session, not a pane
// an existing colon already marks a window or pane target, so that target stays unchanged
func sessionTarget(name string) string {
	if strings.Contains(name, ":") || isPaneID(name) {
		return name
	}
	return name + ":"
}

func isPaneID(name string) bool {
	id, ok := strings.CutPrefix(name, "%")
	if !ok || id == "" {
		return false
	}
	return strings.Trim(id, "0123456789") == ""
}

func escapeFormat(s string) string {
	return strings.ReplaceAll(s, "#", "##")
}

func escapeFormatKeepStyles(s string) string {
	return strings.NewReplacer("#[", "#[", "#", "##").Replace(s)
}

type Tmux interface {
	Name() string
	ListSessions() ([]*model.MuxSession, error)
	ListWindows(targetSession string) ([]*model.MuxWindow, error)
	ListAllWindowNames(format string) (map[string][]string, error)
	ListAllWindows() (map[string][]model.MuxWindow, error)
	NewSession(sessionName string, startDir string) (string, error)
	NewWindowInSession(opts model.MuxWindowOpts) (string, error)
	NewPaneInWindow(opts model.MuxPaneOpts) (string, error)
	IsAttached() bool
	AttachSession(targetSession string, message string) (string, error)
	SendKeys(name string, command string) (string, error)
	SwitchClient(targetSession string) (string, error)
	CapturePane(targetSession string) (string, error)
	CaptureCurrentPane(history int) (string, error)
	CurrentPanePath() (string, error)
	NextWindowInSession(targetSession string) (string, error)
	SelectWindow(targetWindow string) (string, error)
	SelectLayout(targetWindow string, layout string) (string, error)
	SwitchOrAttach(name string, opts model.ConnectOpts) (string, error)
	ListPanes() ([]*model.MuxPane, error)
	SelectPane(windowIndex int, paneIndex int) (string, error)
	SelectPaneByID(paneID string) (string, error)
	ZoomPane(target string) (string, error)
	GetCurrentSession() (string, error)
	ListClients() ([]model.MuxClient, error)
	ResolveClient() string
	FocusedSessionPath() (string, error)
	SwitchClientTarget(client string, targetSession string) (string, error)
	RenameSession(target string, newName string) (string, error)
	KillSession(target string) (string, error)
	DisplayMessage(message string) (string, error)
}

type RealTmux struct {
	os    oswrap.Os
	shell shell.Shell
	bin   string
}

func NewTmux(os oswrap.Os, shell shell.Shell, bin string) Tmux {
	if bin == "" {
		bin = "tmux"
	}
	return &RealTmux{os, shell, bin}
}

func (t *RealTmux) AttachSession(targetSession string, message string) (string, error) {
	args := []string{"attach-session", "-t", sessionTarget(targetSession)}
	if message != "" {
		args = append(append(args, ";"), displayMessageArgs(message)...)
	}
	// Using t.shell.Cmd() here (capturing stdout/stderr in buffers) would block psmux on Windows.
	return t.shell.CmdWithOutput(t.bin, args...)
}

func (t *RealTmux) SwitchClient(targetSession string) (string, error) {
	return t.shell.Cmd(t.bin, "switch-client", "-t", sessionTarget(targetSession))
}

func (t *RealTmux) SendKeys(targetPane string, keys string) (string, error) {
	return t.shell.Cmd(t.bin, "send-keys", "-t", sessionTarget(targetPane), keys, "Enter")
}

func (t *RealTmux) NewSession(sessionName string, startDir string) (string, error) {
	return t.shell.Cmd(t.bin, "new-session", "-d", "-s", escapeFormatKeepStyles(sessionName), "-c", escapeFormat(startDir))
}

func (t *RealTmux) CapturePane(targetSession string) (string, error) {
	return t.shell.Cmd(t.bin, "capture-pane", "-e", "-p", "-t", sessionTarget(targetSession))
}

func (t *RealTmux) NextWindowInSession(targetSession string) (string, error) {
	return t.shell.Cmd(t.bin, "next-window", "-t", sessionTarget(targetSession))
}

func (t *RealTmux) IsAttached() bool {
	return len(t.os.Getenv("TMUX")) > 0
}

func (t *RealTmux) SwitchClientTarget(client string, targetSession string) (string, error) {
	return t.shell.Cmd(t.bin, "switch-client", "-c", client, "-t", sessionTarget(targetSession))
}

func (t *RealTmux) CaptureCurrentPane(history int) (string, error) {
	args := []string{"capture-pane", "-J", "-p"}
	if history > 0 {
		args = append(args, "-S", "-"+strconv.Itoa(history))
	}
	return t.shell.Cmd(t.bin, args...)
}

func (t *RealTmux) CurrentPanePath() (string, error) {
	return t.shell.Cmd(t.bin, "display-message", "-p", "#{pane_current_path}")
}

// tmux is the reference backend: it satisfies mux.Mux and every capability.
var (
	_ mux.Mux                  = (*RealTmux)(nil)
	_ mux.PaneNavigator        = (*RealTmux)(nil)
	_ mux.ClientSwitcher       = (*RealTmux)(nil)
	_ mux.PaneReader           = (*RealTmux)(nil)
	_ mux.SessionKiller        = (*RealTmux)(nil)
	_ mux.CurrentSessionGetter = (*RealTmux)(nil)
	_ mux.Splitter             = (*RealTmux)(nil)
)

func (t *RealTmux) Name() string { return "tmux" }
