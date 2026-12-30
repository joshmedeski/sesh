package rex

import (
	"testing"
	"time"

	"github.com/joshmedeski/sesh/v2/cache"
	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/oswrap"
	"github.com/joshmedeski/sesh/v2/shell"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func switchBetween(t *testing.T, dir, fromID, toID, toName string) {
	t.Helper()
	sh := shell.NewMockShell(t)
	os := oswrap.NewMockOs(t)
	os.EXPECT().Getenv("SESH_REX_CLIENT").Return("")
	os.EXPECT().Getenv("REX_BLOCK").Return("block:me")
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "session", "ls", "--json", "--short=false").
		Return(`{"sessions":[{"session_id":"session:a","label":"a"},{"session_id":"session:b","label":"b"},{"session_id":"session:c","label":"c"}]}`, nil)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "client", "ls", "--json").Return(`{"clients":[]}`, nil)
	sh.EXPECT().CmdCapture("rex", "do", "session.select", "session_id="+toID).Return("", nil)
	sh.EXPECT().CmdCapture("rex", "--autostart=false", "whoami", "--json").Return(`{"session_id":"`+fromID+`"}`, nil)

	_, err := New(os, sh, false).RecordSwitches(dir).SwitchOrAttach(toName, model.ConnectOpts{})
	require.NoError(t, err)
}

func listedNames(t *testing.T, dir string) []string {
	t.Helper()
	sh := shell.NewMockShell(t)
	sh.EXPECT().CmdCapture("env", "-u", "REX_BLOCK", "rex", "--autostart=false", "do", "-e", snapshotScript, "--json").
		Return(`{"sessions":[
			{"id":"session:a","label":"a","shown_at":"2026-12-02T15:00:00Z"},
			{"id":"session:b","label":"b","shown_at":"2026-12-02T16:00:00Z"},
			{"id":"session:c","label":"c"}
		]}`, nil)
	sessions, err := New(oswrap.NewMockOs(t), sh, false).RecordSwitches(dir).ListSessions()
	require.NoError(t, err)
	names := []string{}
	for _, s := range sessions {
		names = append(names, s.Name)
	}
	return names
}

func TestRecordedSwitchesOverrideStaleShownTimes(t *testing.T) {
	dir := t.TempDir()
	assert.Equal(t, []string{"b", "a", "c"}, listedNames(t, dir))

	switchBetween(t, dir, "session:b", "session:a", "a")
	assert.Equal(t, []string{"a", "b", "c"}, listedNames(t, dir))

	switchBetween(t, dir, "session:a", "session:b", "b")
	assert.Equal(t, []string{"b", "a", "c"}, listedNames(t, dir))
}

func TestRecordedSwitchIncludesTheSessionLeft(t *testing.T) {
	dir := t.TempDir()

	switchBetween(t, dir, "session:c", "session:a", "a")

	assert.Equal(t, []string{"a", "c", "b"}, listedNames(t, dir))
}

func TestRecordDropsExpiredSwitches(t *testing.T) {
	r := New(oswrap.NewMockOs(t), shell.NewMockShell(t), false).RecordSwitches(t.TempDir())
	old := time.Now().Add(-switchHistoryTTL - time.Hour)
	require.NoError(t, r.switches.store.Save(cache.Entries[struct{}]{"session:gone": {FetchedAt: old}}))

	require.NoError(t, r.switches.record("", "session:a"))

	entries := r.switches.store.Load()
	assert.Len(t, entries, 1)
	assert.Contains(t, entries, "session:a")
}
