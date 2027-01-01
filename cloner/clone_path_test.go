package cloner

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/joshmedeski/sesh/v2/model"
)

func TestGetPathAbsoluteDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "checkout")

	for name, cmdDir := range map[string]string{"working directory": "", "with cmdDir": t.TempDir()} {
		t.Run(name, func(t *testing.T) {
			opts := model.GitCloneOptions{Repo: "https://example.com/owner/repo.git", CmdDir: cmdDir, Dir: dir}
			assert.Equal(t, dir, getPath(opts))
		})
	}
}
