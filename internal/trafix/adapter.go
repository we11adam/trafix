package trafix

import (
	"context"

	"trafix/internal/qbt"
)

var _ Client = (*qbtAdapter)(nil)

type qbtAdapter struct {
	*qbt.Client
}

func NewQBTAdapter(client *qbt.Client) Client {
	return &qbtAdapter{Client: client}
}

func (a *qbtAdapter) Torrents(ctx context.Context) ([]Torrent, error) {
	torrents, err := a.Client.Torrents(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Torrent, 0, len(torrents))
	for _, torrent := range torrents {
		out = append(out, Torrent{Hash: torrent.Hash, Name: torrent.Name})
	}
	return out, nil
}

func (a *qbtAdapter) Trackers(ctx context.Context, hash string) ([]Tracker, error) {
	trackers, err := a.Client.Trackers(ctx, hash)
	if err != nil {
		return nil, err
	}
	out := make([]Tracker, 0, len(trackers))
	for _, tracker := range trackers {
		out = append(out, Tracker{URL: tracker.URL})
	}
	return out, nil
}
