package tmux

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/joshmedeski/sesh/v2/model"
)

func (t *RealTmux) NewPaneInWindow(opts model.MuxPaneOpts) (string, error) {
	target := cmp.Or(opts.TargetPane, sessionTarget(opts.TargetWindow))
	args := []string{"split-window", "-d", "-P", "-F", "#{pane_id}", "-t", target}
	if opts.StartDir != "" {
		args = append(args, "-c", escapeFormat(opts.StartDir))
	}

	paneID, err := t.shell.Cmd(t.bin, args...)
	if err != nil {
		return "", fmt.Errorf("split window: %w", err)
	}
	return strings.TrimSpace(paneID), nil
}

func (t *RealTmux) SplitPane(opts model.MuxPaneOpts) (string, error) {
	args := []string{"split-window", "-P", "-F", "#{pane_id}"}
	if opts.TargetPane != "" {
		args = append(args, "-t", opts.TargetPane)
	}
	if opts.StartDir != "" {
		args = append(args, "-c", escapeFormat(opts.StartDir))
	}
	if opts.Command != "" {
		args = append(args, opts.Command)
	}
	paneID, err := t.shell.Cmd(t.bin, args...)
	if err != nil {
		return "", fmt.Errorf("split window: %w", err)
	}
	return strings.TrimSpace(paneID), nil
}
