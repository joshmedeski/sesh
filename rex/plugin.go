package rex

import (
	"bufio"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	stdos "os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

//go:embed plugin.lua
var pluginModule string

//go:embed cache.lua
var cacheScript string

//go:embed lua/sesh/init.lua
var PluginLoader string

const (
	cacheTag    = "sesh_cache=1"
	requireSesh = `require("sesh")`
	setupCall   = requireSesh + `.setup(`
	loaderMark  = `{ bin, "rex", "lua" }`
	pluginSetup = `require("sesh").setup({
	keys = {
		picker = "cmd+k",
		worktree_picker = "cmd+shift+k",
		url = "cmd+o",
		last = "cmd+l",
		root = "cmd+9",
		scripts = "cmd+r",
		browse = "cmd+i",
	},
})
`
)

func PluginLua(seshBin, path string) string {
	header := "local SESH_BIN = " + luaQuote(seshBin) + "\nlocal PATH = " + luaQuote(path) + "\n"
	return header +
		"local CACHE_TAG = " + luaQuote(cacheTag) + "\n" +
		"local CACHE_SCRIPT = " + luaQuote(header+cacheScript) + "\n" +
		pluginModule
}

func PluginPath(seshBin, home, current string) string {
	dirs := []string{
		filepath.Dir(seshBin),
		"/opt/homebrew/bin",
		"/usr/local/bin",
		filepath.Join(home, ".local", "bin"),
		filepath.Join(home, "go", "bin"),
		filepath.Join(home, ".nix-profile", "bin"),
		"/run/current-system/sw/bin",
		filepath.Join(home, ".local", "share", "mise", "shims"),
		filepath.Join(home, "Library", "Application Support", "com.superlogical.rex", "RexServer", "Versions", "Current", "Rex Server.app", "Contents", "MacOS"),
	}
	if rex, err := exec.LookPath(bin); err == nil {
		dirs = append(dirs, filepath.Dir(rex))
	}
	dirs = append(dirs, filepath.SplitList(current)...)
	var out []string
	for _, d := range dirs {
		if d != "" && !slices.Contains(out, d) {
			out = append(out, d)
		}
	}
	return strings.Join(out, string(filepath.ListSeparator))
}

func luaQuote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '"' || c == '\\':
			b.WriteByte('\\')
			b.WriteByte(c)
		case c == '\n':
			b.WriteString(`\n`)
		case c < 0x20 || c == 0x7f:
			fmt.Fprintf(&b, `\%03d`, c)
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}

func ConfigPath(getenv func(string) string, home string) string {
	if p := getenv("REX_CONFIG"); p != "" {
		return p
	}
	dir := getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "rex", "init.lua")
}

type PluginInstaller struct {
	Config string
	Yes    bool
	In     io.Reader
	Out    io.Writer
	Run    func(name string, args ...string) ([]byte, error)
}

type pluginFile struct {
	path    string
	old     string
	existed bool
	new     string
	remove  bool
	diff    string
}

func readPluginFile(path string) (*pluginFile, error) {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	data, err := stdos.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return &pluginFile{path: path}, nil
	}
	if err != nil {
		return nil, err
	}
	s := string(data)
	return &pluginFile{path: path, old: s, existed: true, new: s}, nil
}

func (f *pluginFile) changed() bool {
	return f.remove && f.existed || !f.remove && f.new != f.old
}

func (p PluginInstaller) files() (initFile, loader *pluginFile, err error) {
	if initFile, err = readPluginFile(p.Config); err != nil {
		return nil, nil, err
	}
	loader, err = readPluginFile(filepath.Join(filepath.Dir(p.Config), "sesh.lua"))
	return initFile, loader, err
}

func (p PluginInstaller) Install() error {
	initFile, loader, err := p.files()
	if err != nil {
		return err
	}
	if !strings.Contains(initFile.old, requireSesh) {
		initFile.new = withSetup(initFile.old)
		initFile.diff = signed("+ ", pluginSetup)
	}
	loader.new = PluginLoader
	return p.apply("Install the sesh Rex plugin?", initFile, loader)
}

func (p PluginInstaller) Uninstall() error {
	initFile, loader, err := p.files()
	if err != nil {
		return err
	}
	var removed string
	if initFile.new, removed, err = withoutSetup(initFile.old); err != nil {
		return fmt.Errorf("%s: %w", initFile.path, err)
	}
	initFile.diff = signed("- ", removed)
	loader.remove = strings.Contains(loader.old, loaderMark)
	return p.apply("Uninstall the sesh Rex plugin?", initFile, loader)
}

