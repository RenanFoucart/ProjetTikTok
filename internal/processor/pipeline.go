package processor

import (
	"context"
	"fmt"

	"projettiktok/internal/store"
)

// Pipeline defines the interface for transforming collected media into TikTok-ready clips.
type Pipeline interface {
	Process(ctx context.Context, video *store.Video) (*store.Video, error)
}

// FFmpegPipeline is a stub that will eventually shell out to FFmpeg workflows.
type FFmpegPipeline struct {
	Repo store.VideoRepository
}

// Process mutates the Video record once the transformation is complete.
func (p *FFmpegPipeline) Process(ctx context.Context, video *store.Video) (*store.Video, error) {
	if video == nil {
		return nil, fmt.Errorf("video cannot be nil")
	}
	video.State = store.VideoStateProcessed
	if err := p.Repo.UpsertVideo(ctx, video); err != nil {
		return nil, err
	}
	return video, nil
}
