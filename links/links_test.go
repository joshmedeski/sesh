package links

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExtract(t *testing.T) {
	text := `see https://example.com/a?b=1, and https://example.com/a?b=1 again
visit www.sesh.dev/docs or 192.168.1.10:8080/health
remote git@github.com:joshmedeski/sesh.git and ssh://git@gitlab.com/org/repo
plugin "folke/lazy.nvim" fixes #42 not https://x.dev/page#7
import { useState } from "react"
import x from './local'`

	assert.Equal(t, []string{
		"https://example.com/a?b=1",
		"http://www.sesh.dev/docs",
		"http://192.168.1.10:8080/health",
		"https://github.com/joshmedeski/sesh",
		"https://gitlab.com/org/repo",
		"https://github.com/folke/lazy.nvim",
		"https://github.com/joshmedeski/sesh/issues/42",
		"https://x.dev/page#7",
		"https://npmjs.com/package/react",
	}, Extract(text, "joshmedeski/sesh"))
}

func TestExtractBareDomains(t *testing.T) {
	text := "Go to psnprofiles.com, or docs.sesh.dev/guide. mail josh@mail.com. Not main.go, lazy.nvim or https://a.com"
	assert.Equal(t, []string{
		"https://psnprofiles.com",
		"https://docs.sesh.dev/guide",
		"https://mail.com",
		"https://a.com",
	}, Extract(text, ""))
}

func TestExtractStripsWrappingQuotes(t *testing.T) {
	text := "'www.sesh.dev/docs' \"10.0.0.1/health\" `git@github.com:joshmedeski/sesh.git` \"ssh://git@gitlab.com/org/repo.git\""
	assert.Equal(t, []string{
		"http://www.sesh.dev/docs",
		"http://10.0.0.1/health",
		"https://github.com/joshmedeski/sesh",
		"https://gitlab.com/org/repo",
	}, Extract(text, ""))
}

func TestExtractSkipsIssuesWithoutRepo(t *testing.T) {
	assert.Empty(t, Extract("fixes #42", ""))
}

func TestExtractSkipsNumbersThatAreNotIPs(t *testing.T) {
	assert.Empty(t, Extract("Dec  1 00.20.40.836913000.msg 1200.20.40.836 1.2.3.256", ""))
	assert.Equal(t, []string{"http://10.0.0.1"}, Extract("x10.0.0.1", ""))
}

func TestGitHubRepo(t *testing.T) {
	for _, remote := range []string{
		"git@github.com:joshmedeski/sesh.git",
		"https://github.com/joshmedeski/sesh.git\n",
		"https://github.com/joshmedeski/sesh",
	} {
		repo, ok := GitHubRepo(remote)
		assert.True(t, ok, remote)
		assert.Equal(t, "joshmedeski/sesh", repo)
	}
	_, ok := GitHubRepo("git@gitlab.com:org/repo.git")
	assert.False(t, ok)
}
