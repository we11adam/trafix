package trafix

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
)

type Options struct {
	Old       string
	New       string
	Execute   bool
	UseCache  bool
	CachePath string
	Language  Language
	In        io.Reader
	Out       io.Writer
}

type Torrent struct {
	Hash string
	Name string
}

type Tracker struct {
	URL string
}

type TorrentSnapshot struct {
	Hash     string    `json:"hash"`
	Name     string    `json:"name"`
	Trackers []Tracker `json:"trackers"`
}

type Client interface {
	Login(context.Context) error
	Torrents(context.Context) ([]Torrent, error)
	Trackers(context.Context, string) ([]Tracker, error)
	EditTracker(context.Context, string, string, string) error
}

type Change struct {
	Hash        string
	TorrentName string
	OriginalURL string
	NewURL      string
}

type Skip struct {
	Hash        string
	TorrentName string
	OriginalURL string
	NewURL      string
	Reason      string
}

type Plan struct {
	TorrentsScanned int
	TrackersScanned int
	Changes         []Change
	Skips           []Skip
}

type ExecutionStats struct {
	Attempted int
	Applied   int
	Skipped   int
}

const (
	duplicateTrackerReason = "duplicate_tracker"
	progressEveryTorrents  = 100
)

func Run(ctx context.Context, opts Options, client Client) error {
	out := opts.Out
	if out == nil {
		out = io.Discard
	}
	in := opts.In
	if in == nil {
		in = strings.NewReader("")
	}
	text := TextFor(opts.Language)
	cachePath := opts.CachePath
	if cachePath == "" {
		cachePath = DefaultCachePath(nil)
	}

	if opts.Old == "" {
		return errors.New(text.OldCannotBeEmpty)
	}

	var loggedIn bool
	var snapshot []TorrentSnapshot
	if opts.UseCache {
		fmt.Fprintf(out, "%s: %s\n", text.CacheRead, cachePath)
		cached, err := LoadCache(cachePath)
		if err != nil {
			return err
		}
		snapshot = cached
	} else {
		fmt.Fprintln(out, text.ProgressLogin)
		if err := client.Login(ctx); err != nil {
			return err
		}
		loggedIn = true

		cached, err := fetchTorrentSnapshot(ctx, client, text, out)
		if err != nil {
			return err
		}
		snapshot = cached

		fmt.Fprintf(out, "%s: %s\n", text.CacheWrite, cachePath)
		if err := SaveCache(cachePath, snapshot); err != nil {
			return err
		}
	}

	plan := buildPlanFromSnapshot(snapshot, opts.Old, opts.New)

	fmt.Fprintln(out)
	printPlan(out, plan, opts.Execute, text)

	if opts.Execute {
		return executePlan(ctx, out, client, plan, snapshot, cachePath, text, &loggedIn)
	}

	if len(plan.Changes) == 0 {
		fmt.Fprintln(out, "\n"+text.NoChangesToApply)
		return nil
	}

	confirmed, err := confirmExecution(in, out, text)
	if err != nil {
		return err
	}
	if !confirmed {
		fmt.Fprintln(out, text.NoChangesApplied)
		return nil
	}

	fmt.Fprintln(out, text.ExecutingChanges)
	return executePlan(ctx, out, client, plan, snapshot, cachePath, text, &loggedIn)
}

