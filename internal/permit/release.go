package permit

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-156/internal/inspection"
	"github.com/wyw14/cry-156/internal/model"
)

type Issuer struct {
	registry *Registry
	now      func() time.Time
}

func NewIssuer(registry *Registry) *Issuer {
	return &Issuer{registry: registry, now: time.Now}
}

func (i *Issuer) Issue(operation model.Operation, evidence model.InspectionEvidence, window model.HoldoverWindow) (model.ReleasePermit, error) {
	if operation.State != model.StateHoldover {
		return model.ReleasePermit{}, errors.New("operation is not in holdover state")
	}
	if evidence.Contaminated {
		return model.ReleasePermit{}, errors.New("surface contamination remains")
	}
	if err := inspection.Validate(evidence, operation.Profile.RequiredZones); err != nil {
		return model.ReleasePermit{}, err
	}
	now := i.now().UTC()
	if !window.Active(now) {
		return model.ReleasePermit{}, errors.New("holdover window is not active")
	}
	permit := model.ReleasePermit{
		ID: uuid.NewString(), OperationID: operation.ID,
		IssuedAt: now, ExpiresAt: window.ExpiresAt,
	}
	if err := i.registry.Put(permit); err != nil {
		return model.ReleasePermit{}, err
	}
	return permit, nil
}

func (i *Issuer) Validate(operationID string) error {
	permit, ok := i.registry.Get(operationID)
	if !ok {
		return errors.New("release permit not found")
	}
	if !permit.Valid(i.now()) {
		return errors.New("release permit is no longer valid")
	}
	return nil
}
