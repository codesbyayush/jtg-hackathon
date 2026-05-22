package incident

import (
	"testing"

	"ai-sre-platform/pkg/types"
)

func TestStateMachineAllowsHappyPath(t *testing.T) {
	machine := NewStateMachine()

	state, err := machine.Transition("", EventIntake)
	if err != nil {
		t.Fatalf("intake transition: %v", err)
	}
	if state != types.IncidentStateNew {
		t.Fatalf("state = %q, want %q", state, types.IncidentStateNew)
	}

	state, err = machine.Transition(state, EventInvestigate)
	if err != nil {
		t.Fatalf("investigate transition: %v", err)
	}
	if state != types.IncidentStateInvestigating {
		t.Fatalf("state = %q, want %q", state, types.IncidentStateInvestigating)
	}

	state, err = machine.Transition(state, EventResolve)
	if err != nil {
		t.Fatalf("resolve transition: %v", err)
	}
	if state != types.IncidentStateResolved {
		t.Fatalf("state = %q, want %q", state, types.IncidentStateResolved)
	}
}

func TestStateMachineRejectsInvalidTransition(t *testing.T) {
	machine := NewStateMachine()

	if _, err := machine.Transition(types.IncidentStateNew, EventResolve); err == nil {
		t.Fatal("expected invalid transition error")
	}
}
