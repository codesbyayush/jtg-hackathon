package connectors

import (
	"context"
	"log/slog"

	"ai-sre-platform/pkg/types"
)

type NoopConnector struct{}

func (NoopConnector) Fetch(_ context.Context, _ string) ([]types.Document, string, error) {
	// TODO: implement integrations for PagerDuty, GitHub, Slack, Confluence, etc.
	return nil, "", nil
}

type LogEmbeddingQueue struct {
	logger *slog.Logger
}

func NewLogEmbeddingQueue(logger *slog.Logger) *LogEmbeddingQueue {
	return &LogEmbeddingQueue{logger: logger}
}

func (q *LogEmbeddingQueue) EnqueueIncident(_ context.Context, incident types.Incident) error {
	q.logger.Info("queued incident embedding job", "incident_id", incident.ID)
	return nil
}

func (q *LogEmbeddingQueue) EnqueueDocument(_ context.Context, document types.Document) error {
	q.logger.Info("queued document embedding job", "document_id", document.ID)
	return nil
}

type LogSignalPublisher struct {
	logger *slog.Logger
}

func NewLogSignalPublisher(logger *slog.Logger) *LogSignalPublisher {
	return &LogSignalPublisher{logger: logger}
}

func (p *LogSignalPublisher) PublishSignal(_ context.Context, signal types.Signal, decision types.OrchestrationDecision) error {
	p.logger.Info(
		"published live incident signal",
		"type", signal.Type,
		"source", signal.Source,
		"dedup_key", signal.DedupKey,
		"state", decision.State,
	)
	return nil
}
