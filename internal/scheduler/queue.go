package scheduler

import (
	"context"
	"time"
)

// Job represents a unit of work that flows through the pipeline.
type Job struct {
	Type      string
	VideoID   string
	Category  string
	RunAt     time.Time
	Attempt   int
	MaxRetry  int
	Payload   map[string]any
	CreatedAt time.Time
}

// Queue abstracts Redis/Asynq or any other background job system.
type Queue interface {
	Enqueue(ctx context.Context, job Job) error
	Dequeue(ctx context.Context) (Job, error)
}

// Planner decides which job to enqueue next (collector vs processor vs publisher).
type Planner interface {
	ScheduleCollection(ctx context.Context, category string) error
	ScheduleProcessing(ctx context.Context, videoID string) error
	SchedulePublication(ctx context.Context, videoID string) error
}
