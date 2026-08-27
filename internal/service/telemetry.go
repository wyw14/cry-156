package service

import (
	"io"

	"github.com/wyw14/cry-156/internal/bay"
	"github.com/wyw14/cry-156/internal/model"
	"github.com/wyw14/cry-156/internal/truck"
)

func (r *Runtime) IngestTelemetry(source io.Reader) ([]model.Truck, error) {
	reader := truck.NewReader(source)
	updated := make([]model.Truck, 0)
	err := reader.ReadAll(func(frame model.TelemetryFrame) error {
		current, err := r.fleet.Apply(frame)
		if err != nil {
			return err
		}
		updated = append(updated, current)
		return r.journal.Record(frame.TruckID, "truck_telemetry", frame)
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (r *Runtime) Trucks() []model.Truck {
	return r.fleet.List()
}

func (r *Runtime) Truck(id string) (model.Truck, error) {
	return r.selector.Status(id)
}

func (r *Runtime) AvailableTrucks() []model.Truck {
	return r.selector.Healthy()
}

func (r *Runtime) Bays() []bay.Snapshot {
	return r.bays.List()
}
