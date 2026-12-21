package model

const (
	PickerAccept       = "accept"
	PickerCancel       = "cancel"
	PickerUp           = "up"
	PickerDown         = "down"
	PickerHalfPageUp   = "half_page_up"
	PickerHalfPageDown = "half_page_down"
	PickerMark         = "mark"
	PickerKill         = "kill"
	PickerPreview      = "preview"
	PickerKeep         = "keep"
	PickerSwap         = "swap"
	PickerSwapKeep     = "swap_keep"
)

// DefaultPickerKeys maps each picker action to the keys that trigger it.
// [picker.keys] replaces an action's whole list, so an empty list unbinds it.
var DefaultPickerKeys = map[string][]string{
	PickerAccept:       {"enter"},
	PickerCancel:       {"esc", "ctrl+c"},
	PickerUp:           {"up", "ctrl+k", "ctrl+p"},
	PickerDown:         {"down", "ctrl+j", "ctrl+n"},
	PickerHalfPageUp:   {"ctrl+u"},
	PickerHalfPageDown: {"ctrl+d"},
	PickerMark:         {"tab"},
	PickerKill:         {"ctrl+x"},
	PickerPreview:      {"ctrl+o"},
	PickerKeep:         {"ctrl+enter"},
	PickerSwap:         {"shift+enter"},
	PickerSwapKeep:     {"ctrl+shift+enter"},
}

// PickerKeymap resolves the key each keypress triggers, with overrides
// replacing the defaults for the actions they name. A key an override binds is
// taken from whichever default action held it.
func PickerKeymap(overrides map[string][]string) map[string]string {
	keymap := map[string]string{}
	for action, keys := range DefaultPickerKeys {
		if _, ok := overrides[action]; ok {
			continue
		}
		for _, key := range keys {
			keymap[key] = action
		}
	}
	for action, keys := range overrides {
		for _, key := range keys {
			keymap[key] = action
		}
	}
	return keymap
}
