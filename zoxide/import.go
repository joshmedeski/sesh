package zoxide

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/joshmedeski/sesh/v2/model"
)

const legacyVersion = 3

func importZoxide(fallback func() ([]*model.ZoxideResult, error), now int64) ([]entry, string, error) {
	dir, legacyDir := zoxideDataDirs()
	sources := []struct {
		path  string
		parse func([]byte) ([]entry, error)
	}{
		{filepath.Join(dir, "db.txt"), parseDB},
		{filepath.Join(legacyDir, "db.zo"), parseLegacyDB},
	}
	for _, src := range sources {
		data, err := os.ReadFile(src.path)
		if err != nil {
			continue
		}
		entries, err := src.parse(data)
		if err == nil {
			return entries, src.path, nil
		}
		slog.Warn("frecency: could not parse zoxide database", "path", src.path, "error", err)
	}

	results, err := fallback()
	if errors.Is(err, exec.ErrNotFound) {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", fmt.Errorf("zoxide query: %w", err)
	}
	entries := make([]entry, 0, len(results))
	for _, r := range results {
		entries = append(entries, entry{path: r.Path, rank: max(r.Score, minRank), lastAccessed: now})
	}
	return entries, "zoxide query --list --score", nil
}

func zoxideDataDirs() (current, legacy string) {
	if dir := os.Getenv("_ZO_DATA_DIR"); dir != "" {
		return dir, dir
	}
	if runtime.GOOS == "windows" {
		dir := filepath.Join(os.Getenv("LOCALAPPDATA"), "zoxide")
		return dir, dir
	}
	current = filepath.Join(xdgDataHome(), "zoxide")
	if runtime.GOOS == "darwin" {
		home, _ := os.UserHomeDir()
		return current, filepath.Join(home, "Library", "Application Support", "zoxide")
	}
	return current, current
}

func parseLegacyDB(data []byte) ([]entry, error) {
	corrupted := errors.New("corrupted data")
	r := bytes.NewReader(data)
	var header struct {
		Version uint32
		Count   uint64
	}
	if err := binary.Read(r, binary.LittleEndian, &header); err != nil || header.Version != legacyVersion {
		return nil, corrupted
	}
	var entries []entry
	for range header.Count {
		var size uint64
		if err := binary.Read(r, binary.LittleEndian, &size); err != nil || size > uint64(r.Len()) {
			return nil, corrupted
		}
		path := make([]byte, size)
		if _, err := io.ReadFull(r, path); err != nil {
			return nil, corrupted
		}
		var tail struct {
			Rank         float64
			LastAccessed uint64
		}
		if err := binary.Read(r, binary.LittleEndian, &tail); err != nil {
			return nil, corrupted
		}
		entries = append(entries, entry{path: string(path), rank: tail.Rank, lastAccessed: int64(tail.LastAccessed)})
	}
	return entries, nil
}
