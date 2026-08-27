package weather

import (
	"errors"
	"fmt"
	"time"

	"github.com/wyw14/cry-156/internal/model"
)

var ErrWindTemporarilyUnsafe = errors.New("wind temporarily unsafe")
var ErrObservationStale = errors.New("weather observation is stale")

type Limits struct {
	MaximumWindKPH float64
	MaximumAge     time.Duration
	MinimumTempC   float64
	MaximumTempC   float64
}

type Evaluator struct {
	limits Limits
	now    func() time.Time
}

func NewEvaluator(limits Limits) *Evaluator {
	if limits.MaximumAge <= 0 {
		limits.MaximumAge = 10 * time.Minute
	}
	return &Evaluator{limits: limits, now: time.Now}
}

func (e *Evaluator) Evaluate(observation model.WeatherObservation) error {
	if observation.StationID == "" || observation.ObservedAt.IsZero() {
		return errors.New("weather observation identity is incomplete")
	}
	if e.now().Sub(observation.ObservedAt) > e.limits.MaximumAge {
		return ErrObservationStale
	}
	if observation.TemperatureC < e.limits.MinimumTempC || observation.TemperatureC > e.limits.MaximumTempC {
		return errors.New("temperature outside deicing envelope")
	}
	if observation.WindKPH > e.limits.MaximumWindKPH {
		return fmt.Errorf("weather gate: %v", ErrWindTemporarilyUnsafe)
	}
	return nil
}

func DefaultEvaluator() *Evaluator {
	return NewEvaluator(Limits{MaximumWindKPH: 45, MaximumAge: 15 * time.Minute, MinimumTempC: -35, MaximumTempC: 10})
}

func IsRecoverable(err error) bool {
	return errors.Is(err, ErrWindTemporarilyUnsafe) || errors.Is(err, ErrObservationStale)
}
