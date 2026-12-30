package rex

import (
	"time"

	"github.com/joshmedeski/sesh/v2/cache"
)

const switchHistoryTTL = 30 * 24 * time.Hour

type switchHistory struct {
	store *cache.Namespace[struct{}]
}

// RecordSwitches keeps the time of every switch sesh makes in dir, because Rex
// only reports when a session was last resized, not when it was last shown.
func (r *Rex) RecordSwitches(dir string) *Rex {
	r.switches = &switchHistory{store: cache.NewNamespaceInDir[struct{}](dir, "rex-switches", 1, switchHistoryTTL)}
	return r
}

func (h *switchHistory) record(from, to string) error {
	unlock, err := cache.LockFile(h.store.Path() + ".lock")
	if err != nil {
		return err
	}
	defer unlock()

	entries := h.store.Load()
	for id, entry := range entries {
		if !h.store.Fresh(entry) {
			delete(entries, id)
		}
	}
	now := time.Now()
	if from != "" {
		entries[from] = cache.Entry[struct{}]{FetchedAt: now.Add(-time.Millisecond)}
	}
	entries[to] = cache.Entry[struct{}]{FetchedAt: now}
	return h.store.Save(entries)
}

func (h *switchHistory) apply(sessions []snapshotSession) []snapshotSession {
	if h == nil {
		return sessions
	}
	entries := h.store.Load()
	for i, s := range sessions {
		entry, ok := entries[s.ID]
		if ok && (s.ShownAt == nil || entry.FetchedAt.After(*s.ShownAt)) {
			sessions[i].ShownAt = &entry.FetchedAt
		}
	}
	return sessions
}
