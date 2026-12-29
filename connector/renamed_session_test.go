package connector

import (
	"testing"

	"github.com/joshmedeski/sesh/v2/dir"
	"github.com/joshmedeski/sesh/v2/home"
	"github.com/joshmedeski/sesh/v2/lister"
	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/namer"
	"github.com/stretchr/testify/assert"
)

func TestStrategiesReuseARenamedSession(t *testing.T) {
	const path = "/p/repo"
	renamed := model.SeshSession{Src: "running", Name: "fix-login", Path: path}

	for name, strategy := range map[string]func(*RealConnector, string) (model.Connection, error){
		"dir":             dirStrategy,
		"config wildcard": configWildcardStrategy,
		"zoxide":          zoxideStrategy,
	} {
		t.Run(name, func(t *testing.T) {
			h, d, n, l := home.NewMockHome(t), dir.NewMockDir(t), namer.NewMockNamer(t), lister.NewMockLister(t)
			h.EXPECT().ExpandPath(path).Return(path, nil).Maybe()
			d.EXPECT().Dir(path).Return(true, path).Maybe()
			n.EXPECT().Name(path).Return("repo", nil)
			l.EXPECT().FindConfigWildcard(path).Return(model.WildcardConfig{}, true).Maybe()
			l.EXPECT().FindZoxideSession(path).Return(model.SeshSession{Path: path}, true).Maybe()
			l.EXPECT().FindMuxSessionByBase("repo").Return(model.SeshSession{}, false)
			l.EXPECT().FindMuxSessionByPath(path).Return(renamed, true)

			connection, err := strategy(&RealConnector{home: h, dir: d, namer: n, lister: l}, path)

			assert.NoError(t, err)
			assert.True(t, connection.Found)
			assert.False(t, connection.New)
			assert.Equal(t, renamed, connection.Session)
		})
	}
}
