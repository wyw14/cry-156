package service

import (
	"context"
	"errors"

	"github.com/wyw14/cry-156/internal/model"
	"github.com/wyw14/cry-156/internal/operation"
	"github.com/wyw14/cry-156/internal/spray"
)

func (r *Runtime) CreateOperation(ctx context.Context, request operation.CreateRequest) (model.Operation, error) {
	return r.coordinator.Create(ctx, request)
}

func (r *Runtime) Operation(id string) (model.Operation, error) {
	return r.coordinator.Get(id)
}

func (r *Runtime) Operations() []model.Operation {
	return r.coordinator.List()
}

func (r *Runtime) PreviewSpray(id string, request spray.PreviewRequest) (model.SprayPlan, error) {
	return operation.PreviewPlan(r.spray, r.operations, id, request)
}

func (r *Runtime) EmergencyStop(id, reason string) (model.Operation, error) {
	operationValue, err := r.coordinator.EmergencyStop(id, reason)
	if err != nil {
		return model.Operation{}, err
	}
	_, _ = r.runoff.Close(operationValue, 0)
	return operationValue, nil
}

func (r *Runtime) SubscribeOperations(buffer int) operation.Subscription {
	return r.coordinator.Subscribe(buffer)
}

func (r *Runtime) VerifyCoverage(id string) ([]model.SurfaceZone, error) {
	zones, err := operation.PlanCoverage(r.operations, id)
	if err != nil && len(zones) == 0 {
		return nil, err
	}
	if len(zones) == 0 {
		return nil, errors.New("operation has no spray coverage")
	}
	return zones, err
}
