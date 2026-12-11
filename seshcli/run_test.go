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

func TestRunCommand(t *testing.T) {
	configured := model.Config{SessionConfigs: []model.SessionConfig{
		{Name: "proj", Run: map[string]string{"build": "go build ./..."}},
		{Name: "other", Run: map[string]string{"dev": "air"}},
	}}
	pkg := filepath.Join("packages", "web")

	tests := []struct {
		name    string
		script  string
		args    []string
		files   []string
		session string
		config  model.Config
		want    string
		found   bool
	}{
		{name: "nothing to run", script: "build", found: false},
		{name: "justfile", script: "dev", files: []string{"justfile", "Makefile"}, want: "just 'dev'", found: true},
		{name: "makefile", script: "build", files: []string{"Makefile", "package.json"}, want: "make 'build'", found: true},
		{name: "npm by default", script: "build", files: []string{"package.json"}, want: "npm run 'build'", found: true},
		{name: "pnpm", script: "dev", files: []string{"package.json", "pnpm-lock.yaml"}, want: "pnpm run 'dev'", found: true},
		{name: "yarn", script: "build", files: []string{"package.json", "yarn.lock"}, want: "yarn run 'build'", found: true},
		{name: "bun", script: "build", files: []string{"package.json", "bun.lockb"}, want: "bun run 'build'", found: true},
		{name: "lockfile without package.json", script: "build", files: []string{"pnpm-lock.yaml"}, found: false},
		{
			name:    "monorepo lockfile in a parent folder",
			script:  "dev",
			files:   []string{"pnpm-lock.yaml", filepath.Join(pkg, "package.json")},
			session: pkg,
			want:    "pnpm run 'dev'",
			found:   true,
		},
		{
			name:    "nearest lockfile wins",
			script:  "dev",
			files:   []string{"pnpm-lock.yaml", filepath.Join(pkg, "package.json"), filepath.Join(pkg, "package-lock.json")},
			session: pkg,
			want:    "npm run 'dev'",
			found:   true,
		},
		{name: "args after -- for package managers", script: "dev", args: []string{"--port", "3000"}, files: []string{"package.json", "pnpm-lock.yaml"}, want: "pnpm run 'dev' -- '--port' '3000'", found: true},
		{name: "args as-is for just", script: "test", args: []string{"./lister/..."}, files: []string{"justfile"}, want: "just 'test' './lister/...'", found: true},
		{name: "configured script wins", script: "build", files: []string{"justfile"}, config: configured, want: "go build ./...", found: true},
		{name: "args appended to configured script", script: "build", args: []string{"-v"}, config: configured, want: "go build ./... '-v'", found: true},
		{name: "unconfigured script is detected", script: "test", files: []string{"justfile"}, config: configured, want: "just 'test'", found: true},
		{name: "another session's script is ignored", script: "dev", files: []string{"justfile"}, config: configured, want: "just 'dev'", found: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, f := range tt.files {
				require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, f)), 0o755))
				require.NoError(t, os.WriteFile(filepath.Join(dir, f), nil, 0o644))
			}
			session := model.SeshSession{Name: "proj", Path: filepath.Join(dir, tt.session)}

			got, found := runCommand(tt.config, oswrap.NewOs(), session, tt.script, tt.args)

			assert.Equal(t, tt.found, found)
			assert.Equal(t, tt.want, got)
		})
	}
}
