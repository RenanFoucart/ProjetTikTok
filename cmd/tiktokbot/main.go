package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"projettiktok/internal/collector"
	"projettiktok/internal/config"
	"projettiktok/internal/insights"
	"projettiktok/internal/logging"
	"projettiktok/internal/processor"
	"projettiktok/internal/publisher"
	"projettiktok/internal/review"
	"projettiktok/internal/store"
)

func main() {
	if err := newRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	logger := logging.Logger()
	v := viper.New()
	runtime := &appRuntime{log: logger}

	root := &cobra.Command{
		Use:   "tiktokbot",
		Short: "Pipeline CLI for collecting, processing, reviewing and publishing TikTok videos",
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if runtime.cfg != nil {
				return nil
			}
			cfg, err := config.LoadWith(v)
			if err != nil {
				return err
			}
			if err := runtime.bootstrap(cfg); err != nil {
				return err
			}
			return nil
		},
	}

	root.PersistentFlags().String("postgres-url", "", "Postgres connection string")
	root.PersistentFlags().String("redis-url", "", "Redis connection string")
	root.PersistentFlags().String("s3-endpoint", "", "S3/MinIO endpoint")
	root.PersistentFlags().String("s3-bucket", "", "Bucket for processed assets")
	root.PersistentFlags().String("ffmpeg-path", "ffmpeg", "Path to ffmpeg binary")
	root.PersistentFlags().String("ytdlp-path", "yt-dlp", "Path to yt-dlp binary")
	root.PersistentFlags().String("default-category", "general", "Fallback category for collection")
	root.PersistentFlags().String("review-user", "owner", "Reviewer name recorded in approvals")

	_ = v.BindPFlag("postgres_url", root.PersistentFlags().Lookup("postgres-url"))
	_ = v.BindPFlag("redis_url", root.PersistentFlags().Lookup("redis-url"))
	_ = v.BindPFlag("s3_endpoint", root.PersistentFlags().Lookup("s3-endpoint"))
	_ = v.BindPFlag("s3_bucket", root.PersistentFlags().Lookup("s3-bucket"))
	_ = v.BindPFlag("ffmpeg_path", root.PersistentFlags().Lookup("ffmpeg-path"))
	_ = v.BindPFlag("ytdlp_path", root.PersistentFlags().Lookup("ytdlp-path"))
	_ = v.BindPFlag("default_category", root.PersistentFlags().Lookup("default-category"))
	_ = v.BindPFlag("review_user", root.PersistentFlags().Lookup("review-user"))

	root.AddCommand(
		newCollectCmd(runtime),
		newProcessCmd(runtime),
		newPublishCmd(runtime),
		newRunCmd(runtime),
		newReviewCmd(runtime),
		newInsightsCmd(runtime),
	)

	return root
}

type appRuntime struct {
	cfg       *config.Config
	log       interface{ Info().Msgf(string, ...any); Error().Err(error).Msg(string) }
	repo      *memoryRepo
	collector collector.SourceCollector
	processor processor.Pipeline
	publisher publisher.Uploader
	review    *review.Service
	insights  insights.Service
}

func (a *appRuntime) bootstrap(cfg *config.Config) error {
	a.cfg = cfg
	a.repo = newMemoryRepo()
	a.collector = &collector.Downloader{Repo: a.repo}
	a.processor = &processor.FFmpegPipeline{Repo: a.repo}
	a.publisher = &publisher.TikTokPublisher{Repo: a.repo}
	a.review = &review.Service{
		Videos:  a.repo,
		Reviews: a.repo,
	}
	a.insights = &insights.InMemoryService{}
	return nil
}

func newCollectCmd(app *appRuntime) *cobra.Command {
	var category string
	cmd := &cobra.Command{
		Use:   "collect",
		Short: "Collect raw videos for the highest scoring categories",
		RunE: func(cmd *cobra.Command, args []string) error {
			if category == "" {
				category = app.cfg.DefaultCategory
			}
			video, err := app.collector.Collect(cmd.Context(), category)
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Collected video %s in category %s\n", video.ID, video.Category)
			return nil
		},
	}
	cmd.Flags().StringVar(&category, "category", "", "Category to target for collection")
	return cmd
}

func newProcessCmd(app *appRuntime) *cobra.Command {
	var videoID string
	cmd := &cobra.Command{
		Use:   "process",
		Short: "Run the FFmpeg pipeline for a collected video",
		RunE: func(cmd *cobra.Command, args []string) error {
			if videoID == "" {
				return fmt.Errorf("--video-id is required")
			}
			video, err := app.repo.GetVideo(cmd.Context(), videoID)
			if err != nil {
				return err
			}
			if _, err := app.processor.Process(cmd.Context(), video); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Processed video %s\n", videoID)
			return nil
		},
	}
	cmd.Flags().StringVar(&videoID, "video-id", "", "ID of the video to process")
	return cmd
}

func newPublishCmd(app *appRuntime) *cobra.Command {
	var videoID string
	cmd := &cobra.Command{
		Use:   "publish",
		Short: "Publish an approved video on TikTok",
		RunE: func(cmd *cobra.Command, args []string) error {
			if videoID == "" {
				return fmt.Errorf("--video-id is required")
			}
			video, err := app.repo.GetVideo(cmd.Context(), videoID)
			if err != nil {
				return err
			}
			if video.State != store.VideoStateApproved {
				return fmt.Errorf("video %s must be approved before publishing (current state: %s)", videoID, video.State)
			}
			if err := app.publisher.Publish(cmd.Context(), video); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Published video %s\n", videoID)
			return nil
		},
	}
	cmd.Flags().StringVar(&videoID, "video-id", "", "ID of the video to publish")
	return cmd
}

