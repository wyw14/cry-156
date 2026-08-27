package service

import (
	"errors"
	"time"

	"github.com/wyw14/cry-156/internal/model"
	"github.com/wyw14/cry-156/internal/runoff"
)

func (r *Runtime) IssuePermit(operationID string) (model.ReleasePermit, error) {
	operationValue, err := r.operations.Get(operationID)
	if err != nil {
		return model.ReleasePermit{}, err
	}
	evidence, ok := r.inspections.Get(operationID)
	if !ok {
		return model.ReleasePermit{}, errors.New("inspection evidence not found")
	}
	clock, err := r.holdovers.Get(operationID)
	if err != nil {
		return model.ReleasePermit{}, err
	}
	permitValue, err := r.issuer.Issue(operationValue, evidence, clock.Snapshot())
	if err != nil {
		return model.ReleasePermit{}, err
	}
	operationValue, err = r.operations.Update(operationID, func(current *model.Operation) error {
		current.Permit = permitValue
		return nil
	})
	if err != nil {
		return model.ReleasePermit{}, err
	}
	if err := r.journal.Record(operationID, "permit_issued", permitValue); err != nil {
		return model.ReleasePermit{}, err
	}
	_ = r.journal.WriteSnapshot(operationValue)
	return permitValue, nil
}

func (r *Runtime) ReleaseOperation(operationID string, runoffLiters int64) (model.Operation, runoff.DrainRecord, error) {
	if err := r.issuer.Validate(operationID); err != nil {
		return model.Operation{}, runoff.DrainRecord{}, err
	}
	operationValue, err := r.operations.Transition(operationID, model.StateReleased, "release permit accepted")
	if err != nil {
		return model.Operation{}, runoff.DrainRecord{}, err
	}
	record, err := r.runoff.Close(operationValue, runoffLiters)
	if err != nil {
		return model.Operation{}, runoff.DrainRecord{}, err
	}
	r.retention.Add(record)
	r.spray.Finish(operationID)
	if incident, created, monitorErr := r.monitor.Observe(operationID, runoffLiters); monitorErr != nil {
		return model.Operation{}, runoff.DrainRecord{}, monitorErr
	} else if created {
		_ = r.monitor.Record(incident)
	}
	_ = r.journal.WriteSnapshot(operationValue)
	return operationValue, record, nil
}

func (r *Runtime) Permits() []model.ReleasePermit {
	r.permits.Expire(time.Now().UTC())
	return r.permits.List()
}

func (r *Runtime) Incidents() []model.Incident {
	return r.monitor.List()
}

func (r *Runtime) RunoffRecords() []runoff.DrainRecord {
	r.retention.Prune(time.Now().UTC())
	return r.retention.List()
}
