package model

import (
	"net/url"
	"strings"
)

// ReposInPageURL returns the repos a forge page could belong to, most likely
// first. Only GitLab nests groups, so other hosts usually need just the first.
func ReposInPageURL(raw string) []Repo {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Hostname() == "" || u.Scheme != "https" && u.Scheme != "http" {
		return nil
	}
	host := NormalizeHost(u.Hostname())
	path, _, isGitLab := strings.Cut(u.Path, "/-/")
	segments := strings.FieldsFunc(path, func(r rune) bool { return r == '/' })
	switch {
	case len(segments) < 2:
		return nil
	case host == GithubHost:
		return []Repo{NewRepo(host, strings.Join(segments[:2], "/"))}
	case isGitLab:
		return []Repo{NewRepo(host, strings.Join(segments, "/"))}
	}
	repos := make([]Repo, 0, len(segments)-1)
	for end := 2; end <= len(segments); end++ {
		repos = append(repos, NewRepo(host, strings.Join(segments[:end], "/")))
	}
	return repos
}
