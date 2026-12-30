package docscheck

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

const (
	repoRoot  = "../.."
	guideDir  = "docs/guide"
	localeDir = "zh-cn"
)

var (
	headingPattern    = regexp.MustCompile(`^(#{1,6}) +(.+?)\s*$`)
	fencePattern      = regexp.MustCompile("^\\s*(```|~~~)")
	inlineCodePattern = regexp.MustCompile("`[^`]*`")
	linkPattern       = regexp.MustCompile(`\]\(([^)\s]+)\)`)
	linkTextPattern   = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	schemePattern     = regexp.MustCompile(`^[a-z][a-z0-9+.-]*:`)
)

type page struct {
	meta    map[string]string
	levels  []int
	anchors map[string]bool
	links   []string
	inFence bool
}

func parsePage(content string) page {
	p := page{meta: map[string]string{}, anchors: map[string]bool{}}
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")

	if lines[0] == "---" {
		for i, line := range lines[1:] {
			if line == "---" {
				lines = lines[i+2:]
				break
			}
			if key, value, ok := strings.Cut(line, ": "); ok {
				p.meta[key] = strings.TrimSpace(value)
			}
		}
	}

	seen := map[string]int{}
	for _, line := range lines {
		if fencePattern.MatchString(line) {
			p.inFence = !p.inFence
			continue
		}
		if p.inFence {
			continue
		}
		if m := headingPattern.FindStringSubmatch(line); m != nil {
			slug := slugify(m[2])
			anchor := slug
			if seen[slug] > 0 {
				anchor = fmt.Sprintf("%s-%d", slug, seen[slug])
			}
			seen[slug]++
			p.levels = append(p.levels, len(m[1]))
			p.anchors[anchor] = true
		}
		for _, m := range linkPattern.FindAllStringSubmatch(inlineCodePattern.ReplaceAllString(line, "code"), -1) {
			if !schemePattern.MatchString(m[1]) {
				p.links = append(p.links, m[1])
			}
		}
	}
	return p
}

func slugify(heading string) string {
	text := strings.ToLower(linkTextPattern.ReplaceAllString(heading, "$1"))
	return strings.Map(func(r rune) rune {
		switch {
		case r == ' ':
			return '-'
		case r == '-', r == '_', unicode.IsLetter(r), unicode.IsMark(r), unicode.IsNumber(r):
			return r
		}
		return -1
	}, text)
}

func readPage(t *testing.T, path string) page {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(repoRoot, path))
	if err != nil {
		t.Fatal(err)
	}
	return parsePage(string(content))
}

func guidePages(t *testing.T, dir string) []string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(repoRoot, dir, "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) == 0 {
		t.Fatalf("no pages found in %s", dir)
	}
	names := make([]string, len(matches))
	for i, match := range matches {
		names[i] = filepath.Base(match)
	}
	return names
}

func TestGuideFrontmatter(t *testing.T) {
	for _, dir := range []string{guideDir, filepath.Join(guideDir, localeDir)} {
		orders := map[int]string{}
		for _, name := range guidePages(t, dir) {
			path := filepath.Join(dir, name)
			p := readPage(t, path)
			for _, key := range []string{"title", "description"} {
				if p.meta[key] == "" {
					t.Errorf("%s: frontmatter is missing %q", path, key)
				}
				if strings.Contains(p.meta[key], ": ") {
					t.Errorf("%s: frontmatter %q contains \": \", which is invalid unquoted YAML", path, key)
				}
			}
			order, err := strconv.Atoi(p.meta["order"])
			if err != nil {
				t.Errorf("%s: frontmatter \"order\" must be a whole number, got %q", path, p.meta["order"])
				continue
			}
			if other, taken := orders[order]; taken {
				t.Errorf("%s: order %d is already used by %s", path, order, other)
			}
			orders[order] = name
		}
	}
}

func TestGuideHeadings(t *testing.T) {
	for _, dir := range []string{guideDir, filepath.Join(guideDir, localeDir)} {
		for _, name := range guidePages(t, dir) {
			path := filepath.Join(dir, name)
			p := readPage(t, path)
			if p.inFence {
				t.Errorf("%s: a code block is never closed", path)
			}
			previous := 1
			for i, level := range p.levels {
				if level == 1 || level > previous+1 {
					t.Errorf("%s: heading %d is level %d after level %d", path, i+1, level, previous)
				}
				previous = level
			}
		}
	}
}

func TestGuideTranslations(t *testing.T) {
	pairs := map[string]string{"README.md": "README.zh-cn.md"}
	for _, name := range guidePages(t, guideDir) {
		pairs[filepath.Join(guideDir, name)] = filepath.Join(guideDir, localeDir, name)
	}
	for _, name := range guidePages(t, filepath.Join(guideDir, localeDir)) {
		if _, ok := pairs[filepath.Join(guideDir, name)]; !ok {
			t.Errorf("%s/%s has no English page", localeDir, name)
		}
	}
	for source, translation := range pairs {
		if _, err := os.Stat(filepath.Join(repoRoot, translation)); err != nil {
			t.Errorf("%s has no translation at %s", source, translation)
			continue
		}
		want, got := readPage(t, source), readPage(t, translation)
		if fmt.Sprint(want.levels) != fmt.Sprint(got.levels) {
			t.Errorf("%s and %s have different headings: %v and %v", source, translation, want.levels, got.levels)
		}
		if want.meta["order"] != got.meta["order"] {
			t.Errorf("%s and %s have different orders", source, translation)
		}
	}
}

func TestDocsLinks(t *testing.T) {
	paths := []string{"README.md", "README.zh-cn.md"}
	for _, dir := range []string{guideDir, filepath.Join(guideDir, localeDir)} {
		for _, name := range guidePages(t, dir) {
			paths = append(paths, filepath.Join(dir, name))
		}
	}
	for _, path := range paths {
		isGuide := strings.HasPrefix(filepath.ToSlash(path), guideDir+"/")
		for _, link := range readPage(t, path).links {
			target, anchor, _ := strings.Cut(link, "#")
			targetPath := path
			if target != "" {
				targetPath = filepath.Join(filepath.Dir(path), filepath.FromSlash(target))
			}
			if isGuide && filepath.Dir(targetPath) != filepath.Dir(path) {
				t.Errorf("%s: link %q leaves its guide folder, use a full URL", path, link)
				continue
			}
			if _, err := os.Stat(filepath.Join(repoRoot, targetPath)); err != nil {
				t.Errorf("%s: link %q points to a missing file", path, link)
				continue
			}
			if anchor != "" && !readPage(t, targetPath).anchors[anchor] {
				t.Errorf("%s: link %q points to a missing heading", path, link)
			}
		}
	}
}

func TestSlugify(t *testing.T) {
	tests := map[string]string{
		"tmux + fzf":                                          "tmux--fzf",
		"`create_command` vs `startup_command`":               "create_command-vs-startup_command",
		"tmux + [television](https://example.com/television)": "tmux--television",
		"Custom Frecency Backend (fasd, autojump, etc.)":      "custom-frecency-backend-fasd-autojump-etc",
		"自定义 frecency 后端（fasd、autojump 等）":                    "自定义-frecency-后端fasdautojump-等",
	}
	for heading, want := range tests {
		if got := slugify(heading); got != want {
			t.Errorf("slugify(%q) = %q, want %q", heading, got, want)
		}
	}
}
