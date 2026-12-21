package icon

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joshmedeski/sesh/v2/ansi"
	"github.com/joshmedeski/sesh/v2/model"
)

func TestSource(t *testing.T) {
	glyphs, err := SourceGlyphs(nil, nil)
	require.NoError(t, err)

	for _, src := range []string{"tmux", "config", "zoxide", "tmuxinator", "pane"} {
		icn, clr := glyphs.Source(src)
		assert.NotEmpty(t, strings.TrimSpace(icn), "icon for %s should not be empty", src)
		assert.NotEqual(t, "? ", icn, "icon for %s should not be fallback", src)
		assert.NotNil(t, clr, "color for %s should not be nil", src)
	}

	icn, clr := glyphs.Source("other")
	assert.Equal(t, "? ", icn)
	assert.NotNil(t, clr)
}

func TestSourceGlyphs_Overrides(t *testing.T) {
	glyphs, err := SourceGlyphs(map[string]model.SourceIcon{
		"tmux":   {Icon: "T", Color: "magenta"},
		"zoxide": {Icon: "📁"},
		"config": {Color: "Bright-Yellow"},
	}, nil)
	require.NoError(t, err)

	assert.Equal(t, Glyph{Icon: "T", ColorCode: ansi.Magenta}, glyphs["tmux"])
	assert.Equal(t, Glyph{Icon: "📁", ColorCode: ansi.Cyan}, glyphs["zoxide"])
	assert.Equal(t, Glyph{Icon: defaultGlyphs["config"].Icon, ColorCode: ansi.BrightYellow}, glyphs["config"])
	assert.Equal(t, defaultGlyphs["tmuxinator"], glyphs["tmuxinator"])

	icn, clr := glyphs.Source("tmux")
	assert.Equal(t, "T ", icn)
	assert.Equal(t, lipgloss.ANSIColor(5), clr)
}

func TestSourceGlyphs_DoesNotMutateDefaults(t *testing.T) {
	before := defaultGlyphs["tmux"]
	_, err := SourceGlyphs(map[string]model.SourceIcon{"tmux": {Icon: "T", Color: "red"}}, nil)
	require.NoError(t, err)
	assert.Equal(t, before, defaultGlyphs["tmux"])
}

func TestSourceGlyphs_Errors(t *testing.T) {
	_, err := SourceGlyphs(map[string]model.SourceIcon{"zoxdie": {Icon: "Z"}}, nil)
	assert.ErrorContains(t, err, `icons: unknown source "zoxdie"`)

	glyphs, err := SourceGlyphs(map[string]model.SourceIcon{"tmux": {Icon: "T", Color: "purple"}}, nil)
	assert.ErrorContains(t, err, `icons.tmux.color: unknown color "purple"`)
	assert.Equal(t, defaultGlyphs["tmux"], glyphs["tmux"])
}

func TestAddIcon_ConfiguredColor(t *testing.T) {
	ic := NewIcon(model.Config{Icons: map[string]model.SourceIcon{"tmux": {Icon: "T", Color: "red"}}}, "")
	session := model.SeshSession{Src: "running", Name: "dotfiles"}

	assert.Equal(t, "\033[31mT\033[39m dotfiles", ic.AddIcon(session))
	assert.Equal(t, "T dotfiles", ic.AddIconNoColor(session))
}

func TestRemoveIcon(t *testing.T) {
	ic := NewIcon(model.Config{Icons: map[string]model.SourceIcon{"zoxide": {Icon: "📁"}}}, "")

	assert.Equal(t, "dotfiles", ic.RemoveIcon("📁 dotfiles"))
	assert.Equal(t, "dotfiles", ic.RemoveIcon("\uebc8 dotfiles"))
	assert.Equal(t, "dotfiles", ic.RemoveIcon("dotfiles"))
}

func TestColumnWidth_SourceIcons(t *testing.T) {
	assert.Equal(t, 1, ColumnWidth(model.Config{}))
	assert.Equal(t, 2, ColumnWidth(model.Config{Icons: map[string]model.SourceIcon{"zoxide": {Icon: "📁"}}}))
}

