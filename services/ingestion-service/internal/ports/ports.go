package ports

import (
	"context"

	"ai-sre-platform/pkg/types"
)

type IncidentRepository interface {
	CreateIncident(ctx context.Context, incident types.Incident) (types.Incident, error)
}

type DocumentRepository interface {
	CreateDocument(ctx context.Context, document types.Document) (types.Document, error)
}

type EmbeddingJobEnqueuer interface {
	EnqueueIncident(ctx context.Context, incident types.Incident) error
	EnqueueDocument(ctx context.Context, document types.Document) error
}

type SignalPublisher interface {
	PublishSignal(ctx context.Context, signal types.Signal, decision types.OrchestrationDecision) error
}

type Connector interface {
	Fetch(ctx context.Context, cursor string) ([]types.Document, string, error)
}
