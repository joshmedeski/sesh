package herdrapp

import (
	"fmt"
	"regexp"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/mux"
)

var idTarget = regexp.MustCompile(`^[tp]\d+$`)

func (a *App) ResolveTarget(target string) (model.MuxTarget, bool, error) {
	session, _, isIndex := mux.SplitWindowIndex(target)
	if isIndex {
		s, err := a.resolveSpace(session)
		if err != nil {
			return model.MuxTarget{}, false, nil
		}
		t, err := a.resolveTab(target)
		if err != nil {
			return model.MuxTarget{}, false, err
		}
		return model.MuxTarget{Session: s.Name, SessionID: s.ID, Window: t.ID}, true, nil
	}
	l, err := a.list()
	if err != nil {
		return model.MuxTarget{}, false, nil
	}
	for _, s := range l.Spaces {
		for _, t := range s.Tabs {
			found := model.MuxTarget{Session: s.Name, SessionID: s.ID, Window: t.ID}
			if t.ID == target {
				return found, true, nil
			}
			for _, term := range t.Terminals {
				if term.Address == target || term.Pane == target {
					found.Pane = term.Address
					return found, true, nil
				}
			}
		}
	}
	if idTarget.MatchString(target) {
		return model.MuxTarget{}, false, fmt.Errorf("herdr-app terminal or pane %q not found", target)
	}
	return model.MuxTarget{}, false, nil
}

func (a *App) FocusTarget(target model.MuxTarget) error {
	if err := a.do("tab.select", map[string]any{"id": target.Window}, nil); err != nil {
		return err
	}
	if target.Pane == "" {
		return nil
	}
	return a.do("pane.focus", map[string]any{"terminal": target.Pane}, nil)
}
