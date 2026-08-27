package truck

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-156/internal/model"
)

var ErrUnknownTruck = errors.New("unknown spray truck")
var ErrStaleTelemetry = errors.New("stale telemetry sequence")

type Fleet struct {
	mu     sync.RWMutex
	trucks map[string]model.Truck
}

func NewFleet(ids ...string) *Fleet {
	fleet := &Fleet{trucks: make(map[string]model.Truck, len(ids))}
	for _, id := range ids {
		fleet.trucks[id] = model.Truck{
			ID: id, Status: model.TruckAvailable, SessionID: uuid.NewString(),
			Nozzles: []string{"boom-left", "boom-right", "tail-lance"}, TankLiters: 12000,
			UpdatedAt: time.Now().UTC(),
		}
	}
	return fleet
}

func DefaultFleet() *Fleet {
	return NewFleet("DT-21", "DT-22", "DT-31", "DT-32", "DT-41", "DT-42")
}

func (f *Fleet) Apply(frame model.TelemetryFrame) (model.Truck, error) {
	if err := frame.Validate(); err != nil {
		return model.Truck{}, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	truck, ok := f.trucks[frame.TruckID]
	if !ok {
		return model.Truck{}, ErrUnknownTruck
	}
	if truck.SessionID != frame.SessionID {
		truck.SessionID = frame.SessionID
		truck.LastSequence = 0
	}
	if frame.Sequence <= truck.LastSequence {
		return model.Truck{}, ErrStaleTelemetry
	}
	truck.LastSequence = frame.Sequence
	truck.TankLiters = frame.TankLiters
	truck.Nozzles = append([]string(nil), frame.Nozzles...)
	truck.UpdatedAt = time.Now().UTC()
	if frame.Emergency {
		truck.Status = model.TruckStopped
	}
	f.trucks[truck.ID] = truck
	return truck.Clone(), nil
}

func (f *Fleet) Get(id string) (model.Truck, error) {
	f.mu.RLock()
	truck, ok := f.trucks[id]
	f.mu.RUnlock()
	if !ok {
		return model.Truck{}, ErrUnknownTruck
	}
	return truck.Clone(), nil
}

func (f *Fleet) List() []model.Truck {
	f.mu.RLock()
	trucks := make([]model.Truck, 0, len(f.trucks))
	for _, truck := range f.trucks {
		trucks = append(trucks, truck.Clone())
	}
	f.mu.RUnlock()
	sort.Slice(trucks, func(i, j int) bool { return trucks[i].ID < trucks[j].ID })
	return trucks
}

func (f *Fleet) update(id string, apply func(*model.Truck) error) (model.Truck, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	truck, ok := f.trucks[id]
	if !ok {
		return model.Truck{}, ErrUnknownTruck
	}
	if err := apply(&truck); err != nil {
		return model.Truck{}, err
	}
	truck.UpdatedAt = time.Now().UTC()
	f.trucks[id] = truck
	return truck.Clone(), nil
}
