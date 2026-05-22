package llm

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type GeminiProvider struct {
	apiKey         string
	model          string
	embeddingModel string
	embeddingDims  int
	client         *http.Client
}

func NewGeminiProvider(apiKey, model string) *GeminiProvider {
	if model == "" {
		model = "gemini-1.5-flash"
	}
	return &GeminiProvider{
		apiKey:         apiKey,
		model:          model,
		embeddingModel: "gemini-embedding-2",
		embeddingDims:  768,
		client:         &http.Client{Timeout: 20 * time.Second},
	}
}

func NewGeminiProviderWithEmbedding(apiKey, model, embeddingModel string, embeddingDims int) *GeminiProvider {
	p := NewGeminiProvider(apiKey, model)
	if embeddingModel != "" {
		p.embeddingModel = strings.TrimPrefix(embeddingModel, "models/")
	}
	if embeddingDims > 0 {
		p.embeddingDims = embeddingDims
	}
	return p
}

func (p *GeminiProvider) Embed(ctx context.Context, input string) ([]float32, error) {
	if p.apiKey == "" {
		return deterministicEmbedding(input, p.embeddingDims), nil
	}

	body, err := json.Marshal(map[string]any{
		"content": map[string]any{
			"parts": []map[string]string{{"text": input}},
		},
		"output_dimensionality": p.embeddingDims,
	})
	if err != nil {
		return nil, err
	}
	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:embedContent", p.embeddingModel)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", p.apiKey)

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("gemini embedding failed: %s", resp.Status)
	}

	var out struct {
		Embedding struct {
			Values []float32 `json:"values"`
		} `json:"embedding"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out.Embedding.Values, nil
}

func deterministicEmbedding(input string, dimensions int) []float32 {
	if dimensions <= 0 {
		dimensions = 768
	}
	sum := sha256.Sum256([]byte(input))
	vec := make([]float32, dimensions)
	for i := range vec {
		n := binary.BigEndian.Uint16(sum[(i*2)%len(sum):])
		vec[i] = float32(n) / 65535
	}
	return vec
}

func (p *GeminiProvider) Generate(_ context.Context, systemPrompt string, messages []Message) (string, error) {
	// TODO: call Gemini generateContent with systemPrompt and messages.
	if len(messages) == 0 {
		return "No incident question was provided.", nil
	}
	return fmt.Sprintf("placeholder RCA from %s: %s", p.model, messages[len(messages)-1].Content), nil
}
