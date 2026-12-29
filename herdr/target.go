package herdr

import (
	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/mux"
)

func (h *Herdr) ResolveTarget(target string) (model.MuxTarget, bool, error) {
	if paneIDPattern.MatchString(target) {
		p, err := h.resolvePane(target)
		if err != nil {
			return model.MuxTarget{}, false, err
		}
		return h.muxTarget(p.WorkspaceID, p.TabID, p.ID)
	}
	if !tabIDPattern.MatchString(target) {
		session, _, ok := mux.SplitWindowIndex(target)
		if !ok {
			return model.MuxTarget{}, false, nil
		}
		if _, err := h.resolveWorkspace(session); err != nil {
			return model.MuxTarget{}, false, nil
		}
	}
	t, err := h.resolveTab(target)
	if err != nil {
		return model.MuxTarget{}, false, err
	}
	return h.muxTarget(t.WorkspaceID, t.ID, "")
}

func (h *Herdr) muxTarget(workspaceID string, tabID string, paneID string) (model.MuxTarget, bool, error) {
	w, err := h.resolveWorkspace(workspaceID)
	if err != nil {
		return model.MuxTarget{}, false, err
	}
	return model.MuxTarget{Session: w.Label, SessionID: w.ID, Window: tabID, Pane: paneID}, true, nil
}

func (h *Herdr) FocusTarget(target model.MuxTarget) error {
	if _, err := h.focusTab(target.Window); err != nil {
		return err
	}
	if target.Pane == "" {
		return nil
	}
	if err := call(h.client, "pane.focus", map[string]any{"pane_id": target.Pane}, nil); err != nil {
		return err
	}
	h.invalidate()
	return nil
}
