package trafix

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

type fakeClient struct {
	torrents      []Torrent
	trackers      map[string][]Tracker
	edits         []Change
	loginCalls    int
	torrentsCalls int
	trackersCalls int
}

func (c *fakeClient) Login(context.Context) error {
	c.loginCalls++
	return nil
}

func (c *fakeClient) Torrents(context.Context) ([]Torrent, error) {
	c.torrentsCalls++
	return c.torrents, nil
}

func (c *fakeClient) Trackers(_ context.Context, hash string) ([]Tracker, error) {
	c.trackersCalls++
	return c.trackers[hash], nil
}

func (c *fakeClient) EditTracker(_ context.Context, hash, originalURL, newURL string) error {
	c.edits = append(c.edits, Change{
		Hash:        hash,
		OriginalURL: originalURL,
		NewURL:      newURL,
	})
	return nil
}

func TestBuildPlanReplacesMatchingTrackerURLs(t *testing.T) {
	client := &fakeClient{
		torrents: []Torrent{{Hash: "abcdef1234567890", Name: "debian.iso"}},
		trackers: map[string][]Tracker{
			"abcdef1234567890": {
				{URL: "https://old.example/announce"},
				{URL: "https://other.example/announce"},
			},
		},
	}

	plan, err := BuildPlan(context.Background(), client, "old.example", "new.example")
	if err != nil {
		t.Fatal(err)
	}

	if len(plan.Changes) != 1 {
		t.Fatalf("expected one change, got %d", len(plan.Changes))
	}
	if got := plan.Changes[0].NewURL; got != "https://new.example/announce" {
		t.Fatalf("unexpected new URL: %s", got)
	}
	if plan.TorrentsScanned != 1 || plan.TrackersScanned != 2 {
		t.Fatalf("unexpected scan counts: %+v", plan)
	}
}

