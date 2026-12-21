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
	blockStart  = "-- >>> sesh >>>"
	blockEnd    = "-- <<< sesh <<<"
	pluginBlock = blockStart + "\nrequire(\"sesh\").setup()\n" + blockEnd + "\n"
	loaderMark  = `{ bin, "rex", "lua" }`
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
	isInit  bool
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
	return f.remove && f.existed || !f.remove && (!f.existed || f.new != f.old)
}

func (p PluginInstaller) files() (initFile, loader *pluginFile, err error) {
	if initFile, err = readPluginFile(p.Config); err != nil {
		return nil, nil, err
	}
	initFile.isInit = true
	loader, err = readPluginFile(filepath.Join(filepath.Dir(p.Config), "sesh.lua"))
	return initFile, loader, err
}

func (p PluginInstaller) Install() error {
	initFile, loader, err := p.files()
	if err != nil {
		return err
	}
	if !strings.Contains(initFile.old, blockStart) {
		initFile.new = withBlock(initFile.old)
	}
	loader.new = PluginLoader
	return p.apply("Install the sesh Rex plugin?", initFile, loader)
}

func (p PluginInstaller) Uninstall() error {
	initFile, loader, err := p.files()
	if err != nil {
		return err
	}
	if initFile.new, err = withoutBlock(initFile.old); err != nil {
		return fmt.Errorf("%s: %w", initFile.path, err)
	}
	loader.remove = strings.Contains(loader.old, loaderMark)
	return p.apply("Uninstall the sesh Rex plugin?", initFile, loader)
}

func withBlock(content string) string {
	switch {
	case content == "":
		return pluginBlock
	case strings.HasSuffix(content, "\n\n"):
		return content + pluginBlock
	case strings.HasSuffix(content, "\n"):
		return content + "\n" + pluginBlock
	default:
		return content + "\n\n" + pluginBlock
	}
}

func withoutBlock(content string) (string, error) {
	start := strings.Index(content, blockStart)
	if start < 0 {
		return content, nil
	}
	end := strings.Index(content[start:], blockEnd)
	if end < 0 {
		return "", fmt.Errorf("found %q without %q", blockStart, blockEnd)
	}
	end += start + len(blockEnd)
	if end < len(content) && content[end] == '\n' {
		end++
	}
	before := strings.TrimRight(content[:start], "\n")
	after := content[end:]
	if before == "" {
		return strings.TrimLeft(after, "\n"), nil
	}
	if after == "" {
		return before + "\n", nil
	}
	return before + "\n\n" + strings.TrimLeft(after, "\n"), nil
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
		if f.isInit {
			printBlockChange(p.Out, f)
		}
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

func printBlockChange(w io.Writer, f *pluginFile) {
	sign, block := "+ ", f.new
	if !strings.Contains(f.new, blockStart) {
		sign, block = "- ", f.old
	}
	start := strings.Index(block, blockStart)
	end := strings.Index(block, blockEnd)
	if start < 0 || end < start {
		return
	}
	for line := range strings.SplitSeq(block[start:end+len(blockEnd)], "\n") {
		_, _ = fmt.Fprintln(w, sign+line)
	}
}

func (p PluginInstaller) confirm(question string) bool {
	_, _ = fmt.Fprintf(p.Out, "%s [y/N] ", question)
	answer, _ := bufio.NewReader(p.In).ReadString('\n')
	answer = strings.ToLower(strings.TrimSpace(answer))
	return answer == "y" || answer == "yes"
}

func (f *pluginFile) backup() bool {
	return f.existed && (f.isInit || !strings.Contains(f.old, loaderMark))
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
