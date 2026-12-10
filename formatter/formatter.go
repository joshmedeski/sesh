package formatter

import (
	"fmt"
	"strings"

	"github.com/joshmedeski/sesh/v2/ansi"
	"github.com/joshmedeski/sesh/v2/icon"
	"github.com/joshmedeski/sesh/v2/model"
)

// Options controls how sessions are rendered for display.
type Options struct {
	Template          *string
	Icons             bool
	NoColor           bool
	IconExcludes      []string
	ActiveWindowNames map[string]string
}

// Formatter renders sessions without coupling callers to icon or ANSI details.
type Formatter interface {
	Format(sessions model.SeshSessions, opts Options) (model.SeshSessions, error)
	UsesActiveWindowName(format string) bool
}

type RealFormatter struct {
	icon icon.Icon
}

func NewFormatter(icon icon.Icon) Formatter {
	return &RealFormatter{icon: icon}
}

func renderColors(format string, noColor bool) (string, error) {
	const prefix = "{fg:"

	var out strings.Builder
	for {
		start := strings.Index(format, prefix)
		if start == -1 {
			out.WriteString(format)
			break
		}

		out.WriteString(format[:start])
		format = format[start:]

		end := strings.IndexByte(format, '}')
		if end == -1 {
			return "", fmt.Errorf("unterminated foreground color token in format")
		}

		token := format[:end+1]
		color := strings.TrimSpace(token[len(prefix) : len(token)-1])
		code, ok := ansi.ColorCode(color)
		if !ok || code == 0 {
			return "", fmt.Errorf("unsupported format color %q (use black, red, green, yellow, blue, magenta, cyan, white, or a bright-* variant)", color)
		}

		if !noColor {
			fmt.Fprintf(&out, "\033[%dm", code)
		}
		format = format[end+1:]
	}

	result := out.String()
	if noColor {
		return strings.ReplaceAll(result, "{/fg}", ""), nil
	}
	return strings.ReplaceAll(result, "{/fg}", "\033[39m"), nil
}

func sourceIconExcluded(excluded []string, source model.Src) bool {
	for _, candidate := range excluded {
		if strings.EqualFold(model.CanonicalSource(strings.TrimSpace(candidate)), string(source)) {
			return true
		}
	}
	return false
}

func (f *RealFormatter) UsesActiveWindowName(format string) bool {
	return strings.Contains(format, "{active_window_name}") || strings.Contains(format, "{active_window_name_prefix}")
}

func (f *RealFormatter) Format(sessions model.SeshSessions, opts Options) (model.SeshSessions, error) {
	format := ""
	if opts.Template != nil {
		var err error
		format, err = renderColors(*opts.Template, opts.NoColor)
		if err != nil {
			return model.SeshSessions{}, err
		}
	}

	directory := make(model.SeshSessionMap, len(sessions.Directory))
	for key, session := range sessions.Directory {
		directory[key] = session
	}

	for _, key := range sessions.OrderedIndex {
		session, ok := directory[key]
		if !ok {
			continue
		}

		displayName := session.Name
		if opts.Icons && !sourceIconExcluded(opts.IconExcludes, session.Src) {
			if opts.NoColor {
				displayName = f.icon.AddIconNoColor(session)
			} else {
				displayName = f.icon.AddIcon(session)
			}
		}

		if opts.Template != nil {
			activeWindowName := ""
			if session.Src == model.SrcRunning {
				activeWindowName = opts.ActiveWindowNames[session.Name]
			}

			activeWindowNamePrefix := ""
			if activeWindowName != "" {
				activeWindowNamePrefix = activeWindowName + " "
			}

			displayName = strings.NewReplacer(
				"{name}", displayName,
				"{session}", session.Name,
				"{source}", string(model.LegacySource(session.Src)),
				"{path}", session.Path,
				"{active_window_name}", activeWindowName,
				"{active_window_name_prefix}", activeWindowNamePrefix,
			).Replace(format)
		}

		session.Name = displayName
		directory[key] = session
	}

	sessions.Directory = directory
	return sessions, nil
}
