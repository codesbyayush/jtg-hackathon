package app

import (
	"context"
	"time"

	"ai-sre-platform/pkg/incident"
	"ai-sre-platform/pkg/types"
	"ai-sre-platform/services/ingestion-service/internal/ports"
)

type Service struct {
	incidents ports.IncidentRepository
	documents ports.DocumentRepository
	jobs      ports.EmbeddingJobEnqueuer
	signals   ports.SignalPublisher
	machine   incident.StateMachine
	timeline  incident.TimelineBuilder
}

func NewService(incidents ports.IncidentRepository, documents ports.DocumentRepository, jobs ports.EmbeddingJobEnqueuer, signals ports.SignalPublisher) *Service {
	return &Service{
		incidents: incidents,
		documents: documents,
		jobs:      jobs,
		signals:   signals,
		machine:   incident.NewStateMachine(),
		timeline:  incident.NewTimelineBuilder(),
	}
}

func (s *Service) IngestIncident(ctx context.Context, incident types.Incident) (types.Incident, error) {
	created, err := s.incidents.CreateIncident(ctx, incident)
	if err != nil {
		return types.Incident{}, err
	}
	if err := s.jobs.EnqueueIncident(ctx, created); err != nil {
		return types.Incident{}, err
	}
	return created, nil
}

func (s *Service) IngestDocument(ctx context.Context, document types.Document) (types.Document, error) {
	created, err := s.documents.CreateDocument(ctx, document)
	if err != nil {
		return types.Document{}, err
	}
	if err := s.jobs.EnqueueDocument(ctx, created); err != nil {
		return types.Document{}, err
	}
	return created, nil
}

func (s *Service) IntakeSignal(ctx context.Context, signal types.Signal) (types.OrchestrationDecision, error) {
	if signal.ReceivedAt.IsZero() {
		signal.ReceivedAt = time.Now()
	}
	state, err := s.machine.Transition("", incident.EventIntake)
	if err != nil {
		return types.OrchestrationDecision{}, err
	}

	entry := s.timeline.FromSignal(signal)
	decision := types.OrchestrationDecision{
		IncidentID: signal.IncidentID,
		State:      state,
		Timeline:   []types.TimelineEntry{entry},
	}
	if err := s.signals.PublishSignal(ctx, signal, decision); err != nil {
		return types.OrchestrationDecision{}, err
	}
	return decision, nil
}
