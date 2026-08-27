package fluid

import (
	"errors"
	"fmt"

	"github.com/wyw14/cry-156/internal/model"
)

var ErrRejectedBlend = errors.New("blend ratio rejected")

type BlendRequest struct {
	OperationID   string
	FluidType     string
	FluidPercent  int
	FlowLPM       int64
	TemperatureC  float64
	Precipitation string
}

func (r BlendRequest) Validate() error {
	if r.OperationID == "" || r.FluidType == "" {
		return fmt.Errorf("%w: operation and fluid are required", ErrRejectedBlend)
	}
	if r.FlowLPM < 1 || r.FluidPercent < 0 || r.FluidPercent > 100 {
		return fmt.Errorf("%w: ratio or flow is outside operating range", ErrRejectedBlend)
	}
	return nil
}

type Validator struct {
	table *CompatibilityTable
}

func NewValidator(table *CompatibilityTable) *Validator {
	return &Validator{table: table}
}

func (v *Validator) Validate(request BlendRequest) error {
	if err := request.Validate(); err != nil {
		return err
	}
	rules, err := v.table.Match(request.FluidType, request.Precipitation, request.TemperatureC)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrRejectedBlend, err)
	}
	for _, rule := range rules {
		if request.FluidPercent >= rule.MinimumPercent && request.FluidPercent <= rule.MaximumPercent {
			return nil
		}
	}
	return fmt.Errorf("%w: %s %d percent is incompatible", ErrRejectedBlend, request.FluidType, request.FluidPercent)
}

func RequestFromCommand(operationID string, command model.ZoneCommand, observation model.WeatherObservation) BlendRequest {
	return BlendRequest{
		OperationID:   operationID,
		FluidType:     command.FluidType,
		FluidPercent:  command.FluidPercent,
		FlowLPM:       command.FlowLPM,
		TemperatureC:  observation.TemperatureC,
		Precipitation: observation.Precipitation,
	}
}
