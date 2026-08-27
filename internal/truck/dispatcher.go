package truck

import (
	"errors"
	"sort"

	"github.com/wyw14/cry-156/internal/model"
)

var ErrNoAvailableTruck = errors.New("no available spray truck")
var ErrTruckBusy = errors.New("spray truck is busy")

type Dispatcher struct {
	fleet *Fleet
}

func NewDispatcher(fleet *Fleet) *Dispatcher {
	return &Dispatcher{fleet: fleet}
}

func (d *Dispatcher) Available() []model.Truck {
	trucks := make([]model.Truck, 0)
	for _, truck := range d.fleet.List() {
		if truck.Status == model.TruckAvailable && Healthy(truck) {
			trucks = append(trucks, truck)
		}
	}
	sort.Slice(trucks, func(i, j int) bool {
		if trucks[i].TankLiters == trucks[j].TankLiters {
			return trucks[i].ID < trucks[j].ID
		}
		return trucks[i].TankLiters > trucks[j].TankLiters
	})
	return trucks
}

func (d *Dispatcher) Assign(operationID string, count int) ([]model.Truck, error) {
	if count < 1 {
		count = 1
	}
	candidates := d.Available()
	if len(candidates) < count {
		return nil, ErrNoAvailableTruck
	}
	assigned := make([]model.Truck, 0, count)
	for _, candidate := range candidates[:count] {
		truck, err := d.fleet.update(candidate.ID, func(current *model.Truck) error {
			if current.Status != model.TruckAvailable {
				return ErrTruckBusy
			}
			current.Status = model.TruckAssigned
			current.OperationID = operationID
			return nil
		})
		if err != nil {
			d.Release(operationID)
			return nil, err
		}
		assigned = append(assigned, truck)
	}
	return assigned, nil
}

func (d *Dispatcher) MarkSpraying(truckID, operationID string) (model.Truck, error) {
	return d.fleet.update(truckID, func(current *model.Truck) error {
		if current.OperationID != operationID || current.Status != model.TruckAssigned {
			return ErrTruckBusy
		}
		current.Status = model.TruckSpraying
		return nil
	})
}

func (d *Dispatcher) Stop(operationID string) []model.Truck {
	stopped := make([]model.Truck, 0)
	for _, truck := range d.fleet.List() {
		if truck.OperationID != operationID {
			continue
		}
		updated, err := d.fleet.update(truck.ID, func(current *model.Truck) error {
			current.Status = model.TruckStopped
			return nil
		})
		if err == nil {
			stopped = append(stopped, updated)
		}
	}
	return stopped
}

func (d *Dispatcher) Release(operationID string) {
	for _, truck := range d.fleet.List() {
		if truck.OperationID != operationID {
			continue
		}
		_, _ = d.fleet.update(truck.ID, func(current *model.Truck) error {
			current.Status = model.TruckAvailable
			current.OperationID = ""
			return nil
		})
	}
}
