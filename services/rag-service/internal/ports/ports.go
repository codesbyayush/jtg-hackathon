package ports

import (
	"context"

	"ai-sre-platform/pkg/types"
	"ai-sre-platform/pkg/vector"
)

type LLMProvider interface {
	Embed(ctx context.Context, input string) ([]float32, error)
}

type VectorStore interface {
	Upsert(ctx context.Context, collection string, points []vector.Point) error
	Search(ctx context.Context, req vector.SearchRequest) ([]types.SearchResult, error)
}
