package picker

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"

	"github.com/joshmedeski/sesh/v2/model"
)

func scriptModel(tweak func(*Options)) Model {
	sessions := testSessions()
	opts := testOptions()
	opts.ScriptActions = true
	if tweak != nil {
		tweak(&opts)
	}
	m := New(testFetchFunc(sessions), opts)
	result, _ := m.Update(sessionsLoadedMsg{sessions: sessions})
	m = result.(Model)
	m.height = 30
	return m
}

func TestScriptActions(t *testing.T) {
	m := press(scriptModel(nil), tea.KeyPressMsg{Code: tea.KeyEnter})
	assert.Equal(t, "my-project", m.Chosen())
	assert.Equal(t, "", m.Action())

	m = press(scriptModel(nil), tea.KeyPressMsg{Code: tea.KeyEnter, Mod: tea.ModShift})
	assert.Equal(t, "my-project", m.Chosen())
	assert.Equal(t, model.PickerWindow, m.Action())

	m = press(scriptModel(nil), tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	assert.Equal(t, model.PickerSplit, m.Action())

	m = scriptModel(nil)
	assert.False(t, m.Keep())
	m = press(m, tea.KeyPressMsg{Code: 'g', Mod: tea.ModCtrl})
	assert.True(t, m.Keep())
	assert.Contains(t, m.View().Content, "keep output: on (ctrl+g)")
}

func TestScriptActionsOffInSessionPicker(t *testing.T) {
	m := press(newTestModel(), tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	assert.Equal(t, "", m.Chosen())
	assert.Equal(t, "", m.Action())
}

func TestKeyOverrides(t *testing.T) {
	m := press(scriptModel(func(o *Options) {
		o.Keys = map[string][]string{model.PickerWindow: {"ctrl+d"}}
	}), tea.KeyPressMsg{Code: 'd', Mod: tea.ModCtrl})
	assert.Equal(t, model.PickerWindow, m.Action(), "an override takes the key from half_page_down")

	m = press(scriptModel(func(o *Options) {
		o.Keys = map[string][]string{model.PickerWindow: {"ctrl+d"}}
	}), tea.KeyPressMsg{Code: tea.KeyEnter, Mod: tea.ModShift})
	assert.Equal(t, "", m.Action(), "an override replaces the action's default keys")
}
