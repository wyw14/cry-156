package holdover

import (
	"errors"
	"time"

	"github.com/wyw14/cry-156/internal/fluid"
	"github.com/wyw14/cry-156/internal/model"
)

type Calculator struct {
	minimum time.Duration
	maximum time.Duration
}

func NewCalculator(minimum, maximum time.Duration) *Calculator {
	if minimum <= 0 {
		minimum = 5 * time.Minute
	}
	if maximum < minimum {
		maximum = 90 * time.Minute
	}
	return &Calculator{minimum: minimum, maximum: maximum}
}

func DefaultCalculator() *Calculator {
	return NewCalculator(5*time.Minute, 90*time.Minute)
}

func (c *Calculator) Duration(batch fluid.Batch, observation model.WeatherObservation) (time.Duration, error) {
	if batch.FluidType == "" || batch.FlowLPM <= 0 {
		return 0, errors.New("fluid batch is incomplete")
	}
	minutes := 20.0
	switch observation.Precipitation {
	case "none":
		minutes = 60
	case "snow":
		minutes = 35
	case "wet_snow":
		minutes = 20
	case "freezing_rain":
		minutes = 8
	default:
		return 0, errors.New("unsupported precipitation")
	}
	if observation.TemperatureC < -15 {
		minutes *= 0.75
	}
	if batch.FluidLiters > batch.WaterLiters {
		minutes *= 1.2
	}
	duration := time.Duration(minutes * float64(time.Minute))
	if duration < c.minimum {
		duration = c.minimum
	}
	if duration > c.maximum {
		duration = c.maximum
	}
	return duration, nil
}

func (c *Calculator) Window(operationID string, batch fluid.Batch, observation model.WeatherObservation, now time.Time) (model.HoldoverWindow, error) {
	duration, err := c.Duration(batch, observation)
	if err != nil {
		return model.HoldoverWindow{}, err
	}
	return model.HoldoverWindow{OperationID: operationID, StartsAt: now, ExpiresAt: now.Add(duration)}, nil
}
