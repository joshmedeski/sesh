package configurator

import (
	"bytes"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/joshmedeski/sesh/v2/home"
	"github.com/joshmedeski/sesh/v2/icon"
	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/oswrap"
	"github.com/joshmedeski/sesh/v2/pathwrap"
	"github.com/joshmedeski/sesh/v2/runtimewrap"
	"github.com/pelletier/go-toml/v2"
)

type Configurator interface {
	GetConfig() (model.Config, error)
}

type RealConfigurator struct {
	os         oswrap.Os
	path       pathwrap.Path
	runtime    runtimewrap.Runtime
	configPath string
}

type ConfigError struct {
	Err          string
	HumanDetails string
}

func (ce *ConfigError) Error() string {
	return ce.Err
}

func (ce *ConfigError) Human() string {
	return ce.HumanDetails
}

func NewConfigurator(os oswrap.Os, path pathwrap.Path, runtime runtimewrap.Runtime) Configurator {
	return &RealConfigurator{os: os, path: path, runtime: runtime}
}

func NewConfiguratorWithPath(os oswrap.Os, path pathwrap.Path, runtime runtimewrap.Runtime, configPath string) Configurator {
	return &RealConfigurator{os: os, path: path, runtime: runtime, configPath: configPath}
}

func (c *RealConfigurator) configFilePath(rootDir string) string {
	return c.path.Join(rootDir, "sesh", "sesh.toml")
}

func (c *RealConfigurator) fullImportPath(homeDir, importPath string) (string, error) {
	importPath = c.os.ExpandEnv(importPath)
	if !strings.HasPrefix(importPath, "~") {
		return c.path.Abs(importPath)
	}

	return c.path.Join(homeDir, importPath[1:]), nil
}

func parseConfigFile(file []byte) (model.Config, error) {
	config := model.Config{}
	evaluation := model.Evaluation{}
	_ = toml.Unmarshal(file, &evaluation)

	d := toml.NewDecoder(bytes.NewReader(file))
	if evaluation.StrictMode {
		d.DisallowUnknownFields()
	}
	if err := d.Decode(&config); err != nil {
		return config, tomlError(err)
	}
	if reflect.ValueOf(config.Picker).IsZero() {
		config.Picker = config.LegacyTUI
	}
	return config, nil
}

func tomlError(err error) error {
	var strict *toml.StrictMissingError
	if errors.As(err, &strict) && len(strict.Errors) > 0 {
		first := &strict.Errors[0]
		row, col := first.Position()
		return &ConfigError{
			Err:          fmt.Sprintf("line %d, column %d: unknown field %q", row, col, strings.Join(first.Key(), ".")),
			HumanDetails: strict.String(),
		}
	}
	var derr *toml.DecodeError
	if errors.As(err, &derr) {
		row, col := derr.Position()
		return &ConfigError{
			Err:          fmt.Sprintf("line %d, column %d: %s", row, col, strings.TrimPrefix(err.Error(), "toml: ")),
			HumanDetails: derr.String(),
		}
	}
	return err
}

func (c *RealConfigurator) resolveImports(config *model.Config, homeDir string) error {
	for _, importPath := range config.ImportPaths {
		importFilePath, err := c.fullImportPath(homeDir, importPath)
		if err != nil {
			return fmt.Errorf("couldn't get full import path: %q", err)
		}

		importFile, err := c.os.ReadFile(importFilePath)
		if err != nil {
			return fmt.Errorf("couldn't read import file %s: %q", importFilePath, err)
		}

		importConfig := model.Config{}
		if err := toml.Unmarshal(importFile, &importConfig); err != nil {
			return fmt.Errorf("import %s: %w", importFilePath, tomlError(err))
		}

		config.SessionConfigs = append(config.SessionConfigs, importConfig.SessionConfigs...)
		config.WindowConfigs = append(config.WindowConfigs, importConfig.WindowConfigs...)
		config.PaneConfigs = append(config.PaneConfigs, importConfig.PaneConfigs...)
		config.WildcardConfigs = append(config.WildcardConfigs, importConfig.WildcardConfigs...)
		config.WorktreeConfigs = append(config.WorktreeConfigs, importConfig.WorktreeConfigs...)
		config.SourceConfigs = append(config.SourceConfigs, importConfig.SourceConfigs...)
	}
	return nil
}

