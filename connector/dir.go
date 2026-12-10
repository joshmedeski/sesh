package connector

import (
	"github.com/joshmedeski/sesh/v2/model"
)

func dirStrategy(c *RealConnector, name string) (model.Connection, error) {
	path, err := c.home.ExpandPath(name)
	if err != nil {
		return model.Connection{}, err
	}
	isDir, absPath := c.dir.Dir(path)
	if !isDir {
		return model.Connection{Found: false}, nil
	}
	nameFromPath, err := c.namer.Name(absPath)
	if err != nil {
		return model.Connection{}, err
	}
	if existing, ok := c.lister.FindMuxSessionByBase(nameFromPath); ok {
		return model.Connection{
			Found:       true,
			New:         false,
			AddToZoxide: true,
			Session:     existing,
		}, nil
	}
	return model.Connection{
		Found:       true,
		New:         true,
		AddToZoxide: true,
		Session: model.SeshSession{
			// TODO: what is the best name for this? "dir" isn't technically a source
			// it's not used in any list command
			Src:  model.SrcDir,
			Name: nameFromPath,
			Path: absPath,
		},
	}, nil
}