func TestBuildPlanReplacesPassthepopcornHTTPWithHTTPS(t *testing.T) {
	client := &fakeClient{
		torrents: []Torrent{{Hash: "ptphash", Name: "movie.mkv"}},
		trackers: map[string][]Tracker{
			"ptphash": {
				{URL: "http://please.passthepopcorn.me/announce.php?passkey=secret"},
			},
		},
	}

	plan, err := BuildPlan(
		context.Background(),
		client,
		"http://please.passthepopcorn.me",
		"https://please.passthepopcorn.me",
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(plan.Changes) != 1 {
		t.Fatalf("expected one change, got %d", len(plan.Changes))
	}
	change := plan.Changes[0]
	if change.OriginalURL != "http://please.passthepopcorn.me/announce.php?passkey=secret" {
		t.Fatalf("unexpected original URL: %s", change.OriginalURL)
	}
	if change.NewURL != "https://please.passthepopcorn.me/announce.php?passkey=secret" {
		t.Fatalf("unexpected new URL: %s", change.NewURL)
	}
}

func TestBuildPlanSkipsDuplicateNewURL(t *testing.T) {
	client := &fakeClient{
		torrents: []Torrent{{Hash: "hash", Name: "duplicate"}},
		trackers: map[string][]Tracker{
			"hash": {
				{URL: "https://old.example/announce"},
				{URL: "https://new.example/announce"},
			},
		},
	}

	plan, err := BuildPlan(context.Background(), client, "old.example", "new.example")
	if err != nil {
		t.Fatal(err)
	}

	if len(plan.Changes) != 0 {
		t.Fatalf("expected no changes, got %d", len(plan.Changes))
	}
	if len(plan.Skips) != 1 {
		t.Fatalf("expected one skip, got %d", len(plan.Skips))
	}
}

func TestRunDryRunDefaultsToNo(t *testing.T) {
	client := &fakeClient{
		torrents: []Torrent{{Hash: "hash", Name: "dry"}},
		trackers: map[string][]Tracker{
			"hash": {{URL: "udp://old.example:80/announce"}},
		},
	}

	var out strings.Builder
	err := Run(context.Background(), Options{
		Old:       "old.example",
		New:       "new.example",
		CachePath: testCachePath(t),
		In:        strings.NewReader("\n"),
		Out:       &out,
	}, client)
	if err != nil {
		t.Fatal(err)
	}

	if len(client.edits) != 0 {
		t.Fatalf("expected no edits in dry-run, got %d", len(client.edits))
	}
	if !strings.Contains(out.String(), "Apply these changes? [y/N]: ") {
		t.Fatalf("dry-run output missing confirmation prompt: %s", out.String())
	}
	if !strings.Contains(out.String(), "No changes applied.") {
		t.Fatalf("dry-run output missing default-no result: %s", out.String())
	}
}

func TestRunDryRunPromptYesEdits(t *testing.T) {
	client := &fakeClient{
		torrents: []Torrent{{Hash: "hash", Name: "dry-yes"}},
		trackers: map[string][]Tracker{
			"hash": {{URL: "udp://old.example:80/announce"}},
		},
	}

	var out strings.Builder
	err := Run(context.Background(), Options{
		Old:       "old.example",
		New:       "new.example",
		CachePath: testCachePath(t),
		In:        strings.NewReader("y\n"),
		Out:       &out,
	}, client)
	if err != nil {
		t.Fatal(err)
	}

	if len(client.edits) != 1 {
		t.Fatalf("expected one edit after confirmation, got %d", len(client.edits))
	}
	if client.edits[0].NewURL != "udp://new.example:80/announce" {
		t.Fatalf("unexpected edit: %+v", client.edits[0])
	}
	if !strings.Contains(out.String(), "Executing changes...") {
		t.Fatalf("dry-run output missing execution message: %s", out.String())
	}
	if !strings.Contains(out.String(), "Execution summary:") {
		t.Fatalf("output missing execution summary: %s", out.String())
	}
	if !strings.Contains(out.String(), "Attempted changes: 1") ||
		!strings.Contains(out.String(), "Applied changes: 1") ||
		!strings.Contains(out.String(), "Skipped: 0") {
		t.Fatalf("output missing execution summary counts: %s", out.String())
	}
}

func TestRunReportsTrackerScanProgress(t *testing.T) {
	client := &fakeClient{
		trackers: make(map[string][]Tracker),
	}
	for i := 0; i < 205; i++ {
		hash := fmt.Sprintf("hash-%03d", i)
		client.torrents = append(client.torrents, Torrent{Hash: hash, Name: hash})
		client.trackers[hash] = []Tracker{{URL: "udp://other.example:80/announce"}}
	}

	var out strings.Builder
	err := Run(context.Background(), Options{
		Old:       "old.example",
		New:       "new.example",
		CachePath: testCachePath(t),
		Out:       &out,
	}, client)
	if err != nil {
		t.Fatal(err)
	}

	output := out.String()
	for _, want := range []string{
		"Logging in to qBittorrent...",
		"Fetching torrent list...",
		"Torrents loaded: 205",
		"\rScanning trackers: 0/205 torrents",
		"\rScanning trackers: 100/205 torrents",
		"\rScanning trackers: 200/205 torrents",
		"\rScanning trackers: 205/205 torrents",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("output missing %q: %s", want, output)
		}
	}
	if strings.Contains(output, "\nScanning trackers:") {
		t.Fatalf("scan progress should update in-place instead of appending lines: %q", output)
	}
	if strings.Contains(output, "Tracker scan complete.") {
		t.Fatalf("scan progress should finish on the inline progress row: %q", output)
	}
}

func TestRunExecuteEdits(t *testing.T) {
	client := &fakeClient{
		torrents: []Torrent{{Hash: "hash", Name: "execute"}},
		trackers: map[string][]Tracker{
			"hash": {{URL: "udp://old.example:80/announce"}},
		},
	}

	var out strings.Builder
	err := Run(context.Background(), Options{
		Old:       "old.example",
		New:       "new.example",
		Execute:   true,
		CachePath: testCachePath(t),
		Out:       &out,
	}, client)
	if err != nil {
		t.Fatal(err)
	}

	if len(client.edits) != 1 {
		t.Fatalf("expected one edit, got %d", len(client.edits))
	}
	if client.edits[0].NewURL != "udp://new.example:80/announce" {
		t.Fatalf("unexpected edit: %+v", client.edits[0])
	}
	if !strings.Contains(out.String(), "Execution summary:") {
		t.Fatalf("output missing execution summary: %s", out.String())
	}
	if !strings.Contains(out.String(), "Attempted changes: 1") ||
		!strings.Contains(out.String(), "Applied changes: 1") ||
		!strings.Contains(out.String(), "Skipped: 0") {
		t.Fatalf("output missing execution summary counts: %s", out.String())
	}
}

