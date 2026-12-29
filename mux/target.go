package mux

import "regexp"

var windowIndexTarget = regexp.MustCompile(`^(.+):(\d+)$`)

// SplitWindowIndex splits a "session:index" target.
func SplitWindowIndex(target string) (session string, index string, ok bool) {
	m := windowIndexTarget.FindStringSubmatch(target)
	if m == nil {
		return "", "", false
	}
	return m[1], m[2], true
}
