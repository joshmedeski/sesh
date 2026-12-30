package tmux

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/mux"
)

var _ mux.TargetFocuser = (*RealTmux)(nil)

var (
	idTarget    = regexp.MustCompile(`^[@%]\d+$`)
	indexTarget = regexp.MustCompile(`^(.+):(\d+)(?:\.(\d+))?$`)
)

var targetFormat = strings.Join([]string{"#{window_id}", "#{window_index}", "#{pane_id}", "#{pane_index}", "#{session_name}"}, separator)

func (t *RealTmux) ResolveTarget(target string) (model.MuxTarget, bool, error) {
	if idTarget.MatchString(target) {
		found, ok := t.lookupTarget(target)
		if !ok {
			return model.MuxTarget{}, false, fmt.Errorf("tmux target %q not found", target)
		}
		if strings.HasPrefix(target, "@") {
			found.Pane = ""
		}
		return found.MuxTarget, true, nil
	}
	m := indexTarget.FindStringSubmatch(target)
	if m == nil {
		return model.MuxTarget{}, false, nil
	}
	session, window, pane := m[1], m[2], m[3]
	if _, ok := t.lookupTarget("=" + session + ":"); !ok {
		return model.MuxTarget{}, false, nil
	}
	found, ok := t.lookupTarget("=" + target)
	if !ok || found.windowIndex != window || (pane != "" && found.paneIndex != pane) {
		return model.MuxTarget{}, false, fmt.Errorf("tmux target %q not found", target)
	}
	if pane == "" {
		found.Pane = ""
	}
	return found.MuxTarget, true, nil
}

type foundTarget struct {
	model.MuxTarget
	windowIndex string
	paneIndex   string
}

// tmux exits 0 for a missing target: an unknown ID prints empty fields, and an
// unknown index prints the session's current window or pane
func (t *RealTmux) lookupTarget(target string) (foundTarget, bool) {
	out, err := t.shell.Cmd(t.bin, "display-message", "-p", "-t", target, targetFormat)
	if err != nil {
		return foundTarget{}, false
	}
	fields := strings.SplitN(strings.TrimSpace(out), separator, 5)
	if len(fields) != 5 || fields[0] == "" || fields[4] == "" {
		return foundTarget{}, false
	}
	return foundTarget{
		MuxTarget:   model.MuxTarget{Window: fields[0], Pane: fields[2], Session: fields[4]},
		windowIndex: fields[1],
		paneIndex:   fields[3],
	}, true
}

func (t *RealTmux) FocusTarget(target model.MuxTarget) error {
	if _, err := t.SelectWindow(target.Window); err != nil {
		return err
	}
	if target.Pane == "" {
		return nil
	}
	_, err := t.SelectPaneByID(target.Pane)
	return err
}
