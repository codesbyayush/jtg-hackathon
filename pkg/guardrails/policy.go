package guardrails

import (
	"time"

	"ai-sre-platform/pkg/types"
)

type Decision struct {
	Allowed  bool
	Approval *types.ApprovalRequest
	Reason   string
}

type Policy interface {
	Evaluate(req types.ToolRequest) Decision
}

type StaticPolicy struct {
	requireApproval map[types.ActionRisk]bool
	denyActions     map[string]bool
}

func NewStaticPolicy() StaticPolicy {
	return StaticPolicy{
		requireApproval: map[types.ActionRisk]bool{
			types.ActionRiskHigh:     true,
			types.ActionRiskCritical: true,
		},
		denyActions: map[string]bool{},
	}
}

func (p StaticPolicy) Evaluate(req types.ToolRequest) Decision {
	key := req.Tool + "." + req.Action
	if p.denyActions[key] {
		return Decision{Allowed: false, Reason: "action is denied by policy"}
	}
	if p.requireApproval[req.Risk] {
		approval := types.ApprovalRequest{
			IncidentID:  req.IncidentID,
			ToolRequest: req,
			Status:      types.ApprovalStatusPending,
			Reason:      "risk level requires human approval",
			CreatedAt:   time.Now(),
		}
		return Decision{Allowed: false, Approval: &approval, Reason: approval.Reason}
	}
	return Decision{Allowed: true}
}
