package zoxide

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/joshmedeski/sesh/v2/cache"
	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/shell"
)

const (
	maxAge  = 10_000.0
	minRank = 0.01
	maxRank = 9_999_999.99

	hour = int64(time.Hour / time.Second)
	day  = 24 * hour
	week = 7 * day
	ttl  = 90 * day
)

var separators = "/" + string(filepath.Separator)

type entry struct {
	path         string
	rank         float64
	lastAccessed int64
}

// NativeZoxide is the built-in frecency store: zoxide's db.txt format and
// scoring, kept in a file sesh owns.
type NativeZoxide struct {
	path     string
	home     string
	now      func() time.Time
	stderr   io.Writer
	importer func() ([]entry, string, error)
}

// StorePath returns $XDG_DATA_HOME/sesh/frecency.txt, falling back to
// ~/.local/share/sesh/frecency.txt.
func StorePath() string {
	return filepath.Join(xdgDataHome(), "sesh", "frecency.txt")
}

func xdgDataHome() string {
	if dir := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(dir) {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, ".local", "share")
}

func NewNativeZoxide(path string, sh shell.Shell) *NativeZoxide {
	home, _ := os.UserHomeDir()
	z := &NativeZoxide{path: path, home: home, now: time.Now, stderr: os.Stderr}
	fallback := NewRealZoxide(sh, model.FrecencyConfig{}).ListResults
	z.importer = func() ([]entry, string, error) {
		return importZoxide(fallback, z.now().Unix())
	}
	return z
}

func (z *NativeZoxide) ListResults() ([]*model.ZoxideResult, error) {
	entries, err := z.load()
	if err != nil {
		return nil, err
	}
	return z.ranked(entries, nil), nil
}

func (z *NativeZoxide) Query(query string) (*model.ZoxideResult, error) {
	entries, err := z.load()
	if err != nil {
		return nil, err
	}
	results := z.ranked(entries, []string{query})
	if len(results) == 0 {
		return nil, fmt.Errorf("no match found for %q", query)
	}
	return results[0], nil
}

func (z *NativeZoxide) Add(path string) error {
	path, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if !z.excluded(path) && !isDir(path) {
		return fmt.Errorf("not a directory: %s", path)
	}
	return z.update(func(entries []entry, now int64) []entry {
		if z.excluded(path) {
			return removePath(entries, path)
		}
		entries = bump(entries, path, now)
		return age(z.prune(entries, now), maxAge)
	})
}

func (z *NativeZoxide) Remove(path string) error {
	return z.update(func(entries []entry, _ int64) []entry {
		return removePath(entries, path)
	})
}

// Import merges zoxide's directories into the store and reports how many it
// read and from where. Repeating it changes nothing: a directory in both
// keeps the larger rank and the newer timestamp.
func (z *NativeZoxide) Import() (int, string, error) {
	unlock, err := z.lock()
	if err != nil {
		return 0, "", err
	}
	defer unlock()
	return z.importLocked()
}

func (z *NativeZoxide) importLocked() (int, string, error) {
	entries, err := z.read()
	if err != nil {
		return 0, "", err
	}
	imported, from, err := z.importer()
	if err != nil {
		return 0, "", err
	}
	entries = z.merge(entries, imported)
	return len(imported), from, cache.WriteAtomic(z.path, formatDB(entries))
}

func (z *NativeZoxide) ensure() error {
	if exists(z.path) {
		return nil
	}
	unlock, err := z.lock()
	if err != nil {
		return err
	}
	defer unlock()
	if exists(z.path) {
		return nil
	}
	n, from, err := z.importLocked()
	if err != nil {
		_, _ = fmt.Fprintf(z.stderr, "sesh: could not import zoxide's directories (%v); retry with `sesh frecency import zoxide`\n", err)
		return cache.WriteAtomic(z.path, nil)
	}
	if n > 0 {
		_, _ = fmt.Fprintf(z.stderr, "sesh: imported %d directories from %s into %s\n", n, from, z.path)
	}
	return nil
}

func (z *NativeZoxide) lock() (func(), error) {
	return cache.LockFile(z.path + ".lock")
}

func (z *NativeZoxide) load() ([]entry, error) {
	if err := z.ensure(); err != nil {
		return nil, err
	}
	return z.read()
}

func (z *NativeZoxide) read() ([]entry, error) {
	data, err := os.ReadFile(z.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("frecency read: %w", err)
	}
	entries, err := parseDB(data)
	if err != nil {
		return nil, fmt.Errorf("frecency parse %s: %w", z.path, err)
	}
	return entries, nil
}

func (z *NativeZoxide) update(fn func([]entry, int64) []entry) error {
	if err := z.ensure(); err != nil {
		return err
	}
	unlock, err := z.lock()
	if err != nil {
		return err
	}
	defer unlock()
	entries, err := z.read()
	if err != nil {
		return err
	}
	return cache.WriteAtomic(z.path, formatDB(fn(entries, z.now().Unix())))
}

