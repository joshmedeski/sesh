package nativehost

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/joshmedeski/sesh/v2/shell"
)

const (
	HostName    = "com.joshmedeski.sesh"
	ExtensionID = "fddgikhjecacmidkdeemclmdffjjkmgh"
)

var ErrNoBrowsers = errors.New("no supported browser found")

var inheritedEnv = []string{
	"ENV",
	"TMUX", "TMUX_PANE",
	"REX_BLOCK", "REX_SESSION",
	"HERDR_ENV", "HERDR_WORKSPACE_ID", "HC_TERMINAL_ID",
	"SESH_CLIENT", "SESH_REX_BLOCK", "SESH_REX_CLIENT",
}

var capturedEnv = []string{
	"LANG", "LC_ALL", "LC_CTYPE",
	"XDG_CONFIG_HOME", "XDG_CACHE_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME",
	"GH_CONFIG_DIR", "TMUX_TMPDIR", "_ZO_DATA_DIR",
}

type Browser struct {
	Name string
	dir  string
}

var macBrowsers = []Browser{
	{"Google Chrome", "Google/Chrome"},
	{"Chromium", "Chromium"},
	{"Brave", "BraveSoftware/Brave-Browser"},
	{"Microsoft Edge", "Microsoft Edge"},
	{"Arc", "Arc/User Data"},
	{"Vivaldi", "Vivaldi"},
	{"Helium", "net.imput.helium"},
	{"Ardia", "com.ardia.browser/Chromium"},
}

var linuxBrowsers = []Browser{
	{"Google Chrome", "google-chrome"},
	{"Chromium", "chromium"},
	{"Brave", "BraveSoftware/Brave-Browser"},
	{"Microsoft Edge", "microsoft-edge"},
	{"Vivaldi", "vivaldi"},
	{"Helium", "net.imput.helium"},
}

type Installer struct {
	GOOS       string
	Home       string
	Getenv     func(string) string
	SeshBin    string
	Path       string
	ConfigPath string
}

type Installed struct {
	Browser  string
	Manifest string
}

type manifest struct {
	Name           string   `json:"name"`
	Description    string   `json:"description"`
	Path           string   `json:"path"`
	Type           string   `json:"type"`
	AllowedOrigins []string `json:"allowed_origins"`
}

// Install registers the host with every supported browser that has a profile
// folder.
func (i Installer) Install() ([]Installed, error) {
	root, browsers, err := i.browsers()
	if err != nil {
		return nil, err
	}

	var found []Browser
	for _, b := range browsers {
		if info, err := os.Stat(filepath.Join(root, b.dir)); err == nil && info.IsDir() {
			found = append(found, b)
		}
	}
	if len(found) == 0 {
		return nil, fmt.Errorf("%w in %s", ErrNoBrowsers, root)
	}

	wrapper := i.wrapperPath()
	if err := writeFile(wrapper, []byte(i.wrapperScript()), 0o755); err != nil {
		return nil, err
	}
	body, err := json.MarshalIndent(manifest{
		Name:           HostName,
		Description:    "sesh, the smart terminal session manager",
		Path:           wrapper,
		Type:           "stdio",
		AllowedOrigins: []string{"chrome-extension://" + ExtensionID + "/"},
	}, "", "  ")
	if err != nil {
		return nil, err
	}

	var installed []Installed
	for _, b := range found {
		path := filepath.Join(root, b.dir, "NativeMessagingHosts", HostName+".json")
		if err := writeFile(path, append(body, '\n'), 0o644); err != nil {
			return installed, fmt.Errorf("%s: %w", b.Name, err)
		}
		installed = append(installed, Installed{Browser: b.Name, Manifest: path})
	}
	return installed, nil
}

func (i Installer) wrapperPath() string {
	return filepath.Join(i.xdgDir("XDG_DATA_HOME", ".local", "share"), "sesh", "browser-host")
}

func (i Installer) browsers() (string, []Browser, error) {
	switch i.GOOS {
	case "darwin":
		return filepath.Join(i.Home, "Library", "Application Support"), macBrowsers, nil
	case "linux":
		return i.xdgDir("XDG_CONFIG_HOME", ".config"), linuxBrowsers, nil
	}
	return "", nil, fmt.Errorf("the browser extension isn't supported on %s yet, only macOS and Linux", i.GOOS)
}

func (i Installer) xdgDir(key string, fallback ...string) string {
	if dir := i.Getenv(key); filepath.IsAbs(dir) {
		return dir
	}
	return filepath.Join(append([]string{i.Home}, fallback...)...)
}

func (i Installer) wrapperScript() string {
	var b strings.Builder
	b.WriteString("#!/bin/sh\n")
	b.WriteString("unset " + strings.Join(inheritedEnv, " ") + "\n")
	b.WriteString("export PATH=" + shell.Quote(i.Path) + "\n")
	for _, key := range capturedEnv {
		if value := i.Getenv(key); value != "" {
			b.WriteString("export " + key + "=" + shell.Quote(value) + "\n")
		}
	}
	b.WriteString("exec " + shell.Quote(i.SeshBin))
	if i.ConfigPath != "" {
		b.WriteString(" --config " + shell.Quote(i.ConfigPath))
	}
	b.WriteString(" browser host\n")
	return b.String()
}

func writeFile(path string, content []byte, perm os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, content, perm); err != nil {
		return err
	}
	return os.Chmod(path, perm)
}
