package app

import (
	"context"
	"fmt"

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
	results, err := s.vector.Search(ctx, vector.SearchRequest{
		Collection: defaultString(req.Collection, DefaultCollection),
		Vector:     embedding,
		Limit:      req.Limit,
		Filter:     req.Filter,
	})
	if err != nil {
		return nil, err
	}
	for i := range results {
		if results[i].Citation == nil {
			results[i].Citation = citationFromMetadata(results[i].ID, results[i].Metadata)
		}
	}
	return results, nil
}

func defaultString(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func citationFromMetadata(id string, metadata map[string]any) *types.Citation {
	citation := &types.Citation{
		DocumentID: metadataString(metadata, "document_id", "documentID", "doc_id"),
		ChunkID:    metadataString(metadata, "chunk_id", "chunkID"),
		Title:      metadataString(metadata, "title"),
		SourceURI:  metadataString(metadata, "source_uri", "sourceURI", "url", "uri"),
		Service:    metadataString(metadata, "service"),
		System:     metadataString(metadata, "system"),
		Type:       metadataString(metadata, "type", "document_type", "documentType"),
		Metadata:   citationMetadata(metadata),
	}
	if citation.ChunkID == "" {
		citation.ChunkID = id
	}
	return citation
}

func citationMetadata(metadata map[string]any) map[string]any {
	out := map[string]any{}
	for key, value := range metadata {
		switch key {
		case "content", "id", "document_id", "documentID", "doc_id", "chunk_id", "chunkID", "title", "source_uri", "sourceURI", "url", "uri", "service", "system", "type", "document_type", "documentType":
			continue
		default:
			out[key] = value
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func metadataString(metadata map[string]any, keys ...string) string {
	for _, key := range keys {
		if value, ok := metadata[key]; ok {
			switch typed := value.(type) {
			case string:
				return typed
			case fmt.Stringer:
				return typed.String()
			}
		}
	}
	return ""
}
