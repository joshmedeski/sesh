// Package mux is the seam between sesh and the terminal multiplexer it drives.
//
// Everything that lists, creates, focuses or types into sessions goes through
// Mux rather than a concrete tmux client, so a second backend (herdr) can slot
// in behind the connector, lister, startup and previewer without those
// packages knowing which multiplexer is running. tmux, herdr and herdr-app
// implement it; tmux's own interface is a superset of these.
//
// Operations that only make sense on one multiplexer live on the optional
// capability interfaces below. Callers type-assert for them and degrade when
// the backend doesn't offer one, instead of every backend growing stubs.
package mux

import "github.com/joshmedeski/sesh/v2/model"

// Mux is what every backend must provide. Names and targets are the
// multiplexer's own identifiers (a tmux session name, a herdr workspace ID);
// sesh passes back what the backend handed out.
type Mux interface {
	// Name identifies the backend ("tmux", "herdr", "herdr-app"). Sources and strategies
	// that only make sense on one multiplexer check it.
	Name() string

	// IsAttached reports whether sesh is running inside the multiplexer, which
	// decides between switching the current client and attaching a new one.
	IsAttached() bool

	ListSessions() ([]*model.MuxSession, error)
	NewSession(sessionName string, startDir string) (string, error)
	RenameSession(target string, newName string) (string, error)
	// SwitchOrAttach brings the user to a session, switching the current client
	// when inside the multiplexer or when opts.Switch asks for it, attaching
	// otherwise.
	SwitchOrAttach(name string, opts model.ConnectOpts) (string, error)
	SwitchClient(targetSession string) (string, error)

	// SendKeys types command into the target followed by Enter.
	SendKeys(target string, command string) (string, error)
	// CapturePane returns the visible contents of the session's active pane,
	// with ANSI escapes, for previews.
	CapturePane(targetSession string) (string, error)

	ListWindows(targetSession string) ([]*model.MuxWindow, error)
	// ListAllWindowNames returns window names keyed by session name, in one
	// call. format is a tmux format string; backends without a format language
	// ignore it.
	ListAllWindowNames(format string) (map[string][]string, error)
	ListAllWindows() (map[string][]model.MuxWindow, error)
	NewWindowInSession(opts model.MuxWindowOpts) (string, error)
	NextWindowInSession(targetSession string) (string, error)
	SelectWindow(targetWindow string) (string, error)
}

// PaneNavigator addresses individual panes across the attached session. It
// backs `sesh list --panes` and connecting to a "window/pane" name.
type PaneNavigator interface {
	ListPanes() ([]*model.MuxPane, error)
	SelectPane(windowIndex int, paneIndex int) (string, error)
}

// ClientSwitcher moves a specific attached client, which is how sesh switches
// sessions when it is launched from outside the multiplexer (a GUI launcher,
// an osascript binding) and there is no current client to act on.
type TargetFocuser interface {
	// ResolveTarget finds the window or pane a target names. It reports false
	// when target isn't written like one, and an error when it is but the
	// window or pane doesn't exist.
	ResolveTarget(target string) (model.MuxTarget, bool, error)
	FocusTarget(target model.MuxTarget) error
}

type ClientSwitcher interface {
	ListClients() ([]model.MuxClient, error)
	// ResolveClient picks the client a switch should move, or "" when there is
	// no better answer than the multiplexer's default.
	ResolveClient() string
	SwitchClientTarget(client string, targetSession string) (string, error)
}

// Messenger shows a transient message in the multiplexer's status area.
type Messenger interface {
	DisplayMessage(message string) (string, error)
}

// PaneLayout splits windows into configured panes and arranges them.
type PaneLayout interface {
	NewPaneInWindow(opts model.MuxPaneOpts) (string, error)
	SelectLayout(targetWindow string, layout string) (string, error)
	SelectPaneByID(paneID string) (string, error)
	ZoomPane(target string) (string, error)
}

// Splitter opens a focused pane beside the current one, running opts.Command,
// which backs `sesh scripts --split`.
type Splitter interface {
	SplitPane(opts model.MuxPaneOpts) (string, error)
}

// PaneReader reads the pane sesh was launched from, which backs `sesh url`.
type PaneReader interface {
	CaptureCurrentPane(history int) (string, error)
	CurrentPanePath() (string, error)
	FocusedSessionPath() (string, error)
}

// SessionKiller ends a session, which backs ctrl+x in the picker.
type SessionKiller interface {
	KillSession(target string) (string, error)
}

// TargetedLister lists only the sessions on the host a target names, so a
// lookup of one session doesn't wait on every host.
type TargetedLister interface {
	ListSessionsFor(target string) ([]*model.MuxSession, error)
}

type CurrentSessionGetter interface {
	GetCurrentSession() (string, error)
}

// StaleSessionOrderer marks backends whose LastAttached times can lag behind
// what the user is looking at, so the first session listed isn't reliably the
// current one.
type StaleSessionOrderer interface {
	SessionOrderMayBeStale()
}

// PanePathFollower marks backends that report a session's path as the directory
// its active pane is in now, rather than the one the session was started in.
type PanePathFollower interface {
	PathFollowsPane()
}
