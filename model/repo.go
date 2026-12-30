package model

import (
	"net/url"
	"regexp"
	"strings"
)

const GithubHost = "github.com"

// Repo identifies a repository on a forge. URL is its web page.
type Repo struct {
	Host string `json:"host"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

// Remote is a named git remote with the URL it fetches from.
type Remote struct {
	Name string
	URL  string
}

// Checkout is a Repo in a local directory. Path is the main checkout, never a
// linked worktree, and Remote is the name of the remote that points at Repo.
type Checkout struct {
	Repo   Repo
	Path   string
	Remote string
}

func NewRepo(host, name string) Repo {
	host = NormalizeHost(host)
	return Repo{Host: host, Name: name, URL: "https://" + host + "/" + name}
}

// Same reports whether both identify one repository, ignoring case. A Repo
// without a host matches any host.
func (r Repo) Same(other Repo) bool {
	return strings.EqualFold(r.Name, other.Name) &&
		(r.Host == "" || other.Host == "" || strings.EqualFold(r.Host, other.Host))
}

var sshHosts = map[string]string{
	"ssh.github.com":    GithubHost,
	"altssh.gitlab.com": "gitlab.com",
}

var portRe = regexp.MustCompile(`:\d+$`)

// NormalizeHost reduces a host to the form Repo compares: lowercase, without a
// port or a leading "www.".
func NormalizeHost(host string) string {
	host = strings.ToLower(portRe.ReplaceAllString(host, ""))
	host = strings.TrimPrefix(host, "www.")
	if web, ok := sshHosts[host]; ok {
		return web
	}
	return host
}

var scpRemoteRe = regexp.MustCompile(`^(?:[^@/\s]+@)?([^:/@\s]{2,}):(.+)$`)

// ParseRemoteURL reads the repo a git remote points at. ok is false for local
// paths and for URLs without an owner.
func ParseRemoteURL(raw string) (repo Repo, ok bool) {
	raw = strings.TrimSpace(raw)
	if !strings.Contains(raw, "://") {
		m := scpRemoteRe.FindStringSubmatch(raw)
		if m == nil {
			return Repo{}, false
		}
		name, ok := repoName(m[2])
		if !ok {
			return Repo{}, false
		}
		return NewRepo(m[1], name), true
	}

	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" {
		return Repo{}, false
	}
	name, ok := repoName(u.Path)
	if !ok {
		return Repo{}, false
	}
	repo = NewRepo(u.Hostname(), name)
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
		if u.Port() != "" || u.Scheme == "http" {
			web := url.URL{Scheme: u.Scheme, Host: strings.ToLower(u.Host), Path: "/" + name}
			repo.URL = web.String()
		}
	case "ssh", "git", "git+ssh", "ssh+git":
	default:
		return Repo{}, false
	}
	return repo, true
}

func repoName(path string) (string, bool) {
	name := strings.Trim(path, "/")
	name = strings.TrimSuffix(name, "/.git")
	name = strings.TrimSuffix(name, ".git")
	name = strings.Trim(name, "/")
	owner, project, ok := strings.Cut(name, "/")
	return name, ok && owner != "" && project != ""
}
