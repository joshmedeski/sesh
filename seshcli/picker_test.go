package seshcli

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestShowIconsFlag(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		configured bool
		want       bool
	}{
		{"config off without the flag", nil, false, false},
		{"config on without the flag", nil, true, true},
		{"short flag turns icons on", []string{"-i"}, false, true},
		{"long flag turns icons on", []string{"--icons"}, false, true},
		{"false overrides config on", []string{"--icons=false"}, true, false},
		{"false keeps icons off", []string{"--icons=false"}, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := NewPickerCommand(nil)
			require.NoError(t, cmd.Flags().Parse(tt.args))
			assert.Equal(t, tt.want, showIconsFlag(cmd, tt.configured))
		})
	}
}

func TestSeparatorAwareFlag(t *testing.T) {
	on, off := true, false
	tests := []struct {
		name string
		args []string
		want *bool
	}{
		{"defers to config without the flag", nil, nil},
		{"short flag turns it on", []string{"-s"}, &on},
		{"long flag turns it on", []string{"--separator-aware"}, &on},
		{"false turns it off", []string{"--separator-aware=false"}, &off},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := NewPickerCommand(nil)
			require.NoError(t, cmd.Flags().Parse(tt.args))
			assert.Equal(t, tt.want, separatorAwareFlag(cmd))
		})
	}
}

func TestPreviewFlag(t *testing.T) {
	on, off := true, false
	tests := []struct {
		name string
		args []string
		want *bool
	}{
		{"defers to config without a flag", nil, nil},
		{"preview turns it on", []string{"--preview"}, &on},
		{"preview=false turns it off", []string{"--preview=false"}, &off},
		{"no-preview turns it off", []string{"--no-preview"}, &off},
		{"no-preview wins over preview", []string{"--no-preview", "--preview"}, &off},
		{"no-preview=false defers to config", []string{"--no-preview=false"}, nil},
		{"no-preview=false leaves preview on", []string{"--preview", "--no-preview=false"}, &on},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := NewPickerCommand(nil)
			require.NoError(t, cmd.Flags().Parse(tt.args))
			assert.Equal(t, tt.want, previewFlag(cmd))
		})
	}
}