func (c *RealConfigurator) applyDefaults(config *model.Config) {
	if config.DirLength < 1 {
		config.DirLength = 1
	}
	if config.GitDirLength < 1 {
		config.GitDirLength = 1
	}
	if config.Picker.Prompt == "" {
		config.Picker.Prompt = "> "
	}
	if config.Picker.Placeholder == "" {
		config.Picker.Placeholder = "Filter Sessions..."
	}
	if config.Picker.Pointer == "" {
		config.Picker.Pointer = model.DefaultPointer
	}
	if config.Picker.AliasAutoConnectDelay == "" {
		config.Picker.AliasAutoConnectDelay = model.DefaultAliasAutoConnectDelay
	}
	if config.URL.NumberJumpDelay == "" {
		config.URL.NumberJumpDelay = model.DefaultNumberJumpDelay
	}
	if config.Picker.AliasFilterPrefix == nil {
		prefix := model.DefaultAliasFilterPrefix
		config.Picker.AliasFilterPrefix = &prefix
	}
}

// validateAliases rejects alias configurations that can't behave predictably.
// Aliases that share a prefix (`w` and `wp`) are allowed on purpose: the
// auto-connect delay is what makes them usable together.
func validateAliases(config *model.Config) error {
	if _, err := time.ParseDuration(config.Picker.AliasAutoConnectDelay); err != nil {
		return fmt.Errorf("invalid alias_auto_connect_delay %q: %w", config.Picker.AliasAutoConnectDelay, err)
	}

	// An empty prefix disables alias-filter mode, so only non-empty values are
	// checked. More than one character would mean the mode only engages partway
	// through typing, and whitespace can't be told apart from a normal query.
	if prefix := config.Picker.AliasFilterPrefix; prefix != nil && *prefix != "" {
		if utf8.RuneCountInString(*prefix) > 1 {
			return fmt.Errorf("invalid alias_filter_prefix %q: must be a single character", *prefix)
		}
		if strings.TrimSpace(*prefix) == "" {
			return fmt.Errorf("invalid alias_filter_prefix %q: must not be whitespace", *prefix)
		}
	}

	for action := range config.Picker.Keys {
		if _, ok := model.DefaultPickerKeys[action]; !ok {
			return fmt.Errorf("unknown [picker.keys] action %q", action)
		}
	}

	switch config.Scripts.Target {
	case "", model.ScriptSplit, model.ScriptWindow:
	default:
		return fmt.Errorf("invalid [scripts] target %q (expected %q or %q)", config.Scripts.Target, model.ScriptSplit, model.ScriptWindow)
	}

	seen := make(map[string]string, len(config.SessionConfigs))
	for _, session := range config.SessionConfigs {
		if session.Alias == "" {
			continue
		}
		key := strings.ToLower(session.Alias)
		if owner, exists := seen[key]; exists {
			return fmt.Errorf("duplicate alias %q used by both %q and %q", session.Alias, owner, session.Name)
		}
		seen[key] = session.Name
	}
	return nil
}

// validateNameSubstitutions rejects rules that can't be applied so the user
// hears about a bad rule at load time instead of getting silently ignored
// naming later. A rule needs something to look for, and a regex rule needs a
// pattern that actually compiles.
func validateNameSubstitutions(config *model.Config) error {
	for i, rule := range config.NameSubstitutions {
		if rule.Find == "" {
			return fmt.Errorf("name_substitution rule %d has an empty find", i+1)
		}
		if rule.Regex {
			if _, err := regexp.Compile(rule.Find); err != nil {
				return fmt.Errorf("invalid name_substitution regex %q: %w", rule.Find, err)
			}
		}
	}
	return nil
}

func validateWindows(config *model.Config) error {
	panes := make(map[string]bool, len(config.PaneConfigs))
	for _, pane := range config.PaneConfigs {
		panes[pane.Name] = true
	}
	for _, window := range config.WindowConfigs {
		for _, pane := range window.Panes {
			if !panes[pane] {
				return fmt.Errorf("window %q uses pane %q, which is not defined in config", window.Name, pane)
			}
		}
	}
	return nil
}

