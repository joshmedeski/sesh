package icon

import (
	"errors"
	"fmt"
	"strings"

	"github.com/joshmedeski/sesh/v2/ansi"
	"github.com/joshmedeski/sesh/v2/model"
)

type Icon interface {
	AddIcon(session model.SeshSession) string
	AddIconNoColor(session model.SeshSession) string
	RemoveIcon(name string) string
}

type RealIcon struct {
	glyphs Glyphs
}

func NewIcon(config model.Config, mux string) Icon {
	glyphs, _ := SourceGlyphs(config.Icons, config.SourceConfigs)
	return &RealIcon{glyphs: glyphs.ForMux(mux)}
}

// Glyph holds the icon character and ANSI color code for a session source.
type Glyph struct {
	Icon      string
	ColorCode int
}

// Glyphs maps session source names to their icon and color.
type Glyphs map[string]Glyph

var defaultGlyphs = Glyphs{
	"tmux":                  {Icon: "", ColorCode: ansi.Blue},
	"herdr":                 {Icon: "󰳆", ColorCode: ansi.Blue},
	"herdr-app":             {Icon: "󰳆", ColorCode: ansi.Blue},
	"rex":                   {Icon: "󰘳", ColorCode: ansi.Magenta},
	string(model.SrcConfig): {Icon: "", ColorCode: ansi.BrightBlack},
	string(model.SrcZoxide): {Icon: "", ColorCode: ansi.Cyan},
	"tmuxinator":            {Icon: "", ColorCode: ansi.Yellow},
	string(model.SrcPane):   {Icon: "", ColorCode: ansi.Green},
}

var defaultSourceGlyph = Glyph{Icon: "", ColorCode: ansi.White}

// SourceGlyphs is the glyph of every built-in source and of each configured
// source, with the [icons] overrides applied.
func SourceGlyphs(icons map[string]model.SourceIcon, sources []model.SourceConfig) (Glyphs, error) {
	glyphs := make(Glyphs, len(defaultGlyphs)+len(sources))
	for src, g := range defaultGlyphs {
		glyphs[src] = g
	}
	for _, src := range sources {
		if _, ok := glyphs[src.Name]; !ok {
			glyphs[src.Name] = defaultSourceGlyph
		}
	}

	var errs []error
	for src, override := range icons {
		if _, ok := glyphs[src]; !ok {
			src = model.CanonicalSource(src)
		}
		g, ok := glyphs[src]
		if !ok {
			errs = append(errs, fmt.Errorf("icons: unknown source %q (use tmux, herdr, herdr-app, rex, config, zoxide, tmuxinator, pane, or a [[source]] name)", src))
			continue
		}
		if override.Color != "" {
			code, ok := ansi.ColorCode(override.Color)
			if !ok {
				errs = append(errs, fmt.Errorf("icons.%s.color: unknown color %q (use black, red, green, yellow, blue, magenta, cyan, white, or a bright-* variant)", src, override.Color))
				continue
			}
			g.ColorCode = code
		}
		if override.Icon != "" {
			g.Icon = override.Icon
		}
		glyphs[src] = g
	}
	return glyphs, errors.Join(errs...)
}

func ansiString(code int, s string) string {
	return fmt.Sprintf("\033[%dm%s\033[39m", code, s)
}

func (glyphs Glyphs) ForMux(mux string) Glyphs {
	g, ok := glyphs[mux]
	if !ok {
		g = glyphs["tmux"]
	}
	out := make(Glyphs, len(glyphs))
	for src, glyph := range glyphs {
		out[src] = glyph
	}
	out[string(model.SrcRunning)] = g
	return out
}

func (i *RealIcon) glyph(s model.SeshSession) (Glyph, bool) {
	g, ok := i.glyphs[string(s.Src)]
	return g, ok
}

func (i *RealIcon) AddIcon(s model.SeshSession) string {
	if g, ok := i.glyph(s); ok {
		return fmt.Sprintf("%s %s", ansiString(g.ColorCode, g.Icon), s.Name)
	}
	return s.Name
}

func (i *RealIcon) AddIconNoColor(s model.SeshSession) string {
	if g, ok := i.glyph(s); ok {
		return fmt.Sprintf("%s %s", g.Icon, s.Name)
	}
	return s.Name
}

func (i *RealIcon) RemoveIcon(name string) string {
	for _, g := range i.glyphs {
		if rest, ok := strings.CutPrefix(name, g.Icon+" "); ok {
			return rest
		}
	}
	return name
}
