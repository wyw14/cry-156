package spray

import (
	"errors"
	"sort"

	"github.com/wyw14/cry-156/internal/model"
	"github.com/wyw14/cry-156/internal/truck"
)

var ErrNoHealthyTruck = errors.New("no healthy spray truck")

type TruckSelector struct {
	fleet   *truck.Fleet
	checker truck.NozzleChecker
}

func NewTruckSelector(fleet *truck.Fleet) *TruckSelector {
	return &TruckSelector{fleet: fleet, checker: truck.NewNozzleChecker()}
}

func (s *TruckSelector) Healthy() []model.Truck {
	result := make([]model.Truck, 0)
	for _, candidate := range s.fleet.List() {
		if candidate.Status != model.TruckAvailable {
			continue
		}
		if err := truck.CheckNozzles(s.checker, candidate); err != nil {
			continue
		}
		result = append(result, candidate)
	}
	sort.Slice(result, func(i, j int) bool {
		if len(result[i].Nozzles) == len(result[j].Nozzles) {
			return result[i].ID < result[j].ID
		}
		return len(result[i].Nozzles) > len(result[j].Nozzles)
	})
	return result
}

func (s *TruckSelector) Status(id string) (model.Truck, error) {
	selected, err := s.fleet.Get(id)
	if err != nil {
		return model.Truck{}, err
	}
	if err := truck.CheckNozzles(s.checker, selected); err != nil {
		return model.Truck{}, err
	}
	return selected, nil
}
