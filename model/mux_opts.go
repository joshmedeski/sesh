package model

// MuxWindowOpts are the arguments for `tmux new-window`.
type MuxWindowOpts struct {
	Name          string
	StartDir      string
	TargetSession string
	// Command becomes the new pane's process, so the window closes when the
	// command exits. Empty starts the default shell.
	Command    string
	Background bool // -d: create the window without making it the active one
}

type MuxPaneOpts struct {
	TargetWindow string
	TargetPane   string
	StartDir     string
	Command      string
}
