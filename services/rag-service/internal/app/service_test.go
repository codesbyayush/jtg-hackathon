package app

import (
	"context"
	"testing"

	"ai-sre-platform/pkg/types"
	"ai-sre-platform/pkg/vector"
)

type stubLLM struct{}

func (stubLLM) Embed(context.Context, string) ([]float32, error) {
	return []float32{1, 0}, nil
}

type stubVector struct {
	results []types.SearchResult
}

func (s stubVector) Upsert(context.Context, string, []vector.Point) error {
	return nil
}

func (s stubVector) Search(context.Context, vector.SearchRequest) ([]types.SearchResult, error) {
	return s.results, nil
}

func TestSearchAddsCitationFromMetadata(t *testing.T) {
	svc := NewService(stubLLM{}, stubVector{results: []types.SearchResult{{
		ID:      "chunk-1",
		Score:   0.9,
		Content: "Restart workers after draining traffic.",
		Metadata: map[string]any{
			"document_id": "doc-1",
			"title":       "Payments Runbook",
			"source_uri":  "https://docs.example.com/payments",
			"service":     "payments",
			"system":      "checkout",
			"type":        "runbook",
			"owner":       "sre",
		},
	}}})

	results, err := svc.Search(context.Background(), SearchRequest{Query: "payments errors"})
	if err != nil {
		t.Fatalf("Search returned error: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	citation := results[0].Citation
	if citation == nil {
		t.Fatal("expected citation")
	}
	if citation.DocumentID != "doc-1" || citation.ChunkID != "chunk-1" || citation.Title != "Payments Runbook" {
		t.Fatalf("unexpected citation: %#v", citation)
	}
	if citation.Metadata["owner"] != "sre" {
		t.Fatalf("expected citation metadata to retain owner, got %#v", citation.Metadata)
	}
}
