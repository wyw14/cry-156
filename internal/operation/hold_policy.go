package operation

import (
	"errors"

	"github.com/wyw14/cry-156/internal/model"
	"github.com/wyw14/cry-156/internal/weather"
)

type WeatherDecision string

const (
	WeatherProceed WeatherDecision = "proceed"
	WeatherHold    WeatherDecision = "hold"
	WeatherFail    WeatherDecision = "fail"
)

type HoldPolicy struct{}

func NewHoldPolicy() HoldPolicy {
	return HoldPolicy{}
}

func (HoldPolicy) Decide(err error) WeatherDecision {
	if err == nil {
		return WeatherProceed
	}
	if errors.Is(err, weather.ErrWindTemporarilyUnsafe) || errors.Is(err, weather.ErrObservationStale) {
		return WeatherHold
	}
	return WeatherFail
}

func (p HoldPolicy) Apply(store *Store, operationID string, err error) (model.Operation, error) {
	switch p.Decide(err) {
	case WeatherProceed:
		return store.Get(operationID)
	case WeatherHold:
		return store.Update(operationID, func(operation *model.Operation) error {
			operation.FailureMessage = err.Error()
			return nil
		})
	default:
		return store.Transition(operationID, model.StateFailed, err.Error())
	}
}
