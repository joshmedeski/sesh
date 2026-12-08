package seshcli

import (
	"bytes"
	"testing"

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
