package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"ai-sre-platform/pkg/types"
	"ai-sre-platform/pkg/vector"
	"ai-sre-platform/services/rag-service/internal/app"
)

func TestMCPToolsList(t *testing.T) {
	handler := NewHandler(app.NewService(stubLLM{}, stubVector{})).Routes()
	reqBody := []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)

	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(reqBody))
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}
	var out struct {
		Result struct {
			Tools []struct {
				Name string `json:"name"`
			} `json:"tools"`
		} `json:"result"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&out); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(out.Result.Tools) != 1 || out.Result.Tools[0].Name != "incident_knowledge_search" {
		t.Fatalf("unexpected tools: %#v", out.Result.Tools)
	}
}

func TestMCPToolCallReturnsStructuredCitations(t *testing.T) {
	svc := app.NewService(stubLLM{}, stubVector{results: []types.SearchResult{{
		ID:      "chunk-1",
		Score:   0.9,
		Content: "Check saturation before restarting.",
		Metadata: map[string]any{
			"document_id": "doc-1",
			"title":       "API Runbook",
			"source_uri":  "https://docs.example.com/api",
			"type":        "runbook",
		},
	}}})
	handler := NewHandler(svc).Routes()
	reqBody := []byte(`{"jsonrpc":"2.0","id":"call-1","method":"tools/call","params":{"name":"incident_knowledge_search","arguments":{"query":"api latency","limit":1}}}`)

	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(reqBody))
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}
	var out struct {
		Result struct {
			StructuredContent struct {
				Results []types.SearchResult `json:"results"`
			} `json:"structuredContent"`
		} `json:"result"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&out); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(out.Result.StructuredContent.Results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(out.Result.StructuredContent.Results))
	}
	citation := out.Result.StructuredContent.Results[0].Citation
	if citation == nil || citation.SourceURI != "https://docs.example.com/api" {
		t.Fatalf("unexpected citation: %#v", citation)
	}
}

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
