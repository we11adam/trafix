package trafix

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const (
	cacheFileName = ".trafix.cache"
	cacheVersion  = 1
)

type cacheFile struct {
	Version  int               `json:"version"`
	SavedAt  time.Time         `json:"saved_at"`
	Torrents []TorrentSnapshot `json:"torrents"`
}

func DefaultCachePath(getenv func(string) string) string {
	if getenv == nil {
		getenv = os.Getenv
	}
	if home := getenv("HOME"); home != "" {
		return filepath.Join(home, cacheFileName)
	}
	home, err := os.UserHomeDir()
	if err == nil && home != "" {
		return filepath.Join(home, cacheFileName)
	}
	return cacheFileName
}

func LoadCache(path string) ([]TorrentSnapshot, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read cache %s: %w", path, err)
	}

	var file cacheFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("parse cache %s: %w", path, err)
	}
	if file.Version != cacheVersion {
		return nil, fmt.Errorf("unsupported cache version %d in %s", file.Version, path)
	}
	return file.Torrents, nil
}

func SaveCache(path string, snapshot []TorrentSnapshot) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create cache directory for %s: %w", path, err)
	}

	file := cacheFile{
		Version:  cacheVersion,
		SavedAt:  time.Now().UTC(),
		Torrents: snapshot,
	}
	data, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return fmt.Errorf("encode cache %s: %w", path, err)
	}
	data = append(data, '\n')

	tmpPath := path + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0o600); err != nil {
		return fmt.Errorf("write cache %s: %w", path, err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("replace cache %s: %w", path, err)
	}
	return nil
}
