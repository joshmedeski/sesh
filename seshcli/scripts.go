package seshcli

import (
	"cmp"
	"encoding/json"
	"fmt"
	"log/slog"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/joshmedeski/sesh/v2/home"
	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/mux"
	"github.com/joshmedeski/sesh/v2/oswrap"
	"github.com/joshmedeski/sesh/v2/shell"
)

func scriptWithArgs(s model.Script, args []string) string {
	if len(args) == 0 {
		return s.Command
	}
	cmd := []string{s.Command}
	if s.Source == "package.json" {
		cmd = append(cmd, "--")
	}
	for _, arg := range args {
		cmd = append(cmd, shell.Quote(arg))
	}
	return strings.Join(cmd, " ")
}

func NewScriptsCommand(base *BaseDeps) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "scripts",
		Short: "List, pick, and run the current session's project scripts",
		Long: "Project scripts come from the session's `scripts` config, then justfile recipes,\n" +
			"Makefile targets, and package.json scripts, then the [scripts.defaults] config\n" +
			"available in every session. When two share a name, the first in that order wins.",
	}
	cmd.AddCommand(newScriptsRunCommand(base))
	cmd.AddCommand(newScriptsListCommand(base))
	cmd.AddCommand(newScriptsPickerCommand(base))
	return cmd
}

func runScript(deps *Deps, session model.SeshSession, script model.Script, command string, target string, keep bool) error {
	if target == model.ScriptForeground {
		return deps.Shell.ShellRun(session.Path, holdOutput(command, keep))
	}
	if target == model.ScriptSplit {
		if splitter, ok := deps.Mux.(mux.Splitter); ok {
			_, err := splitter.SplitPane(model.MuxPaneOpts{
				TargetWindow: session.Name,
				StartDir:     session.Path,
				Command:      holdOutput(command, keep),
			})
			return err
		}
	}
	_, err := deps.Connector.ConnectWindow(model.WindowConnectOpts{
		Name:    script.Name,
		New:     true,
		Session: session.Name,
		Path:    session.Path,
		Command: holdOutput(command, keep),
	})
	return err
}

func holdOutput(command string, keep bool) string {
	hold := `printf '\n[exit %d] press q or enter to close' "$s"
t=$(stty -g 2>/dev/null); stty -icanon -echo 2>/dev/null
while k=$(dd bs=1 count=1 2>/dev/null); do case $k in q|'') break ;; esac; done
stty "$t" 2>/dev/null`
	if !keep {
		hold = `[ "$s" -eq 0 ] || { ` + hold + `; }`
	}
	return "sh -c " + shell.Quote(command+"\ns=$?\n"+hold)
}

func addScriptTargetFlags(cmd *cobra.Command) *cobra.Command {
	cmd.Flags().BoolP("split", "s", false, "run the script in a split pane (the default unless [scripts] target says otherwise)")
	cmd.Flags().BoolP("window", "w", false, "run the script in a new window named after it")
	cmd.Flags().BoolP("keep", "k", false, "keep the split or window open after the script succeeds (it always stays open on failure)")
	cmd.MarkFlagsMutuallyExclusive("split", "window")
	return cmd
}

func scriptTarget(cmd *cobra.Command, config model.ScriptsConfig) (string, bool) {
	keep, _ := cmd.Flags().GetBool("keep")
	keep = keep || config.Keep
	if foreground, _ := cmd.Flags().GetBool("foreground"); foreground {
		return model.ScriptForeground, keep
	}
	if window, _ := cmd.Flags().GetBool("window"); window {
		return model.ScriptWindow, keep
	}
	if split, _ := cmd.Flags().GetBool("split"); split {
		return model.ScriptSplit, keep
	}
	return cmp.Or(config.Target, model.ScriptSplit), keep
}

func applyPickerAction(action, target string, keep bool) (string, bool) {
	if action == model.PickerSwap || action == model.PickerSwapKeep {
		target = map[string]string{model.ScriptSplit: model.ScriptWindow, model.ScriptWindow: model.ScriptSplit}[target]
	}
	if action == model.PickerKeep || action == model.PickerSwapKeep {
		keep = !keep
	}
	return target, keep
}

