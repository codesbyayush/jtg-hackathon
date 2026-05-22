package llm

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
)

type GeminiProvider struct {
	apiKey string
	model  string
}

func NewGeminiProvider(apiKey, model string) *GeminiProvider {
	if model == "" {
		model = "gemini-1.5-flash"
	}
	return &GeminiProvider{apiKey: apiKey, model: model}
}

func (p *GeminiProvider) Embed(_ context.Context, input string) ([]float32, error) {
	// TODO: call Gemini embeddings API. This deterministic placeholder keeps the
	// rest of the platform testable without external credentials.
	sum := sha256.Sum256([]byte(input))
	vec := make([]float32, 16)
	for i := range vec {
		n := binary.BigEndian.Uint16(sum[(i*2)%len(sum):])
		vec[i] = float32(n) / 65535
	}
	return vec, nil
}

func (p *GeminiProvider) Generate(_ context.Context, systemPrompt string, messages []Message) (string, error) {
	// TODO: call Gemini generateContent with systemPrompt and messages.
	if len(messages) == 0 {
		return "No incident question was provided.", nil
	}
	return fmt.Sprintf("placeholder RCA from %s: %s", p.model, messages[len(messages)-1].Content), nil
}
