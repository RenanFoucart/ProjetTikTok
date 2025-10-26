package store

import "time"

// VideoState represents the lifecycle state of a video within the workflow.
type VideoState string

const (
	VideoStateCollected     VideoState = "collected"
	VideoStateProcessed     VideoState = "processed"
	VideoStatePendingReview VideoState = "pending_review"
	VideoStateApproved      VideoState = "approved"
	VideoStateRejected      VideoState = "rejected"
	VideoStatePublished     VideoState = "published"
)

// Video is the canonical record stored in Postgres and referenced by workers.
type Video struct {
	ID          string
	Category    string
	SourceURL   string
	Title       string
	Description string
	Score       float64
	State       VideoState
	StoragePath string
	Thumbnail   string
	Insights    map[string]any

	CollectedAt   time.Time
	UpdatedAt     time.Time
	ProcessedAt   *time.Time
	ApprovedAt    *time.Time
	PublishedAt   *time.Time
	LastError     string
	LastErrorCode string
}

// ReviewDecision captures manual validation metadata.
type ReviewDecision struct {
	VideoID    string
	Reviewer   string
	Approved   bool
	Notes      string
	DecidedAt  time.Time
	Category   string
	Confidence float64
}

// StoragePointer links a logical video to an object-store asset (S3, MinIO...).
type StoragePointer struct {
	VideoID string
	Path    string
	Bucket  string
	Size    int64
	Format  string
	ETag    string
}