func newScriptsRunCommand(base *BaseDeps) *cobra.Command {
	cmd := addScriptTargetFlags(&cobra.Command{
		Use:   "run <script> [args...]",
		Short: "Run a project script, like build or dev, in the current session",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			deps, session, scripts, err := sessionScripts(cmd, base)
			if err != nil {
				return err
			}
			i := slices.IndexFunc(scripts, func(s model.Script) bool { return s.Name == args[0] })
			if i < 0 {
				return fmt.Errorf("no %q script found in %s", args[0], session.Path)
			}
			target, keep := scriptTarget(cmd, deps.Config.Scripts)
			return runScript(deps, session, scripts[i], scriptWithArgs(scripts[i], args[1:]), target, keep)
		},
	})
	cmd.Flags().BoolP("foreground", "f", false, "run the script in this terminal instead of a split or window")
	cmd.MarkFlagsMutuallyExclusive("foreground", "split")
	cmd.MarkFlagsMutuallyExclusive("foreground", "window")
	return cmd
}

func newScriptsListCommand(base *BaseDeps) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"l", "ls"},
		Short:   "List the current session's project scripts",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			_, _, scripts, err := sessionScripts(cmd, base)
			if err != nil {
				return err
			}
			if jsonOutput, _ := cmd.Flags().GetBool("json"); jsonOutput {
				out, err := json.Marshal(scripts)
				if err != nil {
					return err
				}
				fmt.Println(string(out))
				return nil
			}
			for _, s := range scripts {
				fmt.Println(s.Name)
			}
			return nil
		},
	}
	cmd.Flags().BoolP("json", "j", false, "output as json")
	return cmd
}

func newScriptsPickerCommand(base *BaseDeps) *cobra.Command {
	return addScriptTargetFlags(&cobra.Command{
		Use:     "picker",
		Aliases: []string{"pick", "pk"},
		Short:   "Pick a project script and run it in the current session",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			deps, session, scripts, err := sessionScripts(cmd, base)
			if err != nil {
				return err
			}
			if len(scripts) == 0 {
				return fmt.Errorf("no scripts found in %s", session.Path)
			}
			choice, err := deps.Picker.PickScript(scripts)
			if err != nil || choice.Name == "" {
				return err
			}
			i := slices.IndexFunc(scripts, func(s model.Script) bool { return s.Name == choice.Name })
			target, keep := scriptTarget(cmd, deps.Config.Scripts)
			target, keep = applyPickerAction(choice.Action, target, keep)
			return runScript(deps, session, scripts[i], scripts[i].Command, target, keep)
		},
	})
}

func sessionScripts(cmd *cobra.Command, base *BaseDeps) (*Deps, model.SeshSession, []model.Script, error) {
	deps, err := buildDeps(cmd, base)
	if err != nil {
		return nil, model.SeshSession{}, nil, err
	}
	session, exists := deps.Lister.GetAttachedMuxSession()
	if !exists {
		return nil, model.SeshSession{}, nil, fmt.Errorf("no attached session to find scripts in")
	}
	return deps, session, listScripts(deps.Config, deps.Os, deps.Home, deps.Shell, session), nil
}

func configuredScripts(config model.Config, h home.Home, session model.SeshSession) map[string]string {
	scripts := map[string]string{}
	for _, wt := range config.WorktreeConfigs {
		if repoPath, err := h.ExpandPath(wt.Path); err == nil && wt.Path != "" && (within(repoPath, session.Path) || within(wt.Root(repoPath), session.Path)) {
			maps.Copy(scripts, wt.Scripts)
			break
		}
	}
	maps.Copy(scripts, sessionConfigScripts(config, h, session))
	return scripts
}

