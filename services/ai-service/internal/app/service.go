package app

import (
	"context"
	"fmt"
	"strings"

	"ai-sre-platform/pkg/incident"
	"ai-sre-platform/pkg/llm"
	"ai-sre-platform/pkg/types"
	"ai-sre-platform/services/ai-service/internal/ports"
)

type Service struct {
	incidents ports.IncidentRepository
	rag       ports.RAGClient
	llm       ports.LLMProvider
	tools     ports.ToolExecutor
	guardrail ports.GuardrailPolicy
	timeline  incident.TimelineBuilder
}

func NewService(incidents ports.IncidentRepository, rag ports.RAGClient, llm ports.LLMProvider, tools ports.ToolExecutor, guardrail ports.GuardrailPolicy) *Service {
	return &Service{
		incidents: incidents,
		rag:       rag,
		llm:       llm,
		tools:     tools,
		guardrail: guardrail,
		timeline:  incident.NewTimelineBuilder(),
	}
}

func (s *Service) AskIncident(ctx context.Context, incidentID, question string) (types.RCAAnswer, error) {
	incident, err := s.incidents.GetIncident(ctx, incidentID)
	if err != nil {
		return types.RCAAnswer{}, err
	}
	events, err := s.incidents.ListIncidentEvents(ctx, incidentID)
	if err != nil {
		return types.RCAAnswer{}, err
	}
	results, err := s.rag.Search(ctx, incident.Title+"\n"+question, 5)
	if err != nil {
		return types.RCAAnswer{}, err
	}

	contextBlock := compactContext(incident, events, results)
	answer, err := s.llm.Generate(ctx, "You are an SRE assistant. Produce concise root cause analysis with evidence and next actions.", []llm.Message{
		{Role: "user", Content: fmt.Sprintf("Incident context:\n%s\n\nQuestion: %s", contextBlock, question)},
	})
	if err != nil {
		return types.RCAAnswer{}, err
	}
	return types.RCAAnswer{IncidentID: incidentID, Answer: answer}, nil
}

func (s *Service) ProposeAction(ctx context.Context, req types.ToolRequest) (types.OrchestrationDecision, error) {
	decision := s.guardrail.Evaluate(req)
	if !decision.Allowed {
		out := types.OrchestrationDecision{
			IncidentID: req.IncidentID,
			State:      types.IncidentStateInvestigating,
			ToolRequests: []types.ToolRequest{
				req,
			},
		}
		if decision.Approval != nil {
			out.RequiredApprovals = []types.ApprovalRequest{*decision.Approval}
		}
		return out, nil
	}

	result, err := s.tools.Execute(ctx, req)
	if err != nil {
		return types.OrchestrationDecision{}, err
	}
	entry := s.timeline.FromToolResult(req.IncidentID, result)
	return types.OrchestrationDecision{
		IncidentID:   req.IncidentID,
		State:        types.IncidentStateInvestigating,
		Timeline:     []types.TimelineEntry{entry},
		ToolRequests: []types.ToolRequest{req},
	}, nil
}

func compactContext(incident types.Incident, events []types.IncidentEvent, results []types.SearchResult) string {
	// TODO: replace with token-aware summarization before sending context to LLM.
	var b strings.Builder
	fmt.Fprintf(&b, "Incident: %s\nSeverity: %s\nDescription: %s\n", incident.Title, incident.Severity, incident.Description)
	for _, event := range events {
		fmt.Fprintf(&b, "Event[%s]: %s\n", event.EventType, event.Message)
	}
	for _, result := range results {
		fmt.Fprintf(&b, "Knowledge[%s score=%.3f]: %s\n", result.ID, result.Score, result.Content)
	}
	return b.String()
}
