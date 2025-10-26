package publisher

import (
	"context"
	"fmt"

	"projettiktok/internal/store"
)

// Uploader abstracts TikTok publication (API or headless browser) and keeps audit logs.
type Uploader interface {
	Publish(ctx context.Context, video *store.Video) error
}

// TikTokPublisher is a stub for the concrete implementation.
type TikTokPublisher struct {
	Repo store.VideoRepository
}

// Publish updates the video state once the upload succeeds (placeholder logic).
func (p *TikTokPublisher) Publish(ctx context.Context, video *store.Video) error {
	if video == nil {
		return fmt.Errorf("video cannot be nil")
	}
	video.State = store.VideoStatePublished
	return p.Repo.UpsertVideo(ctx, video)
}
