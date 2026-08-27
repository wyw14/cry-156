package model

import (
	"errors"
	"fmt"
	"time"
)

type OperationState string

const (
	StateRequested  OperationState = "requested"
	StatePositioned OperationState = "positioned"
	StateSpraying   OperationState = "spraying"
	StateInspecting OperationState = "inspecting"
	StateHoldover   OperationState = "holdover"
	StateReleased   OperationState = "released"
	StateStopped    OperationState = "stopped"
	StateFailed     OperationState = "failed"
)

var ErrInvalidTransition = errors.New("invalid operation transition")

func CanTransition(from, to OperationState) bool {
	allowed := map[OperationState]map[OperationState]bool{
		StateRequested:  {StatePositioned: true, StateStopped: true, StateFailed: true},
		StatePositioned: {StateSpraying: true, StateStopped: true, StateFailed: true},
		StateSpraying:   {StateInspecting: true, StateStopped: true, StateFailed: true},
		StateInspecting: {StateSpraying: true, StateHoldover: true, StateStopped: true, StateFailed: true},
		StateHoldover:   {StateInspecting: true, StateReleased: true, StateStopped: true, StateFailed: true},
		StateReleased:   {},
		StateStopped:    {},
		StateFailed:     {StateRequested: true, StateStopped: true},
	}
	return allowed[from][to]
}

type StateChange struct {
	OperationID string         `json:"operation_id"`
	From        OperationState `json:"from"`
	To          OperationState `json:"to"`
	Reason      string         `json:"reason"`
	At          time.Time      `json:"at"`
}

func NewStateChange(id string, from, to OperationState, reason string, at time.Time) (StateChange, error) {
	if id == "" {
		return StateChange{}, errors.New("operation id is required")
	}
	if !CanTransition(from, to) {
		return StateChange{}, fmt.Errorf("%w: %s to %s", ErrInvalidTransition, from, to)
	}
	if at.IsZero() {
		at = time.Now().UTC()
	}
	return StateChange{OperationID: id, From: from, To: to, Reason: reason, At: at}, nil
}

func TerminalState(state OperationState) bool {
	return state == StateReleased || state == StateStopped
}