func (z *NativeZoxide) ranked(entries []entry, keywords []string) []*model.ZoxideResult {
	now := z.now().Unix()
	sort.SliceStable(entries, func(i, j int) bool {
		return score(entries[i], now) > score(entries[j], now)
	})
	results := make([]*model.ZoxideResult, 0, len(entries))
	for _, e := range entries {
		if z.excluded(e.path) || !matches(keywords, e.path) || !isDir(e.path) {
			continue
		}
		results = append(results, &model.ZoxideResult{Path: e.path, Score: score(e, now)})
	}
	return results
}

func (z *NativeZoxide) excluded(path string) bool {
	return path == z.home || strings.ContainsAny(path, "\r\n")
}

func (z *NativeZoxide) prune(entries []entry, now int64) []entry {
	return slices.DeleteFunc(entries, func(e entry) bool {
		return z.excluded(e.path) || (e.lastAccessed < now-ttl && !isDir(e.path))
	})
}

func (z *NativeZoxide) merge(entries, imported []entry) []entry {
	index := make(map[string]int, len(entries))
	for i, e := range entries {
		index[e.path] = i
	}
	for _, e := range imported {
		if z.excluded(e.path) {
			continue
		}
		if i, ok := index[e.path]; ok {
			entries[i].rank = max(entries[i].rank, e.rank)
			entries[i].lastAccessed = max(entries[i].lastAccessed, e.lastAccessed)
			continue
		}
		index[e.path] = len(entries)
		entries = append(entries, e)
	}
	return entries
}

func bump(entries []entry, path string, now int64) []entry {
	for i := range entries {
		if entries[i].path == path {
			entries[i].rank++
			entries[i].lastAccessed = now
			return entries
		}
	}
	return append(entries, entry{path: path, rank: 1, lastAccessed: now})
}

func removePath(entries []entry, path string) []entry {
	return slices.DeleteFunc(entries, func(e entry) bool { return e.path == path })
}

func age(entries []entry, max float64) []entry {
	var total float64
	for _, e := range entries {
		total += e.rank
	}
	if total <= max {
		return entries
	}
	factor := 0.9 * max / total
	for i := range entries {
		entries[i].rank *= factor
	}
	return slices.DeleteFunc(entries, func(e entry) bool { return e.rank < 1 })
}

func score(e entry, now int64) float64 {
	switch d := now - e.lastAccessed; {
	case d < hour:
		return e.rank * 4
	case d < day:
		return e.rank * 2
	case d < week:
		return e.rank * 0.5
	default:
		return e.rank * 0.25
	}
}

func matches(keywords []string, path string) bool {
	if len(keywords) == 0 {
		return true
	}
	path = strings.ToLower(path)
	last := strings.ToLower(keywords[len(keywords)-1])
	i := strings.LastIndex(path, last)
	if i < 0 || strings.ContainsAny(path[i+len(last):], separators) {
		return false
	}
	path = path[:i]
	for k := len(keywords) - 2; k >= 0; k-- {
		i := strings.LastIndex(path, strings.ToLower(keywords[k]))
		if i < 0 {
			return false
		}
		path = path[:i]
	}
	return true
}

func parseDB(data []byte) ([]entry, error) {
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	var entries []entry
	var errs []error
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		e, err := parseLine(line)
		if err != nil {
			errs = append(errs, fmt.Errorf("line %d: %w", i+1, err))
			continue
		}
		entries = append(entries, e)
	}
	return entries, errors.Join(errs...)
}

func parseLine(line string) (entry, error) {
	const expected = "expected: <timestamp> <rank> <path>"
	ts, rest, ok := cutSpace(line)
	if !ok {
		return entry{}, errors.New(expected)
	}
	rank, path, ok := cutSpace(rest)
	if !ok {
		return entry{}, errors.New(expected)
	}
	path = strings.TrimLeftFunc(path, unicode.IsSpace)
	if path == "" {
		return entry{}, errors.New(expected)
	}
	lastAccessed, err := strconv.ParseUint(ts, 10, 64)
	if err != nil {
		return entry{}, fmt.Errorf("could not parse timestamp: %s", ts)
	}
	r, err := strconv.ParseFloat(rank, 64)
	if err != nil || math.IsNaN(r) {
		return entry{}, fmt.Errorf("could not parse rank: %s", rank)
	}
	return entry{path: path, rank: min(max(r, minRank), maxRank), lastAccessed: int64(lastAccessed)}, nil
}

func cutSpace(s string) (string, string, bool) {
	s = strings.TrimLeftFunc(s, unicode.IsSpace)
	i := strings.IndexFunc(s, unicode.IsSpace)
	if i < 0 {
		return "", "", false
	}
	return s[:i], s[i:], true
}

func formatDB(entries []entry) []byte {
	var b bytes.Buffer
	for _, e := range entries {
		_, _ = fmt.Fprintf(&b, "%010d\t%010.2f\t%s\n", e.lastAccessed, min(max(e.rank, minRank), maxRank), e.path)
	}
	return b.Bytes()
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return !errors.Is(err, fs.ErrNotExist)
}
