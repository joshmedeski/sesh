package rex

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLuaQuote(t *testing.T) {
	assert.Equal(t, `"C:\\Users\\me\\sesh.exe"`, luaQuote(`C:\Users\me\sesh.exe`))
	assert.Equal(t, `"say \"hi\"\n\009x"`, luaQuote("say \"hi\"\n\tx"))
	assert.Equal(t, `"Application Support/é"`, luaQuote("Application Support/é"))
}

func TestPluginLuaFillsHeader(t *testing.T) {
	out := PluginLua("/bin/sesh", "/a:/b")
	assert.True(t, strings.HasPrefix(out, "local SESH_BIN = \"/bin/sesh\"\nlocal PATH = \"/a:/b\"\n"))
	assert.Contains(t, out, `local CACHE_SCRIPT = "local SESH_BIN = \"/bin/sesh\"`)
	assert.Contains(t, out, "function M.setup(")
}

func TestPluginPathPutsSeshFirstWithoutDuplicates(t *testing.T) {
	home := filepath.FromSlash("/home/me")
	sesh := filepath.Join(home, "go", "bin", "sesh")
	parts := filepath.SplitList(PluginPath(sesh, home, filepath.Join(home, "go", "bin")))
	assert.Equal(t, filepath.Dir(sesh), parts[0])
	seen := map[string]bool{}
	for _, p := range parts {
		assert.False(t, seen[p], "duplicate %s", p)
		seen[p] = true
	}
}

func TestSetupRoundTrip(t *testing.T) {
	for _, content := range []string{"", "rex.bind(\"cmd+d\", \"pane.split\")\n", "a()", "a()\n\n"} {
		added := withSetup(content)
		assert.Contains(t, added, pluginSetup)
		removed, call, err := withoutSetup(added)
		require.NoError(t, err)
		assert.Equal(t, pluginSetup, call)
		assert.Equal(t, strings.TrimRight(content, "\n"), strings.TrimRight(removed, "\n"))
	}
}

func TestWithoutSetupFindsTheEndOfACustomCall(t *testing.T) {
	call := "require(\"sesh\").setup({\n  keys = { last = \"cmd+)\" }, -- (\n  picker = { args = { \"--icons\" } },\n})\n"
	out, removed, err := withoutSetup("a()\n\n" + call + "\nrex.bind(\"cmd+l\", \"x\")\n")
	require.NoError(t, err)
	assert.Equal(t, "a()\n\nrex.bind(\"cmd+l\", \"x\")\n", out)
	assert.Equal(t, call, removed)
}

func TestWithoutSetupRefusesWhatItCantRemove(t *testing.T) {
	for _, content := range []string{
		"local sesh = require(\"sesh\")\nsesh.setup()\n",
		"require(\"sesh\").setup({\n",
		"require(\"sesh\").setup()\nrequire(\"sesh\").setup()\n",
	} {
		_, _, err := withoutSetup(content)
		assert.Error(t, err, content)
	}
}

type fakeRex struct {
	calls   []string
	checkOK bool
}

func (f *fakeRex) run(name string, args ...string) ([]byte, error) {
	call := strings.Join(append([]string{name}, args...), " ")
	f.calls = append(f.calls, call)
	if strings.HasPrefix(call, "rex config check") && !f.checkOK {
		return []byte("error init.lua:1: boom"), errors.New("exit 1")
	}
	return nil, nil
}

func newInstaller(t *testing.T, config string, in string, yes bool) (*PluginInstaller, *fakeRex, *bytes.Buffer) {
	t.Helper()
	fake := &fakeRex{checkOK: true}
	out := &bytes.Buffer{}
	return &PluginInstaller{Config: config, Yes: yes, In: strings.NewReader(in), Out: out, Run: fake.run}, fake, out
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(data)
}

func TestInstallAndUninstall(t *testing.T) {
	dir := t.TempDir()
	config := filepath.Join(dir, "rex", "init.lua")
	require.NoError(t, os.MkdirAll(filepath.Dir(config), 0o755))
	require.NoError(t, os.WriteFile(config, []byte("rex.bind(\"cmd+d\", \"pane.split\")\n"), 0o644))
	loader := filepath.Join(dir, "rex", "sesh.lua")

	p, fake, out := newInstaller(t, config, "y\n", false)
	require.NoError(t, p.Install())
	assert.Equal(t, "rex.bind(\"cmd+d\", \"pane.split\")\n\n"+pluginSetup, read(t, config))
	assert.Equal(t, PluginLoader, read(t, loader))
	assert.Equal(t, "rex.bind(\"cmd+d\", \"pane.split\")\n", read(t, config+".bak"))
	assert.NoFileExists(t, loader+".bak")
	assert.Contains(t, out.String(), "+ require(\"sesh\").setup({\n+ \tkeys = {")
	assert.Equal(t, []string{"rex config check " + config, "pkill -f " + cacheTag, "rex config reload"}, fake.calls)

	custom := strings.Replace(read(t, config), "cmd+9", "cmd+0", 1)
	require.NoError(t, os.WriteFile(config, []byte(custom), 0o644))
	p, fake, out = newInstaller(t, config, "", false)
	require.NoError(t, p.Install())
	assert.Equal(t, custom, read(t, config))
	assert.Contains(t, out.String(), "Nothing to change")
	assert.Empty(t, fake.calls)

	p, _, _ = newInstaller(t, config, "", true)
	require.NoError(t, p.Uninstall())
	assert.Equal(t, "rex.bind(\"cmd+d\", \"pane.split\")\n", read(t, config))
	assert.NoFileExists(t, loader)
}

