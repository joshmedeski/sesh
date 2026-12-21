package zoxide

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const capturedAt = 1797538168 + 60

func newTestStore(t *testing.T, now int64) *NativeZoxide {
	t.Helper()
	return &NativeZoxide{
		path:     filepath.Join(t.TempDir(), "sesh", "frecency.txt"),
		now:      func() time.Time { return time.Unix(now, 0) },
		stderr:   io.Discard,
		importer: func() ([]entry, string, error) { return nil, "", nil },
	}
}

func mkdirs(t *testing.T, root string, rels ...string) {
	t.Helper()
	for _, rel := range rels {
		require.NoError(t, os.MkdirAll(filepath.Join(root, filepath.FromSlash(rel)), 0o755))
	}
}

func writeStore(t *testing.T, z *NativeZoxide, root, db string) {
	t.Helper()
	var lines []string
	for _, line := range strings.Split(strings.TrimSpace(db), "\n") {
		ts, rest, _ := strings.Cut(line, "\t")
		rank, rel, _ := strings.Cut(rest, "\t")
		lines = append(lines, ts+"\t"+rank+"\t"+filepath.Join(root, filepath.FromSlash(rel)))
	}
	require.NoError(t, os.MkdirAll(filepath.Dir(z.path), 0o755))
	require.NoError(t, os.WriteFile(z.path, []byte(strings.Join(lines, "\n")+"\n"), 0o644))
}

func TestScoreParityWithZoxide(t *testing.T) {
	root := t.TempDir()
	mkdirs(t, root, "old/project", "with space", "c/sesh", "notes", "c/dotfiles", "Downloads")
	z := newTestStore(t, capturedAt)
	writeStore(t, z, root, `
1780258168	0000007.25	old/project
1797535168	0000001.00	with space
1797537568	0000003.00	c/sesh
1797278968	0000042.00	notes
1797520168	0000011.00	c/dotfiles
1794946168	0000100.00	Downloads
1797538108	0000999.00	missing
`)

	results, err := z.ListResults()
	require.NoError(t, err)
	var got []string
	for _, r := range results {
		rel, err := filepath.Rel(root, r.Path)
		require.NoError(t, err)
		got = append(got, fmt.Sprintf("%6.1f %s", r.Score, filepath.ToSlash(rel)))
	}
	assert.Equal(t, []string{
		"  25.0 Downloads",
		"  22.0 c/dotfiles",
		"  21.0 notes",
		"  12.0 c/sesh",
		"   4.0 with space",
		"   1.8 old/project",
	}, got)
}

func TestMatches(t *testing.T) {
	tests := []struct {
		keywords []string
		path     string
		want     bool
	}{
		{[]string{"fOo", "bAr"}, "/foo/bar", true},
		{[]string{"ba"}, "/foo/bar", true},
		{[]string{"fo"}, "/foo/bar", false},
		{[]string{"foo/"}, "/foo", false},
		{[]string{"foo/"}, "/foo/bar", true},
		{[]string{"foo/"}, "/foo/bar/baz", false},
		{[]string{"foo", "/"}, "/foo", false},
		{[]string{"foo", "/"}, "/foo/bar", true},
		{[]string{"foo", "/"}, "/foo/bar/baz", true},
		{[]string{"/", "fo", "/", "ar"}, "/foo/bar", true},
		{[]string{"oo/ba"}, "/foo/bar", true},
		{[]string{"foo", "o", "bar"}, "/foo/bar", false},
		{[]string{"/foo/", "/bar"}, "/foo/bar", false},
		{[]string{"/foo/", "/bar"}, "/foo/baz/bar", true},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%v in %s", tt.keywords, tt.path), func(t *testing.T) {
			assert.Equal(t, tt.want, matches(tt.keywords, tt.path))
		})
	}
}

func TestNativeQuery(t *testing.T) {
	root := t.TempDir()
	mkdirs(t, root, "c/sesh", "c/sesh/docs", "c/other")
	z := newTestStore(t, capturedAt)
	writeStore(t, z, root, `
1797538000	0000001.00	c/sesh/docs
1797538000	0000005.00	c/sesh
1797538000	0000009.00	c/other
`)

	result, err := z.Query("SESH")
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(root, "c", "sesh"), result.Path)

	_, err = z.Query("nope")
	assert.Error(t, err)
}

func TestNativeAdd(t *testing.T) {
	root := t.TempDir()
	mkdirs(t, root, "a", "b")
	now := int64(capturedAt)
	z := newTestStore(t, now)
	z.home = filepath.Join(root, "b")
	writeStore(t, z, root, fmt.Sprintf(`
%d	0000002.00	a
%d	0000004.00	b
%d	0000001.00	gone-recently
%d	0000001.00	gone-long-ago
`, now-week, now, now-day, now-ttl-1))

	require.NoError(t, z.Add(filepath.Join(root, "a")))
	require.NoError(t, z.Add(filepath.Join(root, "b")))
	assert.ErrorContains(t, z.Add(filepath.Join(root, "missing")), "not a directory")

	entries, err := z.read()
	require.NoError(t, err)
	assert.Equal(t, []entry{
		{path: filepath.Join(root, "a"), rank: 3, lastAccessed: now},
		{path: filepath.Join(root, "gone-recently"), rank: 1, lastAccessed: now - day},
	}, entries)
}

