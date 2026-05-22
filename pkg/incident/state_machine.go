package incident

import (
	"fmt"

	"ai-sre-platform/pkg/types"
)

type Event string

const (
	EventIntake      Event = "intake"
	EventAcknowledge Event = "acknowledge"
	EventInvestigate Event = "investigate"
	EventMitigate    Event = "mitigate"
	EventResolve     Event = "resolve"
	EventClose       Event = "close"
	EventReopen      Event = "reopen"
)

type StateMachine struct {
	transitions map[types.IncidentState]map[Event]types.IncidentState
}

func NewStateMachine() StateMachine {
	return StateMachine{transitions: map[types.IncidentState]map[Event]types.IncidentState{
		"": {
			EventIntake: types.IncidentStateNew,
		},
		types.IncidentStateNew: {
			EventAcknowledge: types.IncidentStateTriaged,
			EventInvestigate: types.IncidentStateInvestigating,
			EventClose:       types.IncidentStateClosed,
		},
		types.IncidentStateTriaged: {
			EventInvestigate: types.IncidentStateInvestigating,
			EventMitigate:    types.IncidentStateMitigating,
			EventClose:       types.IncidentStateClosed,
		},
		types.IncidentStateInvestigating: {
			EventMitigate: types.IncidentStateMitigating,
			EventResolve:  types.IncidentStateResolved,
		},
		types.IncidentStateMitigating: {
			EventInvestigate: types.IncidentStateInvestigating,
			EventResolve:     types.IncidentStateResolved,
		},
		types.IncidentStateResolved: {
			EventClose:  types.IncidentStateClosed,
			EventReopen: types.IncidentStateInvestigating,
		},
		types.IncidentStateClosed: {
			EventReopen: types.IncidentStateInvestigating,
		},
	}}
}

func (m StateMachine) Transition(from types.IncidentState, event Event) (types.IncidentState, error) {
	next, ok := m.transitions[from][event]
	if !ok {
		return "", fmt.Errorf("incident transition %q from %q is not allowed", event, from)
	}
	return next, nil
}

func (m StateMachine) CanTransition(from types.IncidentState, event Event) bool {
	_, err := m.Transition(from, event)
	return err == nil
}