func TestRunWritesCacheAfterFreshScan(t *testing.T) {
	cachePath := testCachePath(t)
	client := &fakeClient{
		torrents: []Torrent{{Hash: "hash", Name: "cache-write"}},
		trackers: map[string][]Tracker{
			"hash": {{URL: "udp://old.example:80/announce"}},
		},
	}

	var out strings.Builder
	err := Run(context.Background(), Options{
		Old:       "missing.example",
		New:       "new.example",
		CachePath: cachePath,
		Out:       &out,
	}, client)
	if err != nil {
		t.Fatal(err)
	}

	snapshot, err := LoadCache(cachePath)
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot) != 1 || snapshot[0].Hash != "hash" {
		t.Fatalf("unexpected cache snapshot: %+v", snapshot)
	}
	if got := snapshot[0].Trackers[0].URL; got != "udp://old.example:80/announce" {
		t.Fatalf("unexpected cached tracker URL: %s", got)
	}
	if !strings.Contains(out.String(), "Writing cache: "+cachePath) {
		t.Fatalf("output missing cache write message: %s", out.String())
	}
}

func TestRunCacheDryRunDoesNotScanOrLogin(t *testing.T) {
	cachePath := testCachePath(t)
	if err := SaveCache(cachePath, []TorrentSnapshot{{
		Hash: "hash",
		Name: "cached",
		Trackers: []Tracker{
			{URL: "udp://old.example:80/announce"},
		},
	}}); err != nil {
		t.Fatal(err)
	}

	client := &fakeClient{}
	var out strings.Builder
	err := Run(context.Background(), Options{
		Old:       "old.example",
		New:       "new.example",
		UseCache:  true,
		CachePath: cachePath,
		In:        strings.NewReader("\n"),
		Out:       &out,
	}, client)
	if err != nil {
		t.Fatal(err)
	}

	if client.loginCalls != 0 || client.torrentsCalls != 0 || client.trackersCalls != 0 {
		t.Fatalf("cache dry-run should not call qBittorrent, got login=%d torrents=%d trackers=%d", client.loginCalls, client.torrentsCalls, client.trackersCalls)
	}
	if !strings.Contains(out.String(), "Reading cache: "+cachePath) {
		t.Fatalf("output missing cache read message: %s", out.String())
	}
	if !strings.Contains(out.String(), "[DRY-RUN] cached (hash)") {
		t.Fatalf("output missing cached dry-run change: %s", out.String())
	}
}

func TestRunCacheExecuteUpdatesCacheWithoutScanning(t *testing.T) {
	cachePath := testCachePath(t)
	if err := SaveCache(cachePath, []TorrentSnapshot{{
		Hash: "hash",
		Name: "cached-execute",
		Trackers: []Tracker{
			{URL: "udp://old.example:80/announce"},
		},
	}}); err != nil {
		t.Fatal(err)
	}

	client := &fakeClient{}
	var out strings.Builder
	err := Run(context.Background(), Options{
		Old:       "old.example",
		New:       "new.example",
		Execute:   true,
		UseCache:  true,
		CachePath: cachePath,
		Out:       &out,
	}, client)
	if err != nil {
		t.Fatal(err)
	}

	if client.loginCalls != 1 {
		t.Fatalf("cache execute should login once, got %d", client.loginCalls)
	}
	if client.torrentsCalls != 0 || client.trackersCalls != 0 {
		t.Fatalf("cache execute should not scan qBittorrent, got torrents=%d trackers=%d", client.torrentsCalls, client.trackersCalls)
	}
	if len(client.edits) != 1 {
		t.Fatalf("expected one edit, got %d", len(client.edits))
	}

	snapshot, err := LoadCache(cachePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := snapshot[0].Trackers[0].URL; got != "udp://new.example:80/announce" {
		t.Fatalf("cache was not updated after execute, got %s", got)
	}
	if !strings.Contains(out.String(), "Cache updated: "+cachePath) {
		t.Fatalf("output missing cache update message: %s", out.String())
	}
}

func TestRunFreshExecuteUpdatesCache(t *testing.T) {
	cachePath := testCachePath(t)
	client := &fakeClient{
		torrents: []Torrent{{Hash: "hash", Name: "fresh-execute"}},
		trackers: map[string][]Tracker{
			"hash": {{URL: "udp://old.example:80/announce"}},
		},
	}

	err := Run(context.Background(), Options{
		Old:       "old.example",
		New:       "new.example",
		Execute:   true,
		CachePath: cachePath,
		Out:       &strings.Builder{},
	}, client)
	if err != nil {
		t.Fatal(err)
	}

	snapshot, err := LoadCache(cachePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := snapshot[0].Trackers[0].URL; got != "udp://new.example:80/announce" {
		t.Fatalf("cache was not updated after fresh execute, got %s", got)
	}
}

func testCachePath(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), cacheFileName)
}
