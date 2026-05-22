package ports

import (
	"context"

	"ai-sre-platform/pkg/llm"
	"ai-sre-platform/pkg/types"
)

type IncidentRepository interface {
	GetIncident(ctx context.Context, id string) (types.Incident, error)
	ListIncidentEvents(ctx context.Context, incidentID string) ([]types.IncidentEvent, error)
}

type RAGClient interface {
	Search(ctx context.Context, query string, limit int) ([]types.SearchResult, error)
}

type LLMProvider interface {
	Generate(ctx context.Context, systemPrompt string, messages []llm.Message) (string, error)
}

type ToolExecutor interface {
	Execute(ctx context.Context, req types.ToolRequest) (types.ToolResult, error)
}

type GuardrailPolicy interface {
	Evaluate(req types.ToolRequest) GuardrailDecision
}

type GuardrailDecision struct {
	Allowed  bool
	Approval *types.ApprovalRequest
	Reason   string
}
