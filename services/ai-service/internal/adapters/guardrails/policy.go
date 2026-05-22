package guardrails

import (
	pkgguardrails "ai-sre-platform/pkg/guardrails"
	"ai-sre-platform/pkg/types"
	"ai-sre-platform/services/ai-service/internal/ports"
)

type StaticPolicy struct {
	policy pkgguardrails.StaticPolicy
}

func NewStaticPolicy() StaticPolicy {
	return StaticPolicy{policy: pkgguardrails.NewStaticPolicy()}
}

func (p StaticPolicy) Evaluate(req types.ToolRequest) ports.GuardrailDecision {
	decision := p.policy.Evaluate(req)
	return ports.GuardrailDecision{
		Allowed:  decision.Allowed,
		Approval: decision.Approval,
		Reason:   decision.Reason,
	}
}