func TestNativeAddNewEntry(t *testing.T) {
	root := t.TempDir()
	z := newTestStore(t, capturedAt)

	require.NoError(t, z.Add(root))
	require.NoError(t, z.Add(root))

	entries, err := z.read()
	require.NoError(t, err)
	assert.Equal(t, []entry{{path: root, rank: 2, lastAccessed: capturedAt}}, entries)
}

func TestAge(t *testing.T) {
	entries := age([]entry{{path: "a", rank: 9000}, {path: "b", rank: 1999}, {path: "c", rank: 1}}, 10_000)
	assert.Len(t, entries, 2)
	assert.InDelta(t, 9000*0.9*10_000/11_000, entries[0].rank, 1e-9)
	assert.InDelta(t, 1999*0.9*10_000/11_000, entries[1].rank, 1e-9)

	under := []entry{{path: "a", rank: 5}}
	assert.Equal(t, under, age(under, 10_000))
}

func TestNativeRemove(t *testing.T) {
	root := t.TempDir()
	mkdirs(t, root, "a", "b")
	z := newTestStore(t, capturedAt)
	writeStore(t, z, root, `
1797538000	0000001.00	a
1797538000	0000001.00	b
`)

	require.NoError(t, z.Remove(filepath.Join(root, "a")))
	require.NoError(t, z.Remove(filepath.Join(root, "never-added")))

	entries, err := z.read()
	require.NoError(t, err)
	assert.Equal(t, []entry{{path: filepath.Join(root, "b"), rank: 1, lastAccessed: 1797538000}}, entries)
}

func TestFirstRunImport(t *testing.T) {
	root := t.TempDir()
	mkdirs(t, root, "a")
	z := newTestStore(t, capturedAt)
	var stderr bytes.Buffer
	z.stderr = &stderr
	calls := 0
	z.importer = func() ([]entry, string, error) {
		calls++
		return []entry{{path: filepath.Join(root, "a"), rank: 7, lastAccessed: 1797538000}}, "db.txt", nil
	}

	results, err := z.ListResults()
	require.NoError(t, err)
	assert.Equal(t, []*model.ZoxideResult{{Path: filepath.Join(root, "a"), Score: 28}}, results)
	assert.Contains(t, stderr.String(), "imported 1 directories from db.txt")

	_, err = z.ListResults()
	require.NoError(t, err)
	assert.Equal(t, 1, calls)
}

func TestFirstRunWritesStoreWhenNothingToImport(t *testing.T) {
	z := newTestStore(t, capturedAt)
	z.importer = func() ([]entry, string, error) { return nil, "", errors.New("boom") }
	var stderr bytes.Buffer
	z.stderr = &stderr

	results, err := z.ListResults()
	require.NoError(t, err)
	assert.Empty(t, results)
	assert.FileExists(t, z.path)
	assert.Contains(t, stderr.String(), "sesh frecency import zoxide")
}

func TestImportIsIdempotent(t *testing.T) {
	root := t.TempDir()
	mkdirs(t, root, "a", "b")
	z := newTestStore(t, capturedAt)
	writeStore(t, z, root, `
1797538000	0000009.00	a
1797530000	0000001.00	b
`)
	z.importer = func() ([]entry, string, error) {
		return []entry{
			{path: filepath.Join(root, "a"), rank: 2, lastAccessed: 1797539000},
			{path: filepath.Join(root, "b"), rank: 5, lastAccessed: 1797520000},
			{path: filepath.Join(root, "c"), rank: 3, lastAccessed: 1797520000},
		}, "db.txt", nil
	}

	n, _, err := z.Import()
	require.NoError(t, err)
	assert.Equal(t, 3, n)
	first, err := os.ReadFile(z.path)
	require.NoError(t, err)

	_, _, err = z.Import()
	require.NoError(t, err)
	second, err := os.ReadFile(z.path)
	require.NoError(t, err)

	assert.Equal(t, string(first), string(second))
	entries, err := z.read()
	require.NoError(t, err)
	assert.Equal(t, []entry{
		{path: filepath.Join(root, "a"), rank: 9, lastAccessed: 1797539000},
		{path: filepath.Join(root, "b"), rank: 5, lastAccessed: 1797530000},
		{path: filepath.Join(root, "c"), rank: 3, lastAccessed: 1797520000},
	}, entries)
}

