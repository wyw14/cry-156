package service

import (
	"context"
	"errors"
	"time"

	"github.com/wyw14/cry-156/internal/fluid"
	"github.com/wyw14/cry-156/internal/inspection"
	"github.com/wyw14/cry-156/internal/model"
)

func (r *Runtime) SubmitInspection(operationID string, evidence model.InspectionEvidence, observation model.WeatherObservation) (model.Operation, error) {
	operationValue, err := r.operations.Get(operationID)
	if err != nil {
		return model.Operation{}, err
	}
	if operationValue.State != model.StateInspecting {
		return model.Operation{}, errors.New("operation is not ready for inspection")
	}
	if _, err := r.VerifyCoverage(operationID); err != nil {
		return model.Operation{}, err
	}
	evidence.OperationID = operationID
	if evidence.ObservedAt.IsZero() {
		evidence.ObservedAt = time.Now().UTC()
	}
	if err := r.inspections.Record(evidence, operationValue.Profile.RequiredZones); err != nil {
		return model.Operation{}, err
	}
	if evidence.Contaminated {
		_, _ = r.rechecks.Request(operationID, "surface contamination remains")
		return r.operations.Transition(operationID, model.StateSpraying, "repeat spray required")
	}
	commands := operationValue.Plan.OrderedCommands()
	if len(commands) == 0 {
		return model.Operation{}, errors.New("operation has no spray command")
	}
	command := commands[0]
	total := float64(command.FlowLPM)
	batch := fluid.Batch{
		OperationID: operationID, FluidType: command.FluidType,
		FluidLiters: total * float64(command.FluidPercent) / 100,
		WaterLiters: total * float64(100-command.FluidPercent) / 100,
		FlowLPM:     command.FlowLPM, MixedAt: time.Now().UTC(),
	}
	window, err := r.calculator.Window(operationID, batch, observation, time.Now().UTC())
	if err != nil {
		return model.Operation{}, err
	}
	clock, err := r.holdovers.Start(window)
	if err != nil {
		return model.Operation{}, err
	}
	go func() {
		if clock.Wait(context.Background()) == nil {
			_, _ = r.permits.Revoke(operationID, "holdover elapsed")
			r.holdovers.Expire(operationID)
		}
	}()
	return r.operations.Update(operationID, func(current *model.Operation) error {
		if !model.CanTransition(current.State, model.StateHoldover) {
			return model.ErrInvalidTransition
		}
		current.State = model.StateHoldover
		current.Inspection = evidence
		current.Holdover = window
		return nil
	})
}

func (r *Runtime) RequestRecheck(operationID, reason string) error {
	clock, err := r.holdovers.Get(operationID)
	if err != nil {
		return err
	}
	if _, err := clock.Pause(reason); err != nil {
		return err
	}
	_, err = r.rechecks.Request(operationID, reason)
	return err
}

func (r *Runtime) ResumeHoldover(operationID string, duration time.Duration) (model.HoldoverWindow, error) {
	clock, err := r.holdovers.Get(operationID)
	if err != nil {
		return model.HoldoverWindow{}, err
	}
	window, err := clock.Resume(duration)
	if err != nil {
		return model.HoldoverWindow{}, err
	}
	_, err = r.operations.Update(operationID, func(current *model.Operation) error {
		current.Holdover = window
		return nil
	})
	return window, err
}

func (r *Runtime) Holdovers() []model.HoldoverWindow {
	return r.holdovers.List()
}

func (r *Runtime) CompleteRecheck(operationID string, evidence model.InspectionEvidence, duration time.Duration) (model.HoldoverWindow, error) {
	item, err := r.rechecks.Complete(operationID, evidence)
	if err != nil {
		return model.HoldoverWindow{}, err
	}
	if item.Status != inspection.RecheckClear {
		return model.HoldoverWindow{}, errors.New("surface requires another spray pass")
	}
	return r.ResumeHoldover(operationID, duration)
}

func (r *Runtime) Inspections() []model.InspectionEvidence {
	return r.inspections.List()
}
