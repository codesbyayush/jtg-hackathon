package incident

import (
	"fmt"
	"time"

	"ai-sre-platform/pkg/types"
)

type TimelineBuilder struct {
	clock func() time.Time
}

func NewTimelineBuilder() TimelineBuilder {
	return TimelineBuilder{clock: time.Now}
}

func (b TimelineBuilder) FromSignal(signal types.Signal) types.TimelineEntry {
	now := b.clock()
	occurredAt := signal.ObservedAt
	if occurredAt.IsZero() {
		occurredAt = signal.ReceivedAt
	}
	if occurredAt.IsZero() {
		occurredAt = now
	}

	return types.TimelineEntry{
		IncidentID: signal.IncidentID,
		Type:       "signal." + string(signal.Type),
		Summary:    fmt.Sprintf("%s: %s", signal.Source, signal.Title),
		Actor:      signal.Source,
		Data: map[string]any{
			"body":      signal.Body,
			"dedup_key": signal.DedupKey,
			"labels":    signal.Labels,
			"severity":  signal.Severity,
		},
		OccurredAt: occurredAt,
	}
}

func (b TimelineBuilder) FromToolResult(incidentID string, result types.ToolResult) types.TimelineEntry {
	return types.TimelineEntry{
		IncidentID: incidentID,
		Type:       "tool." + result.Tool + "." + result.Action,
		Summary:    fmt.Sprintf("%s.%s completed", result.Tool, result.Action),
		Actor:      "ai-service",
		Data:       result.Output,
		OccurredAt: b.clock(),
	}
}