func TestParseDB(t *testing.T) {
	entries, err := parseDB([]byte("\xef\xbb\xbf0946684800\t0000002.00\t/foo/bar \r\n\n  \n0000000001 0.001   /baz\n"))
	require.NoError(t, err)
	assert.Equal(t, []entry{
		{path: "/foo/bar ", rank: 2, lastAccessed: 946684800},
		{path: "/baz", rank: minRank, lastAccessed: 1},
	}, entries)

	_, err = parseDB([]byte("0946684800\t0000002.00\t/ok\nnot-a-line\n1\tNaN\t/x\n"))
	assert.ErrorContains(t, err, "line 2")
	assert.ErrorContains(t, err, "line 3")
}

func TestFormatDBRoundTrip(t *testing.T) {
	entries := []entry{{path: "/foo/bar", rank: 2.5, lastAccessed: 946684800}}
	assert.Equal(t, "0946684800\t0000002.50\t/foo/bar\n", string(formatDB(entries)))
	parsed, err := parseDB(formatDB(entries))
	require.NoError(t, err)
	assert.Equal(t, entries, parsed)
}

func encodeLegacyDB(t *testing.T, version uint32, entries []entry) []byte {
	t.Helper()
	var b bytes.Buffer
	write := func(v any) { require.NoError(t, binary.Write(&b, binary.LittleEndian, v)) }
	write(version)
	write(uint64(len(entries)))
	for _, e := range entries {
		write(uint64(len(e.path)))
		b.WriteString(e.path)
		write(e.rank)
		write(uint64(e.lastAccessed))
	}
	return b.Bytes()
}

func TestParseLegacyDB(t *testing.T) {
	entries := []entry{
		{path: "/foo/bar", rank: 12.5, lastAccessed: 946684800},
		{path: "/baz", rank: 1, lastAccessed: 946684801},
	}
	parsed, err := parseLegacyDB(encodeLegacyDB(t, legacyVersion, entries))
	require.NoError(t, err)
	assert.Equal(t, entries, parsed)

	_, err = parseLegacyDB(encodeLegacyDB(t, 2, entries))
	assert.Error(t, err)

	data := encodeLegacyDB(t, legacyVersion, entries)
	_, err = parseLegacyDB(data[:len(data)-3])
	assert.Error(t, err)
}

func TestImportZoxide(t *testing.T) {
	noFallback := func() ([]*model.ZoxideResult, error) {
		t.Fatal("fallback should not run")
		return nil, nil
	}

	t.Run("reads db.txt", func(t *testing.T) {
		dir := t.TempDir()
		t.Setenv("_ZO_DATA_DIR", dir)
		require.NoError(t, os.WriteFile(filepath.Join(dir, "db.txt"), []byte("0946684800\t0000002.00\t/foo\n"), 0o644))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "db.zo"), encodeLegacyDB(t, legacyVersion, []entry{{path: "/legacy", rank: 1}}), 0o644))

		entries, from, err := importZoxide(noFallback, 0)
		require.NoError(t, err)
		assert.Equal(t, filepath.Join(dir, "db.txt"), from)
		assert.Equal(t, []entry{{path: "/foo", rank: 2, lastAccessed: 946684800}}, entries)
	})

	t.Run("reads the legacy db.zo", func(t *testing.T) {
		dir := t.TempDir()
		t.Setenv("_ZO_DATA_DIR", dir)
		legacy := []entry{{path: "/legacy", rank: 3, lastAccessed: 946684800}}
		require.NoError(t, os.WriteFile(filepath.Join(dir, "db.zo"), encodeLegacyDB(t, legacyVersion, legacy), 0o644))

		entries, from, err := importZoxide(noFallback, 0)
		require.NoError(t, err)
		assert.Equal(t, filepath.Join(dir, "db.zo"), from)
		assert.Equal(t, legacy, entries)
	})

	t.Run("falls back to zoxide query when the database is unreadable", func(t *testing.T) {
		dir := t.TempDir()
		t.Setenv("_ZO_DATA_DIR", dir)
		require.NoError(t, os.WriteFile(filepath.Join(dir, "db.zo"), []byte{9, 9}, 0o644))
		fallback := func() ([]*model.ZoxideResult, error) {
			return []*model.ZoxideResult{{Path: "/foo", Score: 12.5}, {Path: "/bar", Score: 0}}, nil
		}

		entries, from, err := importZoxide(fallback, 42)
		require.NoError(t, err)
		assert.Equal(t, "zoxide query --list --score", from)
		assert.Equal(t, []entry{
			{path: "/foo", rank: 12.5, lastAccessed: 42},
			{path: "/bar", rank: minRank, lastAccessed: 42},
		}, entries)
	})

	t.Run("imports nothing when zoxide is not installed", func(t *testing.T) {
		t.Setenv("_ZO_DATA_DIR", t.TempDir())
		fallback := func() ([]*model.ZoxideResult, error) { return nil, exec.ErrNotFound }

		entries, _, err := importZoxide(fallback, 0)
		require.NoError(t, err)
		assert.Empty(t, entries)
	})
}
