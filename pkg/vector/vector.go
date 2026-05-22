package vector

import (
	"context"

	"ai-sre-platform/pkg/types"
)

type Point struct {
	ID       string         `json:"id"`
	Vector   []float32      `json:"vector"`
	Content  string         `json:"content"`
	Metadata map[string]any `json:"metadata,omitempty"`
}

type SearchRequest struct {
	Collection string         `json:"collection"`
	Vector     []float32      `json:"vector"`
	Limit      int            `json:"limit"`
	Filter     map[string]any `json:"filter,omitempty"`
}

type VectorStore interface {
	EnsureCollection(ctx context.Context, collection string, vectorSize int) error
	Upsert(ctx context.Context, collection string, points []Point) error
	Search(ctx context.Context, req SearchRequest) ([]types.SearchResult, error)
}
