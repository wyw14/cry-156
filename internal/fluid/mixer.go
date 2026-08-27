package fluid

import (
	"context"
	"errors"
	"sync"
	"time"
)

type Batch struct {
	OperationID string    `json:"operation_id"`
	FluidType   string    `json:"fluid_type"`
	FluidLiters float64   `json:"fluid_liters"`
	WaterLiters float64   `json:"water_liters"`
	FlowLPM     int64     `json:"flow_lpm"`
	MixedAt     time.Time `json:"mixed_at"`
}

type Mixer struct {
	admission *Admission
	validator *Validator
	mu        sync.RWMutex
	active    map[string]Batch
}

func NewMixer(admission *Admission, validator *Validator) *Mixer {
	return &Mixer{admission: admission, validator: validator, active: make(map[string]Batch)}
}

func (m *Mixer) Mix(ctx context.Context, request BlendRequest) (Batch, error) {
	weight := request.FlowLPM
	if err := m.admission.Acquire(ctx, weight); err != nil {
		return Batch{}, err
	}
	// Release on every return path so a rejected blend cannot strand pump
	// capacity. Acquire has already reserved the weight, so even a validation
	// failure must give it back or subsequent legitimate mixes block forever.
	defer m.admission.Release(weight)
	if err := m.validator.Validate(request); err != nil {
		return Batch{}, err
	}
	if request.FlowLPM <= 0 {
		return Batch{}, errors.New("flow must be positive")
	}
	total := float64(request.FlowLPM)
	batch := Batch{
		OperationID: request.OperationID,
		FluidType:   request.FluidType,
		FluidLiters: total * float64(request.FluidPercent) / 100,
		WaterLiters: total * float64(100-request.FluidPercent) / 100,
		FlowLPM:     request.FlowLPM,
		MixedAt:     time.Now().UTC(),
	}
	m.mu.Lock()
	m.active[request.OperationID] = batch
	m.mu.Unlock()
	return batch, nil
}

func (m *Mixer) Finish(operationID string) {
	m.mu.Lock()
	delete(m.active, operationID)
	m.mu.Unlock()
}

func (m *Mixer) Capacity() (int64, int64) {
	return m.admission.InUse(), m.admission.Capacity()
}
