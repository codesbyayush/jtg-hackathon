package app

import (
	"context"

	"ai-sre-platform/pkg/types"
	"ai-sre-platform/pkg/vector"
	"ai-sre-platform/services/rag-service/internal/ports"
)

const DefaultCollection = "sre_knowledge"

type Service struct {
	llm    ports.LLMProvider
	vector ports.VectorStore
}

func NewService(llm ports.LLMProvider, vector ports.VectorStore) *Service {
	return &Service{llm: llm, vector: vector}
}

type IndexRequest struct {
	ID         string         `json:"id"`
	Collection string         `json:"collection,omitempty"`
	Content    string         `json:"content"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}

func (s *Service) Index(ctx context.Context, req IndexRequest) error {
	embedding, err := s.llm.Embed(ctx, req.Content)
	if err != nil {
		return err
	}
	collection := defaultString(req.Collection, DefaultCollection)
	return s.vector.Upsert(ctx, collection, []vector.Point{{
		ID:       req.ID,
		Vector:   embedding,
		Content:  req.Content,
		Metadata: req.Metadata,
	}})
}

type SearchRequest struct {
	Collection string         `json:"collection,omitempty"`
	Query      string         `json:"query"`
	Limit      int            `json:"limit,omitempty"`
	Filter     map[string]any `json:"filter,omitempty"`
}

func (s *Service) Search(ctx context.Context, req SearchRequest) ([]types.SearchResult, error) {
	embedding, err := s.llm.Embed(ctx, req.Query)
	if err != nil {
		return nil, err
	}
	return s.vector.Search(ctx, vector.SearchRequest{
		Collection: defaultString(req.Collection, DefaultCollection),
		Vector:     embedding,
		Limit:      req.Limit,
		Filter:     req.Filter,
	})
}

func defaultString(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