func withSetup(content string) string {
	switch {
	case content == "":
		return pluginSetup
	case strings.HasSuffix(content, "\n\n"):
		return content + pluginSetup
	case strings.HasSuffix(content, "\n"):
		return content + "\n" + pluginSetup
	default:
		return content + "\n\n" + pluginSetup
	}
}

func withoutSetup(content string) (string, string, error) {
	start := strings.Index(content, setupCall)
	if start < 0 {
		if strings.Contains(content, requireSesh) {
			return "", "", fmt.Errorf("remove %s by hand, it isn't a %s...) call", requireSesh, setupCall)
		}
		return content, "", nil
	}
	end := closingParen(content, start+len(setupCall))
	if end < 0 {
		return "", "", fmt.Errorf("can't find the end of %s...)", setupCall)
	}
	if end < len(content) && content[end] == '\n' {
		end++
	}
	removed := content[start:end]
	before := strings.TrimRight(content[:start], "\n")
	after := strings.TrimLeft(content[end:], "\n")
	if strings.Contains(before+after, requireSesh) {
		return "", "", fmt.Errorf("found more than one %s, remove them by hand", requireSesh)
	}
	switch {
	case before == "":
		return after, removed, nil
	case after == "":
		return before + "\n", removed, nil
	default:
		return before + "\n\n" + after, removed, nil
	}
}

func closingParen(s string, i int) int {
	depth := 1
	for ; i < len(s); i++ {
		switch c := s[i]; {
		case c == '"' || c == '\'':
			for i++; i < len(s) && s[i] != c; i++ {
				if s[i] == '\\' {
					i++
				}
			}
		case c == '-' && strings.HasPrefix(s[i:], "--"):
			for i < len(s) && s[i] != '\n' {
				i++
			}
		case c == '(':
			depth++
		case c == ')':
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}
	return -1
}

func signed(sign, text string) string {
	var b strings.Builder
	for line := range strings.SplitSeq(strings.TrimSuffix(text, "\n"), "\n") {
		b.WriteString(sign + line + "\n")
	}
	return b.String()
}

func (p PluginInstaller) apply(question string, files ...*pluginFile) error {
	var pending []*pluginFile
	for _, f := range files {
		if f.changed() {
			pending = append(pending, f)
		}
	}
	if len(pending) == 0 {
		_, _ = fmt.Fprintln(p.Out, "Nothing to change.")
		return nil
	}
	for _, f := range pending {
		switch {
		case f.remove:
			_, _ = fmt.Fprintf(p.Out, "remove %s\n", f.path)
		case !f.existed:
			_, _ = fmt.Fprintf(p.Out, "create %s\n", f.path)
		case f.backup():
			_, _ = fmt.Fprintf(p.Out, "update %s (backup: %s.bak)\n", f.path, f.path)
		default:
			_, _ = fmt.Fprintf(p.Out, "update %s\n", f.path)
		}
		_, _ = fmt.Fprint(p.Out, f.diff)
	}
	if !p.Yes && !p.confirm(question) {
		return errors.New("cancelled, nothing changed (pass --yes to skip the question)")
	}

	for _, f := range pending {
		if err := f.write(); err != nil {
			restore(pending)
			return err
		}
	}
	if out, err := p.Run(bin, "config", "check", p.Config); err != nil {
		restore(pending)
		return fmt.Errorf("rex config check failed, so the previous files are back:\n%s", out)
	}
	_, _ = p.Run("pkill", "-f", cacheTag)
	if out, err := p.Run(bin, "config", "reload"); err != nil {
		return fmt.Errorf("files written, but rex config reload failed:\n%s", out)
	}
	_, _ = fmt.Fprintln(p.Out, "Reloaded Rex.")
	return nil
}

func (p PluginInstaller) confirm(question string) bool {
	_, _ = fmt.Fprintf(p.Out, "%s [y/N] ", question)
	answer, _ := bufio.NewReader(p.In).ReadString('\n')
	answer = strings.ToLower(strings.TrimSpace(answer))
	return answer == "y" || answer == "yes"
}

func (f *pluginFile) backup() bool {
	return f.existed && !strings.Contains(f.old, loaderMark)
}

func (f *pluginFile) write() error {
	if f.backup() {
		if err := stdos.WriteFile(f.path+".bak", []byte(f.old), 0o644); err != nil {
			return err
		}
	}
	if f.remove {
		return stdos.Remove(f.path)
	}
	if err := stdos.MkdirAll(filepath.Dir(f.path), 0o755); err != nil {
		return err
	}
	return stdos.WriteFile(f.path, []byte(f.new), 0o644)
}

func restore(files []*pluginFile) {
	for _, f := range files {
		if f.existed {
			_ = stdos.WriteFile(f.path, []byte(f.old), 0o644)
		} else {
			_ = stdos.Remove(f.path)
		}
	}
}
