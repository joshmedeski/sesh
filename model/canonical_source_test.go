package model

import "testing"

func TestCanonicalSource(t *testing.T) {
	for in, want := range map[string]string{
		"tmux":      "running",
		"TMUX":      "running",
		"tmux-pane": "pane",
		"running":   "running",
		"zoxide":    "zoxide",
	} {
		if got := CanonicalSource(in); got != want {
			t.Errorf("CanonicalSource(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLegacySourceRoundTrips(t *testing.T) {
	for _, src := range []string{"running", "pane", "zoxide"} {
		if got := CanonicalSource(LegacySource(src)); got != src {
			t.Errorf("round trip of %q = %q", src, got)
		}
	}
}
