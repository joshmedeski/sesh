package rex

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPluginPickerItems(t *testing.T) {
	luajit, err := exec.LookPath("luajit")
	if err != nil {
		t.Skip("luajit not installed")
	}
	plugin := filepath.Join(t.TempDir(), "plugin.lua")
	require.NoError(t, os.WriteFile(plugin, []byte(PluginLua("sesh", "")), 0o644))
	out, err := exec.Command(luajit, filepath.Join("testdata", "items.lua"), plugin).CombinedOutput()
	require.NoError(t, err, string(out))
}