func printPlan(out io.Writer, plan Plan, execute bool, text Text) {
	mode := text.ModeDryRun
	if execute {
		mode = text.ModeExecute
	}

	fmt.Fprintf(out, "%s: %s\n", text.Mode, mode)
	fmt.Fprintf(out, "%s: %d\n", text.TorrentsScanned, plan.TorrentsScanned)
	fmt.Fprintf(out, "%s: %d\n", text.TrackersScanned, plan.TrackersScanned)
	fmt.Fprintf(out, "%s: %d\n", text.Changes, len(plan.Changes))
	if len(plan.Skips) > 0 {
		fmt.Fprintf(out, "%s: %d\n", text.Skipped, len(plan.Skips))
	}

	for _, skip := range plan.Skips {
		fmt.Fprintf(out, "\n[%s] %s (%s)\n", text.SkipLabel, displayTorrent(skip.TorrentName, text), shortHash(skip.Hash))
		fmt.Fprintf(out, "  %s\n", skipReasonText(skip.Reason, text))
		fmt.Fprintf(out, "  %s -> %s\n", skip.OriginalURL, skip.NewURL)
	}

	for _, change := range plan.Changes {
		label := text.DryRunLabel
		if execute {
			label = text.ExecuteLabel
		}
		fmt.Fprintf(out, "\n[%s] %s (%s)\n", label, displayTorrent(change.TorrentName, text), shortHash(change.Hash))
		fmt.Fprintf(out, "  %s -> %s\n", change.OriginalURL, change.NewURL)
	}
}

func confirmExecution(in io.Reader, out io.Writer, text Text) (bool, error) {
	fmt.Fprint(out, text.ConfirmPrompt)

	answer, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return false, err
	}

	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "y", "yes", "是", "确认", "执行":
		return true, nil
	default:
		return false, nil
	}
}

func executePlan(ctx context.Context, out io.Writer, client Client, plan Plan, snapshot []TorrentSnapshot, cachePath string, text Text, loggedIn *bool) error {
	if !*loggedIn && len(plan.Changes) > 0 {
		fmt.Fprintln(out, text.ProgressLogin)
		if err := client.Login(ctx); err != nil {
			return err
		}
		*loggedIn = true
	}

	if err := executeChanges(ctx, out, client, plan, text); err != nil {
		return err
	}

	applyChangesToSnapshot(snapshot, plan.Changes)
	if err := SaveCache(cachePath, snapshot); err != nil {
		return err
	}
	fmt.Fprintf(out, "%s: %s\n", text.CacheUpdated, cachePath)
	return nil
}

func executeChanges(ctx context.Context, out io.Writer, client Client, plan Plan, text Text) error {
	stats, err := applyChanges(ctx, out, client, plan, text)
	if err != nil {
		return err
	}
	printExecutionSummary(out, stats, text)
	return nil
}

func applyChanges(ctx context.Context, out io.Writer, client Client, plan Plan, text Text) (ExecutionStats, error) {
	stats := ExecutionStats{
		Attempted: len(plan.Changes),
		Skipped:   len(plan.Skips),
	}

	for _, change := range plan.Changes {
		if err := client.EditTracker(ctx, change.Hash, change.OriginalURL, change.NewURL); err != nil {
			return stats, fmt.Errorf("%s %s (%s): %w", text.EditTrackerError, displayTorrent(change.TorrentName, text), shortHash(change.Hash), err)
		}
		stats.Applied++
		fmt.Fprintf(out, "[%s] %s (%s)\n", text.DoneLabel, displayTorrent(change.TorrentName, text), shortHash(change.Hash))
	}
	return stats, nil
}

func printExecutionSummary(out io.Writer, stats ExecutionStats, text Text) {
	fmt.Fprintf(out, "\n%s:\n", text.ExecutionSummary)
	fmt.Fprintf(out, "%s: %d\n", text.AttemptedChanges, stats.Attempted)
	fmt.Fprintf(out, "%s: %d\n", text.AppliedChanges, stats.Applied)
	fmt.Fprintf(out, "%s: %d\n", text.Skipped, stats.Skipped)
}

func BuildPlan(ctx context.Context, client Client, oldValue, newValue string) (Plan, error) {
	snapshot, err := fetchTorrentSnapshot(ctx, client, TextFor(LanguageEnglish), io.Discard)
	if err != nil {
		return Plan{}, err
	}
	return buildPlanFromSnapshot(snapshot, oldValue, newValue), nil
}

