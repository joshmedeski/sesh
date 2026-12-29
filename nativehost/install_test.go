package nativehost

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func env(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestExtensionIDMatchesTheManifestKey(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("..", "extension", "manifest.json"))
	require.NoError(t, err)
	var extension struct {
		Key string `json:"key"`
	}
	require.NoError(t, json.Unmarshal(content, &extension))
	key, err := base64.StdEncoding.DecodeString(extension.Key)
	require.NoError(t, err)

	sum := sha256.Sum256(key)
	id := strings.Map(func(r rune) rune {
		if r >= 'a' {
			return r - 'a' + 'k'
		}
		return r - '0' + 'a'
	}, hex.EncodeToString(sum[:16]))
	assert.Equal(t, id, ExtensionID)
}

func TestInstallWritesOnlyToBrowsersThatExist(t *testing.T) {
	for goos, dirs := range map[string][]string{
		"darwin": {"Library/Application Support/Google/Chrome", "Library/Application Support/com.ardia.browser/Chromium"},
		"linux":  {".config/google-chrome", ".config/chromium"},
	} {
		t.Run(goos, func(t *testing.T) {
			home := t.TempDir()
			for _, dir := range dirs {
				require.NoError(t, os.MkdirAll(filepath.Join(home, filepath.FromSlash(dir)), 0o755))
			}
			installer := Installer{GOOS: goos, Home: home, Getenv: env(nil), SeshBin: "sesh"}

			installed, err := installer.Install()
			require.NoError(t, err)
			require.Len(t, installed, len(dirs))
			for n, dir := range dirs {
				path := filepath.Join(home, filepath.FromSlash(dir), "NativeMessagingHosts", HostName+".json")
				assert.Equal(t, path, installed[n].Manifest)
				content, err := os.ReadFile(path)
				require.NoError(t, err)
				var got manifest
				require.NoError(t, json.Unmarshal(content, &got))
				assert.Equal(t, HostName, got.Name)
				assert.Equal(t, "stdio", got.Type)
				assert.Equal(t, installer.wrapperPath(), got.Path)
				assert.Equal(t, []string{"chrome-extension://" + ExtensionID + "/"}, got.AllowedOrigins)
			}

			_, err = installer.Install()
			assert.NoError(t, err)
		})
	}
}

func TestInstallWithoutABrowserWritesNothing(t *testing.T) {
	home := t.TempDir()
	installer := Installer{GOOS: "linux", Home: home, Getenv: env(nil)}
	_, err := installer.Install()
	require.ErrorIs(t, err, ErrNoBrowsers)
	entries, err := os.ReadDir(home)
	require.NoError(t, err)
	assert.Empty(t, entries)
}

func TestInstallRejectsWindows(t *testing.T) {
	_, err := Installer{GOOS: "windows", Home: t.TempDir(), Getenv: env(nil)}.Install()
	assert.ErrorContains(t, err, "windows")
}

func TestInstallHonorsXDGDirs(t *testing.T) {
	config, data := t.TempDir(), t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(config, "chromium"), 0o755))
	installer := Installer{
		GOOS:   "linux",
		Home:   t.TempDir(),
		Getenv: env(map[string]string{"XDG_CONFIG_HOME": config, "XDG_DATA_HOME": data}),
	}
	installed, err := installer.Install()
	require.NoError(t, err)
	require.Len(t, installed, 1)
	assert.FileExists(t, filepath.Join(config, "chromium", "NativeMessagingHosts", HostName+".json"))
	assert.FileExists(t, filepath.Join(data, "sesh", "browser-host"))
}

func TestWrapperStartsTheHostWithACleanEnvironment(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the wrapper is a POSIX shell script")
	}
	home := filepath.Join(t.TempDir(), "it's home")
	require.NoError(t, os.MkdirAll(filepath.Join(home, ".config", "chromium"), 0o755))
	sesh := filepath.Join(home, "sesh")
	script := "#!/bin/sh\necho \"args=$*\"\necho \"path=$PATH\"\necho \"block=$REX_BLOCK\"\necho \"env=$ENV\"\necho \"tmpdir=$TMUX_TMPDIR\"\n"
	require.NoError(t, os.WriteFile(sesh, []byte(script), 0o755))

	installer := Installer{
		GOOS:       "linux",
		Home:       home,
		Getenv:     env(map[string]string{"TMUX_TMPDIR": "/tmp/mux dir"}),
		SeshBin:    sesh,
		Path:       "/custom/bin:/usr/bin:/bin",
		ConfigPath: "/my config.toml",
	}
	_, err := installer.Install()
	require.NoError(t, err)

	cmd := exec.Command(installer.wrapperPath(), "chrome-extension://"+ExtensionID+"/")
	cmd.Env = []string{"PATH=/usr/bin:/bin", "REX_BLOCK=block:1", "ENV=debug"}
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	assert.Equal(t, "args=--config /my config.toml browser host\npath=/custom/bin:/usr/bin:/bin\nblock=\nenv=\ntmpdir=/tmp/mux dir\n", string(out))
}