func TestInstallCreatesMissingConfig(t *testing.T) {
	config := filepath.Join(t.TempDir(), "rex", "init.lua")
	p, _, _ := newInstaller(t, config, "", true)
	require.NoError(t, p.Install())
	assert.Equal(t, pluginSetup, read(t, config))
	assert.NoFileExists(t, config+".bak")
}

func TestInstallDeclinedChangesNothing(t *testing.T) {
	config := filepath.Join(t.TempDir(), "init.lua")
	p, fake, _ := newInstaller(t, config, "n\n", false)
	assert.Error(t, p.Install())
	assert.NoFileExists(t, config)
	assert.Empty(t, fake.calls)
}

func TestInstallRestoresWhenCheckFails(t *testing.T) {
	dir := t.TempDir()
	config := filepath.Join(dir, "init.lua")
	require.NoError(t, os.WriteFile(config, []byte("a()\n"), 0o644))
	p, fake, _ := newInstaller(t, config, "", true)
	fake.checkOK = false
	err := p.Install()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "boom")
	assert.Equal(t, "a()\n", read(t, config))
	assert.NoFileExists(t, filepath.Join(dir, "sesh.lua"))
	assert.Equal(t, []string{"rex config check " + config}, fake.calls)
}

func TestInstallBacksUpForeignLoaderAndUninstallKeepsIt(t *testing.T) {
	dir := t.TempDir()
	config := filepath.Join(dir, "init.lua")
	loader := filepath.Join(dir, "sesh.lua")
	require.NoError(t, os.WriteFile(loader, []byte("return {}\n"), 0o644))

	p, _, _ := newInstaller(t, config, "", true)
	require.NoError(t, p.Install())
	assert.Equal(t, "return {}\n", read(t, loader+".bak"))

	require.NoError(t, os.WriteFile(loader, []byte("return {}\n"), 0o644))
	p, _, _ = newInstaller(t, config, "", true)
	require.NoError(t, p.Uninstall())
	assert.FileExists(t, loader)
}

func TestInstallWritesThroughSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need extra privileges on Windows")
	}
	dir := t.TempDir()
	real := filepath.Join(dir, "dotfiles", "init.lua")
	require.NoError(t, os.MkdirAll(filepath.Dir(real), 0o755))
	require.NoError(t, os.WriteFile(real, []byte("a()\n"), 0o644))
	config := filepath.Join(dir, "init.lua")
	require.NoError(t, os.Symlink(real, config))

	p, _, _ := newInstaller(t, config, "", true)
	require.NoError(t, p.Install())
	info, err := os.Lstat(config)
	require.NoError(t, err)
	assert.Equal(t, os.ModeSymlink, info.Mode()&os.ModeSymlink)
	assert.Contains(t, read(t, real), pluginSetup)
}

func TestConfigPath(t *testing.T) {
	home := t.TempDir()
	env := map[string]string{}
	getenv := func(k string) string { return env[k] }
	assert.Equal(t, filepath.Join(home, ".config", "rex", "init.lua"), ConfigPath(getenv, home))
	env["XDG_CONFIG_HOME"] = filepath.Join(home, "xdg")
	assert.Equal(t, filepath.Join(home, "xdg", "rex", "init.lua"), ConfigPath(getenv, home))
	env["REX_CONFIG"] = "custom.lua"
	assert.Equal(t, "custom.lua", ConfigPath(getenv, home))
}

func TestUninstallWithoutPluginChangesNothing(t *testing.T) {
	dir := t.TempDir()
	config := filepath.Join(dir, "init.lua")
	require.NoError(t, os.WriteFile(config, []byte("rex.bind(\"cmd+d\", \"pane.split\")\n"), 0o644))
	p, fake, out := newInstaller(t, config, "", true)
	require.NoError(t, p.Uninstall())
	assert.Contains(t, out.String(), "Nothing to change")
	assert.NoFileExists(t, filepath.Join(dir, "sesh.lua"))
	assert.Empty(t, fake.calls)
}
