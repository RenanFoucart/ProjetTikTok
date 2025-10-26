package store

import "context"

// VideoRepository abstracts persistence for metadata (typically Postgres).
type VideoRepository interface {
	UpsertVideo(ctx context.Context, video *Video) error
	GetVideo(ctx context.Context, id string) (*Video, error)
	ListVideos(ctx context.Context, filter VideoFilter) ([]*Video, error)
	UpdateState(ctx context.Context, id string, state VideoState, reason string) error
}

// ReviewRepository stores manual validation decisions for auditability.
type ReviewRepository interface {
	SaveDecision(ctx context.Context, decision ReviewDecision) error
	ListPending(ctx context.Context, limit int) ([]*Video, error)
}

// VideoFilter is used to list subsets of videos (e.g., pending review).
type VideoFilter struct {
	State    []VideoState
	Category []string
	Limit    int
	Offset   int
	OrderBy  string
}

// ObjectStore abstracts binary storage for large media files.
type ObjectStore interface {
	Put(ctx context.Context, pointer StoragePointer, data []byte) error
	SignURL(ctx context.Context, pointer StoragePointer) (string, error)
	Delete(ctx context.Context, pointer StoragePointer) error
}
