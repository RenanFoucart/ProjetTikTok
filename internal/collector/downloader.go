package collector

import (
	"context"
	"fmt"

	"projettiktok/internal/store"
)

// SourceCollector downloads raw media and stores metadata for downstream jobs.
type SourceCollector interface {
	Collect(ctx context.Context, category string) (*store.Video, error)
}

// Downloader orchestrates calls to yt-dlp/other scrapers. Implementation TBD.
type Downloader struct {
	Repo store.VideoRepository
}

// Collect is a placeholder that should wrap the actual download logic.
func (d *Downloader) Collect(ctx context.Context, category string) (*store.Video, error) {
	if d.Repo == nil {
		return nil, fmt.Errorf("video repository is required")
	}

	video := &store.Video{
		Category:  category,
		State:     store.VideoStateCollected,
		SourceURL: "https://example.com/source",
		Title:     "placeholder",
	}

	if err := d.Repo.UpsertVideo(ctx, video); err != nil {
		return nil, err
	}

	return video, nil
}
