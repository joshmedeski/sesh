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
			"Makefile targets, and package.json scripts. A configured script replaces any\n" +
			"detected script with the same name.",
	}
	cmd.AddCommand(newScriptsRunCommand(base))
	cmd.AddCommand(newScriptsListCommand(base))
	cmd.AddCommand(newScriptsPickerCommand(base))
	return cmd
}

func runScript(deps *Deps, session model.SeshSession, script model.Script, command string, target string, keep bool) error {
	if target == model.PickerSplit {
		if splitter, ok := deps.Mux.(mux.Splitter); ok {
			_, err := splitter.SplitPane(model.MuxPaneOpts{
				TargetWindow: session.Name,
				StartDir:     session.Path,
				Command:      holdOutput(command, keep),
			})
			return err
		}
		target = model.PickerWindow
	}
	if target == model.PickerWindow {
		_, err := deps.Connector.ConnectWindow(model.WindowConnectOpts{
			Name:    script.Name,
			New:     true,
			Session: session.Name,
			Path:    session.Path,
			Command: holdOutput(command, keep),
		})
		return err
	}
	return deps.Shell.ShellRun(session.Path, command)
}

func holdOutput(command string, keep bool) string {
	hold := `printf '\n[exit %d] press enter to close' "$s"; read -r _`
	if !keep {
		hold = `[ "$s" -eq 0 ] || { ` + hold + `; }`
	}
	return "sh -c " + shell.Quote(command+"\ns=$?\n"+hold)
}

func addScriptTargetFlags(cmd *cobra.Command) *cobra.Command {
	cmd.Flags().BoolP("split", "s", false, "run the script in a split pane")
	cmd.Flags().BoolP("window", "w", false, "run the script in a new window named after it")
	cmd.Flags().BoolP("keep", "k", false, "keep a split or window open after the script succeeds (it always stays open on failure)")
	cmd.MarkFlagsMutuallyExclusive("split", "window")
	return cmd
}

func scriptTarget(cmd *cobra.Command) (string, bool) {
	keep, _ := cmd.Flags().GetBool("keep")
	if window, _ := cmd.Flags().GetBool("window"); window {
		return model.PickerWindow, keep
	}
	if split, _ := cmd.Flags().GetBool("split"); split {
		return model.PickerSplit, keep
	}
	return "", keep
}

func newScriptsRunCommand(base *BaseDeps) *cobra.Command {
	return addScriptTargetFlags(&cobra.Command{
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
			target, keep := scriptTarget(cmd)
			return runScript(deps, session, scripts[i], scriptWithArgs(scripts[i], args[1:]), target, keep)
		},
	})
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
			target, keep := scriptTarget(cmd)
			choice, err := deps.Picker.PickScript(scripts, keep)
			if err != nil || choice.Name == "" {
				return err
			}
			i := slices.IndexFunc(scripts, func(s model.Script) bool { return s.Name == choice.Name })
			return runScript(deps, session, scripts[i], scripts[i].Command, cmp.Or(choice.Action, target), choice.Keep)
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
	return deps, session, listScripts(deps.Config, deps.Os, deps.Shell, session), nil
}

func listScripts(config model.Config, o oswrap.Os, sh shell.Shell, session model.SeshSession) []model.Script {
	var configured []model.Script
	for _, sc := range config.SessionConfigs {
		if sc.Name != session.Name {
			continue
		}
		for _, name := range slices.Sorted(maps.Keys(sc.Scripts)) {
			configured = append(configured, model.Script{Name: name, Source: "config", Command: sc.Scripts[name]})
		}
	}

	var scripts []model.Script
	seen := map[string]bool{}
	for _, source := range [][]model.Script{
		configured,
		justScripts(o, sh, session.Path),
		makeScripts(o, session.Path),
		packageScripts(o, session.Path),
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
