package previewer

import (
	"testing"

	"github.com/joshmedeski/sesh/v2/lister"
	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/shell"
	"github.com/stretchr/testify/assert"
)

func TestSourceStrategy(t *testing.T) {
	sources := []model.SourceConfig{
		{Name: "ssh", ListCommand: "list", PreviewCommand: "ssh -G {}"},
		{Name: "k8s", ListCommand: "list"},
	}

	t.Run("runs the source's preview_command with the session name", func(t *testing.T) {
		l := new(lister.MockLister)
		sh := new(shell.MockShell)
		l.On("FindSourceSession", "prod").Return(model.SeshSession{Src: "ssh", Name: "prod"}, true)
		sh.On("ShellCmd", "ssh -G {}", map[string]string{"{}": "prod"}).Return("user deploy", nil)

		out, err := NewSourceStrategy(l, sh, sources).Execute("prod")

		assert.NoError(t, err)
		assert.Equal(t, "user deploy", out)
		sh.AssertExpectations(t)
	})

	t.Run("previews nothing for a source without preview_command", func(t *testing.T) {
		l := new(lister.MockLister)
		sh := new(shell.MockShell)
		l.On("FindSourceSession", "prod-cluster").Return(model.SeshSession{Src: "k8s", Name: "prod-cluster"}, true)

		out, err := NewSourceStrategy(l, sh, sources).Execute("prod-cluster")

		assert.NoError(t, err)
		assert.Empty(t, out)
		sh.AssertNotCalled(t, "ShellCmd")
	})

	t.Run("skips listing sources when none has a preview_command", func(t *testing.T) {
		l := new(lister.MockLister)

		out, err := NewSourceStrategy(l, new(shell.MockShell), sources[1:]).Execute("prod")

		assert.NoError(t, err)
		assert.Empty(t, out)
		l.AssertNotCalled(t, "FindSourceSession")
	})
}