func fetchTorrentSnapshot(ctx context.Context, client Client, text Text, progress io.Writer) ([]TorrentSnapshot, error) {
	fmt.Fprintln(progress, text.ProgressFetch)

	torrents, err := client.Torrents(ctx)
	if err != nil {
		return nil, err
	}

	fmt.Fprintf(progress, "%s: %d\n", text.ProgressLoaded, len(torrents))
	if len(torrents) > 0 {
		printScanProgress(progress, text, 0, len(torrents))
	}

	snapshot := make([]TorrentSnapshot, 0, len(torrents))
	for i, torrent := range torrents {
		trackers, err := client.Trackers(ctx, torrent.Hash)
		if err != nil {
			if len(torrents) > 0 {
				fmt.Fprintln(progress)
			}
			return nil, fmt.Errorf("%s %s (%s): %w", text.ListTrackersError, displayTorrent(torrent.Name, text), shortHash(torrent.Hash), err)
		}
		snapshot = append(snapshot, TorrentSnapshot{
			Hash:     torrent.Hash,
			Name:     torrent.Name,
			Trackers: trackers,
		})

		scanned := i + 1
		if shouldReportProgress(scanned, len(torrents)) {
			printScanProgress(progress, text, scanned, len(torrents))
		}
	}
	if len(torrents) > 0 {
		fmt.Fprintln(progress)
	}
	return snapshot, nil
}

func buildPlanFromSnapshot(snapshot []TorrentSnapshot, oldValue, newValue string) Plan {
	plan := Plan{TorrentsScanned: len(snapshot)}
	for _, torrent := range snapshot {
		plan.TrackersScanned += len(torrent.Trackers)

		existing := make(map[string]bool, len(torrent.Trackers))
		for _, tracker := range torrent.Trackers {
			if tracker.URL != "" {
				existing[tracker.URL] = true
			}
		}

		for _, tracker := range torrent.Trackers {
			if tracker.URL == "" || !strings.Contains(tracker.URL, oldValue) {
				continue
			}

			nextURL := strings.ReplaceAll(tracker.URL, oldValue, newValue)
			if nextURL == tracker.URL {
				continue
			}
			if existing[nextURL] {
				plan.Skips = append(plan.Skips, Skip{
					Hash:        torrent.Hash,
					TorrentName: torrent.Name,
					OriginalURL: tracker.URL,
					NewURL:      nextURL,
					Reason:      duplicateTrackerReason,
				})
				continue
			}

			plan.Changes = append(plan.Changes, Change{
				Hash:        torrent.Hash,
				TorrentName: torrent.Name,
				OriginalURL: tracker.URL,
				NewURL:      nextURL,
			})
			existing[nextURL] = true
		}
	}
	return plan
}

func printScanProgress(progress io.Writer, text Text, scanned, total int) {
	fmt.Fprintf(progress, "\r%s: %d/%d %s", text.ProgressScanning, scanned, total, text.ProgressUnit)
}

func shouldReportProgress(scanned, total int) bool {
	return scanned == total || scanned%progressEveryTorrents == 0
}

func applyChangesToSnapshot(snapshot []TorrentSnapshot, changes []Change) {
	changesByHash := make(map[string][]Change)
	for _, change := range changes {
		changesByHash[change.Hash] = append(changesByHash[change.Hash], change)
	}

	for i := range snapshot {
		changes := changesByHash[snapshot[i].Hash]
		if len(changes) == 0 {
			continue
		}

		for j := range snapshot[i].Trackers {
			for _, change := range changes {
				if snapshot[i].Trackers[j].URL == change.OriginalURL {
					snapshot[i].Trackers[j].URL = change.NewURL
					break
				}
			}
		}
	}
}

func skipReasonText(reason string, text Text) string {
	switch reason {
	case duplicateTrackerReason:
		return text.DuplicateTracker
	default:
		return reason
	}
}

func shortHash(hash string) string {
	if len(hash) <= 12 {
		return hash
	}
	return hash[:12]
}

func displayTorrent(name string, text Text) string {
	if name == "" {
		return text.UnnamedTorrent
	}
	return name
}
