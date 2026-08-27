package operation

import (
	"errors"

	"github.com/wyw14/cry-156/internal/model"
	"github.com/wyw14/cry-156/internal/spray"
)

func AttachPlan(store *Store, operationID string, plan model.SprayPlan) (model.Operation, error) {
	if plan.OperationID != operationID {
		return model.Operation{}, errors.New("spray plan belongs to another operation")
	}
	if err := plan.Validate(); err != nil {
		return model.Operation{}, err
	}
	return store.Update(operationID, func(operation *model.Operation) error {
		operation.Plan = plan.Clone()
		return nil
	})
}

func PreviewPlan(controller *spray.Controller, store *Store, operationID string, request spray.PreviewRequest) (model.SprayPlan, error) {
	operation, err := store.Get(operationID)
	if err != nil {
		return model.SprayPlan{}, err
	}
	if operation.State != model.StatePositioned && operation.State != model.StateSpraying {
		return model.SprayPlan{}, errors.New("operation cannot preview spray allocation in current state")
	}
	return controller.Preview(operationID, request)
}

func PlanCoverage(store *Store, operationID string) ([]model.SurfaceZone, error) {
	operation, err := store.Get(operationID)
	if err != nil {
		return nil, err
	}
	missing := spray.MissingCoverage(operation.Plan, operation.Profile)
	if len(missing) > 0 {
		return missing, errors.New("spray plan coverage is incomplete")
	}
	return spray.Coverage(operation.Plan), nil
}