func within(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func sessionConfigScripts(config model.Config, h home.Home, session model.SeshSession) map[string]string {
	if i := slices.IndexFunc(config.SessionConfigs, func(sc model.SessionConfig) bool { return sc.Name == session.Name }); i >= 0 {
		return config.SessionConfigs[i].Scripts
	}
	for _, sc := range config.SessionConfigs {
		if sc.Path == "" {
			continue
		}
		if path, err := h.ExpandPath(sc.Path); err == nil && filepath.Clean(path) == filepath.Clean(session.Path) {
			return sc.Scripts
		}
	}
	return nil
}

func listScripts(config model.Config, o oswrap.Os, h home.Home, sh shell.Shell, session model.SeshSession) []model.Script {
	var scripts []model.Script
	seen := map[string]bool{}
	for _, source := range [][]model.Script{
		scriptsFromConfig("config", configuredScripts(config, h, session)),
		justScripts(o, sh, session.Path),
		makeScripts(o, session.Path),
		packageScripts(o, session.Path),
		scriptsFromConfig("defaults", config.Scripts.Defaults),
	} {
		for _, s := range source {
			if !seen[s.Name] {
				seen[s.Name] = true
				scripts = append(scripts, s)
			}
		}
	}
	return scripts
}

func scriptsFromConfig(source string, commands map[string]string) []model.Script {
	var scripts []model.Script
	for _, name := range slices.Sorted(maps.Keys(commands)) {
		scripts = append(scripts, model.Script{Name: name, Source: source, Command: commands[name]})
	}
	return scripts
}

func firstFile(o oswrap.Os, dir string, names ...string) (string, bool) {
	for _, name := range names {
		path := filepath.Join(dir, name)
		if _, err := o.Stat(path); err == nil {
			return path, true
		}
	}
	return "", false
}

type justDump struct {
	Recipes map[string]struct {
		Namepath string `json:"namepath"`
		Doc      string `json:"doc"`
		Private  bool   `json:"private"`
	} `json:"recipes"`
	Modules map[string]justDump `json:"modules"`
}

func justScripts(o oswrap.Os, sh shell.Shell, dir string) []model.Script {
	if _, ok := firstFile(o, dir, "justfile", "Justfile", ".justfile"); !ok {
		return nil
	}
	out, err := sh.CmdInDir(dir, "just", "--dump", "--dump-format", "json")
	if err != nil {
		slog.Warn("couldn't list just recipes", "dir", dir, "error", err)
		return nil
	}
	var dump justDump
	if err := json.Unmarshal([]byte(out), &dump); err != nil {
		slog.Warn("couldn't parse just recipes", "dir", dir, "error", err)
		return nil
	}
	var scripts []model.Script
	var walk func(justDump)
	walk = func(d justDump) {
		for _, key := range slices.Sorted(maps.Keys(d.Recipes)) {
			r := d.Recipes[key]
			if r.Private {
				continue
			}
			scripts = append(scripts, model.Script{
				Name:        r.Namepath,
				Source:      "just",
				Command:     "just " + shell.Quote(r.Namepath),
				Description: r.Doc,
			})
		}
		for _, key := range slices.Sorted(maps.Keys(d.Modules)) {
			walk(d.Modules[key])
		}
	}
	walk(dump)
	return scripts
}

var makeTarget = regexp.MustCompile(`^([^\s:#=$%.][^:#=$%]*?)\s*::?([^=]|$)`)

func makeScripts(o oswrap.Os, dir string) []model.Script {
	path, ok := firstFile(o, dir, "GNUmakefile", "makefile", "Makefile")
	if !ok {
		return nil
	}
	data, err := o.ReadFile(path)
	if err != nil {
		return nil
	}
	var scripts []model.Script
	seen := map[string]bool{}
	for line := range strings.Lines(string(data)) {
		m := makeTarget.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		for _, name := range strings.Fields(m[1]) {
			if seen[name] {
				continue
			}
			seen[name] = true
			scripts = append(scripts, model.Script{Name: name, Source: "make", Command: "make " + shell.Quote(name)})
		}
	}
	return scripts
}

func packageScripts(o oswrap.Os, dir string) []model.Script {
	path, ok := firstFile(o, dir, "package.json")
	if !ok {
		return nil
	}
	data, err := o.ReadFile(path)
	if err != nil {
		return nil
	}
	var pkg struct {
		Scripts map[string]string `json:"scripts"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		slog.Warn("couldn't parse package.json", "path", path, "error", err)
		return nil
	}
	pm := packageManager(o, dir)
	var scripts []model.Script
	for _, name := range slices.Sorted(maps.Keys(pkg.Scripts)) {
		scripts = append(scripts, model.Script{
			Name:        name,
			Source:      "package.json",
			Command:     pm + " run " + shell.Quote(name),
			Description: pkg.Scripts[name],
		})
	}
	return scripts
}

func packageManager(o oswrap.Os, dir string) string {
	lockfiles := []struct{ lockfile, bin string }{
		{"bun.lock", "bun"},
		{"bun.lockb", "bun"},
		{"pnpm-lock.yaml", "pnpm"},
		{"yarn.lock", "yarn"},
		{"package-lock.json", "npm"},
	}
	for {
		for _, l := range lockfiles {
			if _, err := o.Stat(filepath.Join(dir, l.lockfile)); err == nil {
				return l.bin
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "npm"
		}
		dir = parent
	}
}
