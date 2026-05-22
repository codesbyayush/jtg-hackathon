package vector

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"ai-sre-platform/pkg/types"
)

type QdrantStore struct {
	baseURL string
	client  *http.Client
}

func NewQdrantStore(baseURL string) *QdrantStore {
	return &QdrantStore{
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *QdrantStore) Upsert(ctx context.Context, collection string, points []Point) error {
	payload := map[string]any{"points": points}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, fmt.Sprintf("%s/collections/%s/points?wait=true", s.baseURL, collection), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= http.StatusBadRequest {
		return fmt.Errorf("qdrant upsert failed: %s", resp.Status)
	}
	return nil
}

func (s *QdrantStore) Search(ctx context.Context, req SearchRequest) ([]types.SearchResult, error) {
	limit := req.Limit
	if limit <= 0 {
		limit = 5
	}
	payload := map[string]any{
		"vector":       req.Vector,
		"limit":        limit,
		"with_payload": true,
	}
	if len(req.Filter) > 0 {
		payload["filter"] = req.Filter
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/collections/%s/points/search", s.baseURL, req.Collection), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("qdrant search failed: %s", resp.Status)
	}

	var qr struct {
		Result []struct {
			ID      string         `json:"id"`
			Score   float32        `json:"score"`
			Payload map[string]any `json:"payload"`
		} `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&qr); err != nil {
		return nil, err
	}

	results := make([]types.SearchResult, 0, len(qr.Result))
	for _, item := range qr.Result {
		content, _ := item.Payload["content"].(string)
		results = append(results, types.SearchResult{
			ID:       item.ID,
			Score:    item.Score,
			Content:  content,
			Metadata: item.Payload,
		})
	}
	return results, nil
}
