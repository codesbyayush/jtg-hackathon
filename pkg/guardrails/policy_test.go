package guardrails

import (
	"testing"

	"ai-sre-platform/pkg/types"
)

func TestStaticPolicyAllowsLowRiskAction(t *testing.T) {
	policy := NewStaticPolicy()

	decision := policy.Evaluate(types.ToolRequest{
		IncidentID: "incident-1",
		Tool:       "observability",
		Action:     "query",
		Risk:       types.ActionRiskLow,
	})

	if !decision.Allowed {
		t.Fatalf("expected low risk action to be allowed: %s", decision.Reason)
	}
	if decision.Approval != nil {
		t.Fatal("expected no approval for low risk action")
	}
}

func TestStaticPolicyRequiresApprovalForHighRiskAction(t *testing.T) {
	policy := NewStaticPolicy()

	decision := policy.Evaluate(types.ToolRequest{
		IncidentID: "incident-1",
		Tool:       "runbook",
		Action:     "restart",
		Risk:       types.ActionRiskHigh,
	})

	if decision.Allowed {
		t.Fatal("expected high risk action to require approval")
	}
	if decision.Approval == nil {
		t.Fatal("expected approval request")
	}
	if decision.Approval.Status != types.ApprovalStatusPending {
		t.Fatalf("approval status = %q, want %q", decision.Approval.Status, types.ApprovalStatusPending)
	}
}
