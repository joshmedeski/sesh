package seshcli

import (
	"bytes"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConnectStillAcceptsDeprecatedTmuxinatorFlag(t *testing.T) {
	cmd := NewConnectCommand(nil)
	stderr := &bytes.Buffer{}
	cmd.SetErr(stderr)
	cmd.Flags().SetOutput(stderr)

	require.NoError(t, cmd.Flags().Parse([]string{"-T"}))
	assert.True(t, cmd.Flags().Lookup("tmuxinator").Hidden)
	assert.Contains(t, stderr.String(), "deprecated")
}

func TestListAndPickerSourceFlags(t *testing.T) {
	for _, cmd := range []*cobra.Command{NewListCommand(nil), NewPickerCommand(nil)} {
		t.Run(cmd.Name(), func(t *testing.T) {
			require.NoError(t, cmd.Flags().Parse([]string{"--source", "devbox", "--source", "mono,ssh", "-T"}))
			assert.Equal(t, []string{"devbox", "mono", "ssh", "tmuxinator"}, sourcesFlag(cmd))
			assert.True(t, cmd.Flags().Lookup("tmuxinator").Hidden)
		})
	}
}
