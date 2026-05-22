package vector

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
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

func (s *QdrantStore) EnsureCollection(ctx context.Context, collection string, vectorSize int) error {
	if vectorSize <= 0 {
		return fmt.Errorf("vector size must be positive")
	}
	payload := map[string]any{
		"vectors": map[string]any{
			"size":     vectorSize,
			"distance": "Cosine",
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, fmt.Sprintf("%s/collections/%s", s.baseURL, collection), bytes.NewReader(body))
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
		return fmt.Errorf("qdrant ensure collection failed: %s", resp.Status)
	}
	return nil
}

func (s *QdrantStore) Upsert(ctx context.Context, collection string, points []Point) error {
	qpoints := make([]map[string]any, 0, len(points))
	for _, point := range points {
		payload := map[string]any{}
		for key, value := range point.Metadata {
			payload[key] = value
		}
		payload["content"] = point.Content
		payload["id"] = point.ID
		qpoints = append(qpoints, map[string]any{
			"id":      generateUUID(),
			"vector":  point.Vector,
			"payload": payload,
		})
	}
	payload := map[string]any{"points": qpoints}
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
		originalID, _ := item.Payload["id"].(string)
		if originalID == "" {
			originalID = item.ID
		}
		results = append(results, types.SearchResult{
			ID:       originalID,
			Score:    item.Score,
			Content:  content,
			Metadata: item.Payload,
		})
	}
	return results, nil
}

func generateUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return ""
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	value := hex.EncodeToString(b[:])
	return value[0:8] + "-" + value[8:12] + "-" + value[12:16] + "-" + value[16:20] + "-" + value[20:32]
}