func validateSources(config *model.Config) error {
	seen := make(map[string]bool, len(config.SourceConfigs))
	for i, src := range config.SourceConfigs {
		if src.Name == "" {
			return fmt.Errorf("[[source]] block %d has no name", i+1)
		}
		if src.ListCommand == "" {
			return fmt.Errorf("source %q has no list_command", src.Name)
		}
		if model.IsCoreSource(src.Name) {
			return fmt.Errorf("source %q is a built-in source name; pick another", src.Name)
		}
		if seen[src.Name] {
			return fmt.Errorf("source %q is defined more than once", src.Name)
		}
		seen[src.Name] = true
	}
	for _, name := range config.DefaultSources {
		known := model.IsCoreSource(name) || slices.ContainsFunc(model.Sources(config.SourceConfigs), func(src model.SourceConfig) bool {
			return src.Name == name
		})
		if !known {
			return fmt.Errorf("default_sources: unknown source %q", name)
		}
	}
	return nil
}

// inheritSessionIcons gives a [[worktree]] block with no icon the one from the
// [[session]] at the same path.
func inheritSessionIcons(config *model.Config, h home.Home) {
	icons := make(map[string]string)
	for _, session := range config.SessionConfigs {
		if session.Icon == "" || session.Path == "" {
			continue
		}
		if path, err := h.ExpandPath(session.Path); err == nil {
			icons[filepath.Clean(path)] = session.Icon
		}
	}
	for i := range config.WorktreeConfigs {
		wt := &config.WorktreeConfigs[i]
		if wt.Icon != "" || wt.Path == "" || len(icons) == 0 {
			continue
		}
		if path, err := h.ExpandPath(wt.Path); err == nil {
			wt.Icon = icons[filepath.Clean(path)]
		}
	}
}

// validateWorktrees applies [default_worktree] and normalizes the forge in each worktree config so that
// the rest of the code can rely on a canonical value. It also rejects configs
// that can't be normalized, which would otherwise cause errors later.
func validateWorktrees(config *model.Config) error {
	if dir := config.DefaultWorktreeConfig.WorktreeDir; dir != "" && (!filepath.IsLocal(dir) || strings.HasPrefix(dir, "~")) {
		return fmt.Errorf(
			"invalid [default_worktree] worktree_dir %q: must be a path inside each repo, or repos would share one folder", dir,
		)
	}
	for i := range config.WorktreeConfigs {
		wt := &config.WorktreeConfigs[i]

		normalized, err := wt.Forge.Normalize()
		if err != nil {
			return fmt.Errorf(
				"invalid forge in [[worktree]] block %d for repo %q: %w", i+1, wt.Repo, err,
			)
		}
		wt.Forge = normalized
		*wt = wt.WithDefaults(config.DefaultWorktreeConfig)
	}
	return nil
}

func (c *RealConfigurator) GetConfig() (model.Config, error) {
	userHomeDir, err := c.os.UserHomeDir()
	if err != nil {
		return model.Config{}, fmt.Errorf("couldn't get user home dir: %w", err)
	}

	configPath := c.configPath
	if configPath == "" {
		userConfigDir := c.os.Getenv("XDG_CONFIG_HOME")
		if userConfigDir == "" {
			userConfigDir = c.path.Join(userHomeDir, ".config")
		}
		configPath = c.configFilePath(userConfigDir)
	}

	file, err := c.os.ReadFile(configPath)
	if err != nil && c.configPath != "" {
		return model.Config{}, fmt.Errorf("couldn't read config file %q: %w", configPath, err)
	}

	config, err := c.loadConfig(file, userHomeDir)
	if err != nil {
		return model.Config{}, fmt.Errorf("invalid config file %s: %w", configPath, err)
	}
	return config, nil
}

func (c *RealConfigurator) loadConfig(file []byte, userHomeDir string) (model.Config, error) {
	config, err := parseConfigFile(file)
	if err != nil {
		return config, err
	}
	if err := c.resolveImports(&config, userHomeDir); err != nil {
		return config, err
	}

	c.applyDefaults(&config)
	inheritSessionIcons(&config, home.NewHome(c.os))
	if err := validateWorktrees(&config); err != nil {
		return config, err
	}
	if err := validateAliases(&config); err != nil {
		return config, err
	}
	if _, err := time.ParseDuration(config.URL.NumberJumpDelay); err != nil {
		return config, fmt.Errorf("invalid number_jump_delay %q: %w", config.URL.NumberJumpDelay, err)
	}
	if err := validateNameSubstitutions(&config); err != nil {
		return config, err
	}
	if err := validateWindows(&config); err != nil {
		return config, err
	}
	if err := validateSources(&config); err != nil {
		return config, err
	}
	if _, err := icon.SourceGlyphs(config.Icons, config.SourceConfigs); err != nil {
		return config, err
	}
	return config, nil
}
