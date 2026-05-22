package vector

import (
	"context"
	"sort"
	"sync"

	"ai-sre-platform/pkg/types"
)

type MemoryStore struct {
	mu          sync.RWMutex
	collections map[string][]Point
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{collections: map[string][]Point{}}
}

func (s *MemoryStore) EnsureCollection(_ context.Context, collection string, _ int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.collections[collection]; !ok {
		s.collections[collection] = nil
	}
	return nil
}

func (s *MemoryStore) Upsert(_ context.Context, collection string, points []Point) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.collections[collection] = append(s.collections[collection], points...)
	return nil
}

func (s *MemoryStore) Search(_ context.Context, req SearchRequest) ([]types.SearchResult, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	points := append([]Point(nil), s.collections[req.Collection]...)
	sort.Slice(points, func(i, j int) bool {
		return dot(points[i].Vector, req.Vector) > dot(points[j].Vector, req.Vector)
	})

	limit := req.Limit
	if limit <= 0 || limit > len(points) {
		limit = len(points)
	}
	results := make([]types.SearchResult, 0, limit)
	for _, p := range points[:limit] {
		results = append(results, types.SearchResult{
			ID:       p.ID,
			Score:    dot(p.Vector, req.Vector),
			Content:  p.Content,
			Metadata: p.Metadata,
		})
	}
	return results, nil
}

func dot(a, b []float32) float32 {
	var score float32
	for i := 0; i < len(a) && i < len(b); i++ {
		score += a[i] * b[i]
	}
	return score
}
