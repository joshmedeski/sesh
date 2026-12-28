package connector

import (
	"github.com/joshmedeski/sesh/v2/dir"
	"github.com/joshmedeski/sesh/v2/focuser"
	"github.com/joshmedeski/sesh/v2/home"
	"github.com/joshmedeski/sesh/v2/lister"
	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/mux"
	"github.com/joshmedeski/sesh/v2/namer"
	"github.com/joshmedeski/sesh/v2/shell"
	"github.com/joshmedeski/sesh/v2/startup"
	"github.com/joshmedeski/sesh/v2/zoxide"
)

type Connector interface {
	Connect(name string, opts model.ConnectOpts) (string, error)
	ConnectWindow(opts model.WindowConnectOpts) (string, error)
	Resolve(name string) (model.Connection, error)
}

type RealConnector struct {
	config  model.Config
	dir     dir.Dir
	home    home.Home
	lister  lister.Lister
	namer   namer.Namer
	startup startup.Startup
	mux     mux.Mux
	zoxide  zoxide.Zoxide
	shell   shell.Shell
	sources []model.SourceConfig
	focuser focuser.Focuser
}

func NewConnector(
	config model.Config,
	dir dir.Dir,
	home home.Home,
	lister lister.Lister,
	namer namer.Namer,
	startup startup.Startup,
	m mux.Mux,
	zoxide zoxide.Zoxide,
	sh shell.Shell,
	sources []model.SourceConfig,
	focuser focuser.Focuser,
) Connector {
	return &RealConnector{
		config,
		dir,
		home,
		lister,
		namer,
		startup,
		m,
		zoxide,
		sh,
		sources,
		focuser,
	}
}
