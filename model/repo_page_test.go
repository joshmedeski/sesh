package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReposInPageURL(t *testing.T) {
	tests := map[string][]string{
		"https://github.com/joshmedeski/sesh":                     {"joshmedeski/sesh"},
		"https://github.com/joshmedeski/sesh/":                    {"joshmedeski/sesh"},
		"https://github.com/joshmedeski/sesh?tab=readme#install":  {"joshmedeski/sesh"},
		"https://www.github.com/joshmedeski/sesh/blob/main/a/-/b": {"joshmedeski/sesh"},
		"https://github.com/joshmedeski/sesh/issues/456":          {"joshmedeski/sesh"},
		"https://gitlab.com/group/sub/project/-/tree/main":        {"group/sub/project"},
		"https://gitlab.com/group/sub/project":                    {"group/sub", "group/sub/project"},
		"https://github.com/joshmedeski":                          nil,
		"https://github.com":                                      nil,
		"chrome://extensions/a/b":                                 nil,
		"":                                                        nil,
	}
	for url, want := range tests {
		t.Run(url, func(t *testing.T) {
			var got []string
			for _, repo := range ReposInPageURL(url) {
				got = append(got, repo.Name)
			}
			assert.Equal(t, want, got)
		})
	}
}
