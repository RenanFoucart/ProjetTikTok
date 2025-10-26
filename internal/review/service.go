package review

import (
	"context"
	"fmt"

	"projettiktok/internal/store"
)

// Service encapsulates manual validation logic.
type Service struct {
	Videos  store.VideoRepository
	Reviews store.ReviewRepository
}

// ListPending pulls videos awaiting a human decision.
func (s *Service) ListPending(ctx context.Context, limit int) ([]*store.Video, error) {
	if s.Reviews == nil || s.Videos == nil {
		return nil, fmt.Errorf("review service requires repositories")
	}
	return s.Reviews.ListPending(ctx, limit)
}

// Approve marks the video as approved and records the decision.
func (s *Service) Approve(ctx context.Context, videoID, reviewer, notes string) error {
	video, err := s.Videos.GetVideo(ctx, videoID)
	if err != nil {
		return err
	}
	video.State = store.VideoStateApproved
	if err := s.Videos.UpsertVideo(ctx, video); err != nil {
		return err
	}
	return s.Reviews.SaveDecision(ctx, store.ReviewDecision{
		VideoID:  videoID,
		Reviewer: reviewer,
		Approved: true,
		Notes:    notes,
	})
}

// Reject moves the video back for rework or deletion.
func (s *Service) Reject(ctx context.Context, videoID, reviewer, notes string) error {
	video, err := s.Videos.GetVideo(ctx, videoID)
	if err != nil {
		return err
	}
	video.State = store.VideoStateRejected
	if err := s.Videos.UpsertVideo(ctx, video); err != nil {
		return err
	}
	return s.Reviews.SaveDecision(ctx, store.ReviewDecision{
		VideoID:  videoID,
		Reviewer: reviewer,
		Notes:    notes,
	})
}