func TestAddIconNoColor(t *testing.T) {
	live := model.SeshSession{Src: "running", Name: "sesh"}

	t.Run("tmux sessions get the tmux glyph", func(t *testing.T) {
		i := NewIcon(model.Config{}, "tmux")
		assert.Equal(t, defaultGlyphs["tmux"].Icon+" sesh", i.AddIconNoColor(live))
	})

	t.Run("live sessions on herdr get the herdr glyph", func(t *testing.T) {
		i := NewIcon(model.Config{}, "herdr")
		assert.Equal(t, defaultGlyphs["herdr"].Icon+" sesh", i.AddIconNoColor(live))
	})

	t.Run("other sources are unaffected by the backend", func(t *testing.T) {
		i := NewIcon(model.Config{}, "herdr")
		z := model.SeshSession{Src: "zoxide", Name: "dir"}
		assert.Equal(t, defaultGlyphs["zoxide"].Icon+" dir", i.AddIconNoColor(z))
	})

	t.Run("unknown source has no icon", func(t *testing.T) {
		i := NewIcon(model.Config{}, "tmux")
		assert.Equal(t, "x", i.AddIconNoColor(model.SeshSession{Src: "nope", Name: "x"}))
	})
}

func TestRemoveIcon_AllSources(t *testing.T) {
	i := NewIcon(model.Config{}, "herdr")
	for _, g := range defaultGlyphs {
		assert.Equal(t, "my session", i.RemoveIcon(g.Icon+" my session"))
	}
	assert.Equal(t, "plain", i.RemoveIcon("plain"))
}

func TestForMux(t *testing.T) {
	glyphs, err := SourceGlyphs(map[string]model.SourceIcon{"rex": {Icon: "🦖"}}, nil)
	assert.NoError(t, err)

	icn, _ := glyphs.ForMux("rex").Source("running")
	assert.Equal(t, "🦖 ", icn)
	assert.Equal(t, defaultGlyphs["tmux"], glyphs["tmux"])
	assert.Equal(t, defaultGlyphs["tmux"], glyphs.ForMux("tmux")["running"])
	assert.Equal(t, defaultGlyphs["tmux"], glyphs.ForMux("")["running"])
}

func TestSourceGlyphs_TmuxPaneAlias(t *testing.T) {
	glyphs, err := SourceGlyphs(map[string]model.SourceIcon{"tmux-pane": {Icon: "P"}}, nil)
	require.NoError(t, err)
	assert.Equal(t, "P", glyphs["pane"].Icon)
}

func TestSourceGlyphs_CustomSources(t *testing.T) {
	sources := []model.SourceConfig{{Name: "devbox"}, {Name: "mono"}, {Name: "tmuxinator"}}
	glyphs, err := SourceGlyphs(map[string]model.SourceIcon{"devbox": {Icon: "D", Color: "cyan"}}, sources)

	require.NoError(t, err)
	assert.Equal(t, Glyph{Icon: "D", ColorCode: ansi.Cyan}, glyphs["devbox"])
	assert.Equal(t, defaultSourceGlyph, glyphs["mono"])
	assert.Equal(t, defaultGlyphs["tmuxinator"], glyphs["tmuxinator"], "a user tmuxinator source keeps the built-in glyph")
}

func TestRemoveIcon_CustomSources(t *testing.T) {
	config := model.Config{
		SourceConfigs: []model.SourceConfig{{Name: "devbox"}, {Name: "mono"}},
		Icons:         map[string]model.SourceIcon{"devbox": {Icon: "D"}},
	}
	i := NewIcon(config, "tmux")

	assert.Equal(t, "D web", i.AddIconNoColor(model.SeshSession{Src: "devbox", Name: "web"}))
	assert.Equal(t, "web", i.RemoveIcon("D web"))
	assert.Equal(t, "api", i.RemoveIcon(defaultSourceGlyph.Icon+" api"))
}
