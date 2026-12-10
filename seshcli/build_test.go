package seshcli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/oswrap"
)

func TestBuildCommand(t *testing.T) {
	tests := []struct {
		name   string
		files  []string
		config model.Config
		want   string
		found  bool
	}{
		{name: "nothing to build", found: false},
		{name: "build script", files: []string{".b", "justfile"}, want: "./.b", found: true},
		{name: "justfile", files: []string{"justfile", "Makefile"}, want: "just build", found: true},
		{name: "makefile", files: []string{"Makefile", "package.json"}, want: "make build", found: true},
		{name: "npm by default", files: []string{"package.json"}, want: "npm run build", found: true},
		{name: "pnpm", files: []string{"package.json", "pnpm-lock.yaml"}, want: "pnpm run build", found: true},
		{name: "yarn", files: []string{"package.json", "yarn.lock"}, want: "yarn run build", found: true},
		{name: "bun", files: []string{"package.json", "bun.lockb"}, want: "bun run build", found: true},
		{name: "lockfile without package.json", files: []string{"pnpm-lock.yaml"}, found: false},
		{
			name:   "configured build wins",
			files:  []string{"justfile"},
			config: model.Config{SessionConfigs: []model.SessionConfig{{Name: "proj", Build: "go build ./..."}}},
			want:   "go build ./...",
			found:  true,
		},
		{
			name:   "config for another session is ignored",
			files:  []string{"justfile"},
			config: model.Config{SessionConfigs: []model.SessionConfig{{Name: "other", Build: "go build ./..."}}},
			want:   "just build",
			found:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, f := range tt.files {
				require.NoError(t, os.WriteFile(filepath.Join(dir, f), nil, 0o644))
			}

			got, found := buildCommand(tt.config, oswrap.NewOs(), model.SeshSession{Name: "proj", Path: dir})

			assert.Equal(t, tt.found, found)
			assert.Equal(t, tt.want, got)
		})
	}
}
