package types

import "time"

type Incident struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Severity    string    `json:"severity"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type IncidentEvent struct {
	ID         string         `json:"id"`
	IncidentID string         `json:"incident_id"`
	EventType  string         `json:"event_type"`
	Message    string         `json:"message"`
	Metadata   map[string]any `json:"metadata,omitempty"`
	OccurredAt time.Time      `json:"occurred_at"`
}

type Document struct {
	ID        string         `json:"id"`
	Source    string         `json:"source"`
	Title     string         `json:"title"`
	Content   string         `json:"content"`
	Metadata  map[string]any `json:"metadata,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
}

type SearchResult struct {
	ID       string         `json:"id"`
	Score    float32        `json:"score"`
	Content  string         `json:"content"`
	Metadata map[string]any `json:"metadata,omitempty"`
	Citation *Citation      `json:"citation,omitempty"`
}

type Citation struct {
	DocumentID string         `json:"document_id,omitempty"`
	ChunkID    string         `json:"chunk_id,omitempty"`
	Title      string         `json:"title,omitempty"`
	SourceURI  string         `json:"source_uri,omitempty"`
	Service    string         `json:"service,omitempty"`
	System     string         `json:"system,omitempty"`
	Type       string         `json:"type,omitempty"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}

type RCAAnswer struct {
	IncidentID string `json:"incident_id"`
	Answer     string `json:"answer"`
}

type IncidentState string

const (
	IncidentStateNew           IncidentState = "new"
	IncidentStateTriaged       IncidentState = "triaged"
	IncidentStateInvestigating IncidentState = "investigating"
	IncidentStateMitigating    IncidentState = "mitigating"
	IncidentStateResolved      IncidentState = "resolved"
	IncidentStateClosed        IncidentState = "closed"
)

type SignalType string

const (
	SignalTypeAlert  SignalType = "alert"
	SignalTypeLog    SignalType = "log"
	SignalTypeMetric SignalType = "metric"
	SignalTypeTrace  SignalType = "trace"
	SignalTypeChat   SignalType = "chat"
)

type Signal struct {
	ID         string         `json:"id,omitempty"`
	Type       SignalType     `json:"type"`
	Source     string         `json:"source"`
	DedupKey   string         `json:"dedup_key,omitempty"`
	IncidentID string         `json:"incident_id,omitempty"`
	Title      string         `json:"title"`
	Body       string         `json:"body"`
	Severity   string         `json:"severity,omitempty"`
	Labels     map[string]any `json:"labels,omitempty"`
	ObservedAt time.Time      `json:"observed_at,omitempty"`
	ReceivedAt time.Time      `json:"received_at,omitempty"`
}

type TimelineEntry struct {
	ID         string         `json:"id,omitempty"`
	IncidentID string         `json:"incident_id,omitempty"`
	Type       string         `json:"type"`
	Summary    string         `json:"summary"`
	Actor      string         `json:"actor"`
	Data       map[string]any `json:"data,omitempty"`
	OccurredAt time.Time      `json:"occurred_at"`
}

type ActionRisk string

const (
	ActionRiskLow      ActionRisk = "low"
	ActionRiskMedium   ActionRisk = "medium"
	ActionRiskHigh     ActionRisk = "high"
	ActionRiskCritical ActionRisk = "critical"
)

type ToolRequest struct {
	ID          string         `json:"id,omitempty"`
	IncidentID  string         `json:"incident_id"`
	Tool        string         `json:"tool"`
	Action      string         `json:"action"`
	Risk        ActionRisk     `json:"risk"`
	Input       map[string]any `json:"input,omitempty"`
	RequestedBy string         `json:"requested_by,omitempty"`
	Reason      string         `json:"reason,omitempty"`
}

type ToolResult struct {
	RequestID string         `json:"request_id,omitempty"`
	Tool      string         `json:"tool"`
	Action    string         `json:"action"`
	Output    map[string]any `json:"output,omitempty"`
}

type ApprovalStatus string

const (
	ApprovalStatusPending  ApprovalStatus = "pending"
	ApprovalStatusApproved ApprovalStatus = "approved"
	ApprovalStatusRejected ApprovalStatus = "rejected"
)

type ApprovalRequest struct {
	ID          string         `json:"id,omitempty"`
	IncidentID  string         `json:"incident_id"`
	ToolRequest ToolRequest    `json:"tool_request"`
	Status      ApprovalStatus `json:"status"`
	Reason      string         `json:"reason,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
}

type OrchestrationDecision struct {
	IncidentID        string            `json:"incident_id,omitempty"`
	State             IncidentState     `json:"state"`
	Timeline          []TimelineEntry   `json:"timeline"`
	ToolRequests      []ToolRequest     `json:"tool_requests,omitempty"`
	RequiredApprovals []ApprovalRequest `json:"required_approvals,omitempty"`
}
