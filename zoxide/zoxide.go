package zoxide

import (
	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/shell"
)

type Zoxide interface {
	ListResults() ([]*model.ZoxideResult, error)
	Add(path string) error
	Query(path string) (*model.ZoxideResult, error)
	Remove(path string) error
}

const (
	defaultListCommand   = "zoxide query --list --score"
	defaultQueryCommand  = "zoxide query {}"
	defaultAddCommand    = "zoxide add {}"
	defaultRemoveCommand = "zoxide remove {}"
)

type RealZoxide struct {
	shell         shell.Shell
	listCommand   string
	queryCommand  string
	addCommand    string
	removeCommand string
}

// NewZoxide returns the built-in frecency store, or the external backend when
// any [frecency] command is set. An external backend runs zoxide for every
// command left empty.
func NewZoxide(shell shell.Shell, frecency model.FrecencyConfig) Zoxide {
	if frecency == (model.FrecencyConfig{}) {
		return NewNativeZoxide(StorePath(), shell)
	}
	return NewRealZoxide(shell, frecency)
}

func NewRealZoxide(shell shell.Shell, frecency model.FrecencyConfig) *RealZoxide {
	return &RealZoxide{
		shell:         shell,
		listCommand:   orDefault(frecency.ListCommand, defaultListCommand),
		queryCommand:  orDefault(frecency.QueryCommand, defaultQueryCommand),
		addCommand:    orDefault(frecency.AddCommand, defaultAddCommand),
		removeCommand: orDefault(frecency.RemoveCommand, defaultRemoveCommand),
	}
}

func orDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
