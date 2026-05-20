package trafix

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultCachePathUsesHOME(t *testing.T) {
	home := t.TempDir()
	path := DefaultCachePath(func(name string) string {
		if name == "HOME" {
			return home
		}
		return ""
	})

	if path != filepath.Join(home, cacheFileName) {
		t.Fatalf("unexpected cache path: %s", path)
	}
}

func TestDefaultCachePathIgnoresTMP(t *testing.T) {
	home := t.TempDir()
	tmp := t.TempDir()
	path := DefaultCachePath(func(name string) string {
		if name == "HOME" {
			return home
		}
		if name == "TMPDIR" {
			return tmp
		}
		return ""
	})

	if path != filepath.Join(home, cacheFileName) {
		t.Fatalf("unexpected cache path: %s", path)
	}
}

func TestSaveCacheWritesUserOnlyPermissions(t *testing.T) {
	path := filepath.Join(t.TempDir(), cacheFileName)
	err := SaveCache(path, []TorrentSnapshot{{
		Hash: "hash",
		Name: "torrent",
		Trackers: []Tracker{
			{URL: "https://tracker.example/announce?passkey=secret"},
		},
	}})
	if err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("expected cache file mode 0600, got %o", got)
	}
}
