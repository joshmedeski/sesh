package configurator

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/joshmedeski/sesh/v2/icon"
	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/oswrap"
	"github.com/joshmedeski/sesh/v2/pathwrap"
	"github.com/joshmedeski/sesh/v2/runtimewrap"
	"github.com/pelletier/go-toml/v2"
)

type Configurator interface {
	GetConfig() (model.Config, error) // Since error is an interface, we use it here to return a single variable instead of multiple variables (configError holds 2 strings, human and err)
}

type RealConfigurator struct {
	os         oswrap.Os
	path       pathwrap.Path
	runtime    runtimewrap.Runtime
	configPath string
}

// Helper for consolidation of error into a single structure
type ConfigError struct {
	Err          string // Load the (DecodeError/StrictMissingError).Error() into this
	HumanDetails string // Load the (DecodeError/StrictMissingError).String() into this
}

func (ce *ConfigError) Error() string {
	return ce.Err // Return the error
}

func (ce *ConfigError) Human() string {
	return ce.HumanDetails // Return the string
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

func (c *RealConfigurator) parseConfigFile(file []byte) (model.Config, error) {
	config := model.Config{}
	evaluation := model.Evaluation{}

	_ = toml.Unmarshal(file, &evaluation)
	if evaluation.StrictMode {
		reader := strings.NewReader(string(file))
		d := toml.NewDecoder(reader)
		d.DisallowUnknownFields() // enable the strict mode
		err := d.Decode(&config)
		if err != nil {
			var details *toml.StrictMissingError
			if errors.As(err, &details) {
				return config, &ConfigError{Err: err.Error(), HumanDetails: details.String()}
			}
			return config, err
		}
	} else {
		err := toml.Unmarshal(file, &config)
		if err != nil {
			var derr *toml.DecodeError
			if errors.As(err, &derr) {
				return config, &ConfigError{Err: err.Error(), HumanDetails: derr.String()}
			}
		}
	}

	return config, nil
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
			return fmt.Errorf("couldn't unmarshal import file %s: %q", importFilePath, err)
		}

		config.SessionConfigs = append(config.SessionConfigs, importConfig.SessionConfigs...)
		config.WindowConfigs = append(config.WindowConfigs, importConfig.WindowConfigs...)
		config.PaneConfigs = append(config.PaneConfigs, importConfig.PaneConfigs...)
		config.WildcardConfigs = append(config.WildcardConfigs, importConfig.WildcardConfigs...)
		config.WorktreeConfigs = append(config.WorktreeConfigs, importConfig.WorktreeConfigs...)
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
	if config.TUI.Prompt == "" {
		config.TUI.Prompt = "> "
	}
	if config.TUI.Placeholder == "" {
		config.TUI.Placeholder = "Filter Sessions..."
	}
	if config.TUI.Pointer == "" {
		config.TUI.Pointer = model.DefaultPointer
	}
	if config.TUI.AliasAutoConnectDelay == "" {
		config.TUI.AliasAutoConnectDelay = model.DefaultAliasAutoConnectDelay
	}
	if config.URL.NumberJumpDelay == "" {
		config.URL.NumberJumpDelay = model.DefaultNumberJumpDelay
	}
	if config.TUI.AliasFilterPrefix == nil {
		prefix := model.DefaultAliasFilterPrefix
		config.TUI.AliasFilterPrefix = &prefix
	}
}

// validateAliases rejects alias configurations that can't behave predictably.
// Aliases that share a prefix (`w` and `wp`) are allowed on purpose: the
// auto-connect delay is what makes them usable together.
func validateAliases(config *model.Config) error {
	if _, err := time.ParseDuration(config.TUI.AliasAutoConnectDelay); err != nil {
		return fmt.Errorf("invalid alias_auto_connect_delay %q: %w", config.TUI.AliasAutoConnectDelay, err)
	}

	// An empty prefix disables alias-filter mode, so only non-empty values are
	// checked. More than one character would mean the mode only engages partway
	// through typing, and whitespace can't be told apart from a normal query.
	if prefix := config.TUI.AliasFilterPrefix; prefix != nil && *prefix != "" {
		if utf8.RuneCountInString(*prefix) > 1 {
			return fmt.Errorf("invalid alias_filter_prefix %q: must be a single character", *prefix)
		}
		if strings.TrimSpace(*prefix) == "" {
			return fmt.Errorf("invalid alias_filter_prefix %q: must not be whitespace", *prefix)
		}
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

// validateWorktrees normalizes the forge in each worktree config so that
// the rest of the code can rely on a canonical value. It also rejects configs
// that can't be normalized, which would otherwise cause errors later.
func validateWorktrees(config *model.Config) error {
	for i := range config.WorktreeConfigs {
		wt := &config.WorktreeConfigs[i]

		normalized, err := wt.Forge.Normalize()
		if err != nil {
			return fmt.Errorf(
				"invalid forge in [[worktree]] block %d for repo %q: %w", i+1, wt.Repo, err,
			)
		}
		wt.Forge = normalized
	}
	return nil
}

func (c *RealConfigurator) getConfigFileFromPath(configPath string) (model.Config, error) {
	file, err := c.os.ReadFile(configPath)
	if err != nil {
		return model.Config{}, fmt.Errorf("couldn't read config file %q: %w", configPath, err)
	}

	config, err := c.parseConfigFile(file)
	if err != nil {
		return model.Config{}, err
	}

	userHomeDir, err := c.os.UserHomeDir()
	if err != nil {
		return config, fmt.Errorf("couldn't get user home dir: %q", err)
	}

	if err := c.resolveImports(&config, userHomeDir); err != nil {
		return config, err
	}

	c.applyDefaults(&config)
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
	if _, err := icon.SourceGlyphs(config.Icons); err != nil {
		return config, err
	}
	return config, nil
}

func (c *RealConfigurator) getConfigFileFromUserConfigDir() (model.Config, error) {
	userHomeDir, err := c.os.UserHomeDir()
	if err != nil {
		return model.Config{}, fmt.Errorf("couldn't get user config dir: %q", err)
	}

	// Check XDG_CONFIG_HOME first, fall back to $HOME/.config
	userConfigDir := c.os.Getenv("XDG_CONFIG_HOME")
	if userConfigDir == "" {
		userConfigDir = c.path.Join(userHomeDir, ".config")
	}

	configFilePath := c.configFilePath(userConfigDir)
	file, _ := c.os.ReadFile(configFilePath)
	// TODO: add to debugging logs (Update, added details string)
	// if err != nil {
	// 	return config, "", fmt.Errorf("couldn't read config file: %q", err)
	// }

	config, err := c.parseConfigFile(file)
	if err != nil {
		return config, err
	}

	if err := c.resolveImports(&config, userHomeDir); err != nil {
		return config, err
	}

	c.applyDefaults(&config)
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
	if _, err := icon.SourceGlyphs(config.Icons); err != nil {
		return config, err
	}
	return config, nil
}

func (c *RealConfigurator) GetConfig() (model.Config, error) {
	if c.configPath != "" {
		return c.getConfigFileFromPath(c.configPath)
	}
	config, err := c.getConfigFileFromUserConfigDir()
	if err != nil {
		return model.Config{}, err
	}
	return config, nil
}
