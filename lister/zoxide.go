package lister

import (
	"errors"
	"fmt"
	"os/exec"

	"github.com/joshmedeski/sesh/v2/model"
)

func listZoxide(l *RealLister) (model.SeshSessions, error) {
	zoxideResults, err := l.zoxide.ListResults()
	numZoxideResults := len(zoxideResults)
	orderedIndex := make([]string, numZoxideResults)
	directory := make(model.SeshSessionMap)
	if errors.Is(err, exec.ErrNotFound) {
		return model.SeshSessions{Directory: directory}, nil
	}
	if err != nil {
		return model.SeshSessions{}, fmt.Errorf("couldn't list zoxide sessions: %q", err)
	}
	for i, r := range zoxideResults {
		name, err := l.home.ShortenHome(r.Path)
		if err != nil {
			return model.SeshSessions{}, fmt.Errorf("couldn't shorten path: %q", err)
		}
		key := fmt.Sprintf("zoxide:%s", name)
		orderedIndex[i] = key
		directory[key] = model.SeshSession{
			Src:   model.SrcZoxide,
			Name:  name,
			Path:  r.Path,
			Score: r.Score,
		}
	}
	return model.SeshSessions{
		Directory:    directory,
		OrderedIndex: orderedIndex,
	}, nil
}

func (l *RealLister) FindZoxideSession(path string) (model.SeshSession, bool) {
	result, err := l.zoxide.Query(path)
	if err != nil {
		return model.SeshSession{}, false
	}
	return model.SeshSession{
		Src:   model.SrcZoxide,
		Name:  result.Path,
		Path:  result.Path,
		Score: result.Score,
	}, true
}
