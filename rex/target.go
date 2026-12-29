package rex

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/mux"
)

var idTarget = regexp.MustCompile(`^(block|window):[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)

func (r *Rex) ResolveTarget(target string) (model.MuxTarget, bool, error) {
	if idTarget.MatchString(target) {
		return r.resolveID(target)
	}
	session, index, ok := mux.SplitWindowIndex(target)
	if !ok {
		return model.MuxTarget{}, false, nil
	}
	scoped, name := r.at(session)
	id, err := scoped.sessionID(name)
	if err != nil {
		return model.MuxTarget{}, false, nil
	}
	list, err := scoped.windows(id)
	if err != nil {
		return model.MuxTarget{}, false, err
	}
	position, err := strconv.Atoi(index)
	if err != nil || position < 1 || position > len(list.Windows) {
		return model.MuxTarget{}, false, fmt.Errorf("rex window %q not found", target)
	}
	return model.MuxTarget{Session: session, Window: list.Windows[position-1].ID}, true, nil
}

func (r *Rex) resolveID(target string) (model.MuxTarget, bool, error) {
	sessions, err := r.allSnapshots()
	if err != nil {
		return model.MuxTarget{}, false, err
	}
	for _, s := range sessions {
		for _, w := range s.Windows {
			found := model.MuxTarget{Session: s.Label, Window: w.ID}
			if slices.Contains(w.BlockIDs, target) {
				found.Pane = target
			} else if w.ID != target {
				continue
			}
			r.ids[s.Label] = s.ID
			return found, true, nil
		}
	}
	kind, _, _ := strings.Cut(target, ":")
	return model.MuxTarget{}, false, fmt.Errorf("rex %s %q not found", kind, target)
}

func (r *Rex) FocusTarget(target model.MuxTarget) error {
	scoped, name := r.at(target.Session)
	id, err := scoped.sessionID(name)
	if err != nil {
		return err
	}
	if _, err := scoped.run("window", "focus", "-s", id, target.Window); err != nil {
		return err
	}
	if target.Pane == "" {
		return nil
	}
	_, err = scoped.run("block", "focus", "-s", id, "-w", target.Window, target.Pane)
	return err
}
