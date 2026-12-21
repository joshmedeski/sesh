package update

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/joshmedeski/sesh/v2/cache"
)

func TestFormat(t *testing.T) {
	gobin := t.TempDir()
	t.Setenv("GOBIN", gobin)
	other := filepath.Join(t.TempDir(), "sesh")

	tests := []struct {
		name    string
		current string
		latest  string
		exe     string
		want    string
	}{
		{"newer release via brew", "2.35.0", "v2.36.0", filepath.FromSlash("/opt/homebrew/Cellar/sesh/2.35.0/bin/sesh"), "sesh update: v2.35.0 → v2.36.0\nbrew upgrade sesh"},
		{"newer release via go install", "v2.35.0", "v2.36.0", filepath.Join(gobin, "sesh"), "sesh update: v2.35.0 → v2.36.0\ngo install github.com/joshmedeski/sesh/v2@latest"},
		{"newer release elsewhere", "2.35.0", "v2.36.0", other, "sesh update: v2.35.0 → v2.36.0\nhttps://github.com/joshmedeski/sesh/releases/tag/v2.36.0"},
		{"nix manages upgrades", "2.35.0", "v2.36.0", filepath.FromSlash("/nix/store/abc-sesh-2.35.0/bin/sesh"), ""},
		{"up to date", "2.36.0", "v2.36.0", other, ""},
		{"ahead of latest", "2.37.0", "v2.36.0", other, ""},
		{"dev build", "dev", "v2.36.0", other, ""},
		{"no known release", "2.35.0", "", other, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, format(tt.current, tt.latest, tt.exe))
		})
	}
}

func TestLatestRelease(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		_, _ = w.Write([]byte(`{"tag_name":"v2.36.0"}`))
	}))
	defer srv.Close()

	ns := cache.NewNamespaceInDir[string](t.TempDir(), "latest-release", 1, time.Hour)

	assert.Equal(t, "v2.36.0", latestRelease(ns, srv.URL))
	assert.Equal(t, "v2.36.0", latestRelease(ns, srv.URL))
	assert.Equal(t, 1, calls, "a fresh cached release is not refetched")
}

func TestLatestReleaseCachesFailures(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()

	ns := cache.NewNamespaceInDir[string](t.TempDir(), "latest-release", 1, time.Hour)

	assert.Empty(t, latestRelease(ns, srv.URL))
	assert.Empty(t, latestRelease(ns, srv.URL))
	assert.Equal(t, 1, calls, "a failed fetch is not retried until it expires")
}

func TestNoticeOptOut(t *testing.T) {
	t.Setenv("SESH_NO_UPDATE_NOTIFIER", "1")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	assert.Empty(t, Notice("0.0.1"))
}
