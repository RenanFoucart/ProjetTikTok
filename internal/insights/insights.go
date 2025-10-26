package insights

import (
	"context"
	"sort"
)

// CategoryScore holds aggregated performance for a niche.
type CategoryScore struct {
	Category        string
	ViewRate        float64
	CompletionRate  float64
	RevenuePerView  float64
	CompositeScore  float64
	SampleSize      int
	TrendingKeyword string
}

// Service computes and persists the best performing categories.
type Service interface {
	TopCategories(ctx context.Context, limit int) ([]CategoryScore, error)
	UpdateScores(ctx context.Context) error
}

// InMemoryService is a placeholder that returns deterministic sample data.
type InMemoryService struct{}

// TopCategories currently returns a canned list until analytics is wired up.
func (s *InMemoryService) TopCategories(ctx context.Context, limit int) ([]CategoryScore, error) {
	data := []CategoryScore{
		{Category: "fails", CompositeScore: 0.91, SampleSize: 120},
		{Category: "diy", CompositeScore: 0.87, SampleSize: 60},
		{Category: "tech", CompositeScore: 0.75, SampleSize: 48},
	}
	sort.Slice(data, func(i, j int) bool {
		return data[i].CompositeScore > data[j].CompositeScore
	})
	if limit > 0 && limit < len(data) {
		data = data[:limit]
	}
	return data, nil
}

// UpdateScores will later crunch metrics from Postgres or a warehouse.
func (s *InMemoryService) UpdateScores(ctx context.Context) error {
	return nil
}
