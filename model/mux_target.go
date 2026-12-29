package model

// MuxTarget is a window or pane that exists in a running session. SessionID is
// set by backends where session names can repeat. Window and Pane are in the
// backend's own format, and Pane is empty when the target is a window.
type MuxTarget struct {
	Session   string
	SessionID string
	Window    string
	Pane      string
}
