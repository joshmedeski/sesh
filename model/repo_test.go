package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseRemoteURL(t *testing.T) {
	sesh := Repo{Host: "github.com", Name: "joshmedeski/sesh", URL: "https://github.com/joshmedeski/sesh"}
	nested := Repo{Host: "gitlab.example.com", Name: "group/sub/project", URL: "https://gitlab.example.com/group/sub/project"}
	tests := []struct {
		name string
		url  string
		want Repo
		ok   bool
	}{
		{"https", "https://github.com/joshmedeski/sesh", sesh, true},
		{"https .git", "https://github.com/joshmedeski/sesh.git", sesh, true},
		{"trailing slash", "https://github.com/joshmedeski/sesh.git/", sesh, true},
		{"host case and www", "https://www.GitHub.com/joshmedeski/sesh", sesh, true},
		{"credentials", "https://user:token@github.com/joshmedeski/sesh.git", sesh, true},
		{"scp", "git@github.com:joshmedeski/sesh.git", sesh, true},
		{"scp without user", "github.com:joshmedeski/sesh", sesh, true},
		{"scp absolute path", "git@github.com:/joshmedeski/sesh.git", sesh, true},
		{"ssh", "ssh://git@github.com/joshmedeski/sesh.git", sesh, true},
		{"ssh over 443", "ssh://git@ssh.github.com:443/joshmedeski/sesh.git", sesh, true},
		{"git protocol", "git://github.com/joshmedeski/sesh.git", sesh, true},
		{"ssh port is not the web port", "ssh://git@gitlab.example.com:2222/group/sub/project.git", nested, true},
		{"nested scp", "git@gitlab.example.com:group/sub/project.git", nested, true},
		{
			"https port and credentials", "https://user:token@gitlab.example.com:8443/a/b.git",
			Repo{Host: "gitlab.example.com", Name: "a/b", URL: "https://gitlab.example.com:8443/a/b"}, true,
		},
		{"http", "http://git.lan/a/b", Repo{Host: "git.lan", Name: "a/b", URL: "http://git.lan/a/b"}, true},
		{"ssh alias", "git@github.com-work:a/b.git", Repo{Host: "github.com-work", Name: "a/b", URL: "https://github.com-work/a/b"}, true},
		{"no owner", "https://github.com/sesh.git", Repo{}, false},
		{"unix path", "/srv/git/owner/repo.git", Repo{}, false},
		{"relative path", "../owner/repo.git", Repo{}, false},
		{"windows path", `C:\git\owner\repo`, Repo{}, false},
		{"windows path with slashes", "C:/git/owner/repo", Repo{}, false},
		{"file url", "file:///srv/git/owner/repo.git", Repo{}, false},
		{"file url with host", "file://nas/owner/repo.git", Repo{}, false},
		{"empty", "", Repo{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := ParseRemoteURL(tt.url)
			assert.Equal(t, tt.ok, ok)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestRepoSame(t *testing.T) {
	assert.True(t, NewRepo("github.com", "A/B").Same(NewRepo("GitHub.com", "a/b")))
	assert.True(t, Repo{Name: "a/b"}.Same(NewRepo("gitlab.com", "a/b")))
	assert.False(t, NewRepo("github.com", "a/b").Same(NewRepo("gitlab.com", "a/b")))
	assert.False(t, NewRepo("github.com", "a/b").Same(NewRepo("github.com", "a/c")))
}
