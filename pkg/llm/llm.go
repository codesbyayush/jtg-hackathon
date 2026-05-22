package llm

import "context"

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type LLMProvider interface {
	Embed(ctx context.Context, input string) ([]float32, error)
	Generate(ctx context.Context, systemPrompt string, messages []Message) (string, error)
}
