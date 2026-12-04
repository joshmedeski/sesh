package json

import (
	"strings"
	"testing"

	"github.com/joshmedeski/sesh/v2/model"
)

func TestEncodeSessionsKeepsLegacySourceNames(t *testing.T) {
	sessions := []model.SeshSession{{Src: "running"}, {Src: "pane"}, {Src: "zoxide"}}
	got := NewJson().EncodeSessions(sessions)
	for _, want := range []string{`"Src":"tmux"`, `"Src":"tmux-pane"`, `"Src":"zoxide"`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
	if sessions[0].Src != "running" {
		t.Errorf("input mutated: %q", sessions[0].Src)
	}
}
