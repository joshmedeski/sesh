// Package update tells the user when a newer sesh release is available.
package update

import (
	"encoding/json"
	"fmt"
	"go/build"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/mod/semver"

	"github.com/joshmedeski/sesh/v2/cache"
)

const (
	releasesURL = "https://api.github.com/repos/joshmedeski/sesh/releases/latest"
	releaseKey  = "latest"
)

// Notice returns the version change on one line and how to upgrade on the next
// when a release newer than current exists, or "" when there is none, the check
// is disabled, or the binary is managed by Nix. It hits GitHub at most once a
// day.
func Notice(current string) string {
	if os.Getenv("SESH_NO_UPDATE_NOTIFIER") != "" || !semver.IsValid(canonical(current)) {
		return ""
	}
	ns := cache.NewNamespace[string]("latest-release", 1, 24*time.Hour).WithMissingTTL(time.Hour)
	exe, _ := os.Executable()
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return format(current, latestRelease(ns, releasesURL), exe)
}

func latestRelease(ns *cache.Namespace[string], url string) string {
	entries := ns.Load()
	if tag, _, fresh := ns.Lookup(entries, releaseKey); fresh {
		return tag
	}
	tag, err := fetchLatest(url)
	if err != nil {
		entries.PutMissing(releaseKey)
	} else {
		entries.Put(releaseKey, tag)
	}
	_ = ns.Save(entries)
	return tag
}

func fetchLatest(url string) (string, error) {
	client := http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("latest release: %s", resp.Status)
	}
	var release struct {
		TagName string `json:"tag_name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return "", err
	}
	return release.TagName, nil
}

func format(current, latest, exe string) string {
	cur, lat := canonical(current), canonical(latest)
	if !semver.IsValid(cur) || !semver.IsValid(lat) || semver.Compare(lat, cur) <= 0 {
		return ""
	}
	hint, ok := upgradeHint(exe, lat)
	if !ok {
		return ""
	}
	return fmt.Sprintf("sesh update: %s → %s\n%s", cur, lat, hint)
}

func upgradeHint(exe, latest string) (string, bool) {
	slashed := filepath.ToSlash(exe)
	switch {
	case strings.Contains(slashed, "/nix/store/"):
		return "", false
	case strings.Contains(slashed, "/Cellar/"):
		return "brew upgrade sesh", true
	case filepath.Dir(exe) == goBin():
		return "go install github.com/joshmedeski/sesh/v2@latest", true
	default:
		return "https://github.com/joshmedeski/sesh/releases/tag/" + latest, true
	}
}

func goBin() string {
	if bin := os.Getenv("GOBIN"); bin != "" {
		return bin
	}
	paths := filepath.SplitList(build.Default.GOPATH)
	if len(paths) == 0 {
		return ""
	}
	return filepath.Join(paths[0], "bin")
}

func canonical(v string) string {
	if v != "" && !strings.HasPrefix(v, "v") {
		return "v" + v
	}
	return v
}