func newRunCmd(app *appRuntime) *cobra.Command {
	var category string
	cmd := &cobra.Command{
		Use:   "run",
		Short: "Collect + process a video and move it to manual review",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			if category == "" {
				category = app.cfg.DefaultCategory
			}
			video, err := app.collector.Collect(ctx, category)
			if err != nil {
				return err
			}
			if _, err := app.processor.Process(ctx, video); err != nil {
				return err
			}
			video.State = store.VideoStatePendingReview
			if err := app.repo.UpsertVideo(ctx, video); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Video %s ready for review\n", video.ID)
			return nil
		},
	}
	cmd.Flags().StringVar(&category, "category", "", "Category to target for collection")
	return cmd
}

func newReviewCmd(app *appRuntime) *cobra.Command {
	reviewCmd := &cobra.Command{
		Use:   "review",
		Short: "Manual validation workflow",
	}

	var limit int
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List pending videos awaiting approval",
		RunE: func(cmd *cobra.Command, args []string) error {
			videos, err := app.review.ListPending(cmd.Context(), limit)
			if err != nil {
				return err
			}
			if len(videos) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "No videos pending review")
				return nil
			}
			for _, v := range videos {
				fmt.Fprintf(cmd.OutOrStdout(), "- %s | category=%s | title=%s | state=%s\n", v.ID, v.Category, v.Title, v.State)
			}
			return nil
		},
	}
	listCmd.Flags().IntVar(&limit, "limit", 20, "Max videos to return")

	var notes string
	approveCmd := &cobra.Command{
		Use:   "approve <video-id>",
		Short: "Approve a video for publication",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return app.review.Approve(cmd.Context(), args[0], app.cfg.ReviewUser, notes)
		},
	}
	approveCmd.Flags().StringVar(&notes, "notes", "", "Optional reviewer notes")

	rejectCmd := &cobra.Command{
		Use:   "reject <video-id>",
		Short: "Reject a video and send it back for iteration",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return app.review.Reject(cmd.Context(), args[0], app.cfg.ReviewUser, notes)
		},
	}
	rejectCmd.Flags().StringVar(&notes, "notes", "", "Optional reviewer notes")

	reviewCmd.AddCommand(listCmd, approveCmd, rejectCmd)
	return reviewCmd
}

func newInsightsCmd(app *appRuntime) *cobra.Command {
	var limit int
	cmd := &cobra.Command{
		Use:   "insights",
		Short: "Show best-performing categories",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := context.WithTimeout(cmd.Context(), 2*time.Second)
			defer cancel()
			scores, err := app.insights.TopCategories(ctx, limit)
			if err != nil {
				return err
			}
			for _, s := range scores {
				fmt.Fprintf(cmd.OutOrStdout(), "%s | score=%.2f | views=%d\n", s.Category, s.CompositeScore, s.SampleSize)
			}
			return nil
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 3, "Number of categories to show")
	return cmd
}

// --- Memory repositories for local testing ----------------------------------------------------

type memoryRepo struct {
	videos    map[string]*store.Video
	decisions []store.ReviewDecision
}

func newMemoryRepo() *memoryRepo {
	return &memoryRepo{
		videos: make(map[string]*store.Video),
	}
}

func (m *memoryRepo) UpsertVideo(ctx context.Context, video *store.Video) error {
	if video.ID == "" {
		video.ID = fmt.Sprintf("vid_%d", len(m.videos)+1)
	}
	video.UpdatedAt = time.Now()
	if _, ok := m.videos[video.ID]; !ok {
		video.CollectedAt = time.Now()
	}
	m.videos[video.ID] = video
	return nil
}

func (m *memoryRepo) GetVideo(ctx context.Context, id string) (*store.Video, error) {
	video, ok := m.videos[id]
	if !ok {
		return nil, fmt.Errorf("video %s not found", id)
	}
	return video, nil
}

func (m *memoryRepo) ListVideos(ctx context.Context, filter store.VideoFilter) ([]*store.Video, error) {
	var result []*store.Video
	for _, v := range m.videos {
		if len(filter.State) > 0 && !stateIn(v.State, filter.State) {
			continue
		}
		result = append(result, v)
	}
	return result, nil
}

func (m *memoryRepo) UpdateState(ctx context.Context, id string, state store.VideoState, reason string) error {
	video, ok := m.videos[id]
	if !ok {
		return fmt.Errorf("video %s not found", id)
	}
	video.State = state
	video.LastError = reason
	return nil
}

func (m *memoryRepo) SaveDecision(ctx context.Context, decision store.ReviewDecision) error {
	if decision.DecidedAt.IsZero() {
		decision.DecidedAt = time.Now()
	}
	m.decisions = append(m.decisions, decision)
	return nil
}

func (m *memoryRepo) ListPending(ctx context.Context, limit int) ([]*store.Video, error) {
	if limit <= 0 {
		limit = 20
	}
	var result []*store.Video
	for _, v := range m.videos {
		if v.State == store.VideoStatePendingReview || v.State == store.VideoStateProcessed {
			result = append(result, v)
			if len(result) >= limit {
				break
			}
		}
	}
	return result, nil
}

func stateIn(state store.VideoState, states []store.VideoState) bool {
	for _, s := range states {
		if s == state {
			return true
		}
	}
	return false
}
