package spray

import (
	"errors"
	"fmt"
	"sort"

	"github.com/google/uuid"
	"github.com/wyw14/cry-156/internal/model"
	"github.com/wyw14/cry-156/internal/truck"
)

type Inventory struct {
	dispatcher *truck.Dispatcher
}

func NewInventory(dispatcher *truck.Dispatcher) *Inventory {
	return &Inventory{dispatcher: dispatcher}
}

func (i *Inventory) Reserve(operationID string, profile model.AircraftProfile) (model.SprayPlan, []model.Truck, error) {
	if operationID == "" {
		return model.SprayPlan{}, nil, errors.New("operation id is required")
	}
	zoneCount := len(profile.RequiredZones)
	if zoneCount == 0 {
		return model.SprayPlan{}, nil, errors.New("aircraft has no required zones")
	}
	truckCount := 1
	if zoneCount > 3 {
		truckCount = 2
	}
	assigned, err := i.dispatcher.Assign(operationID, truckCount)
	if err != nil {
		return model.SprayPlan{}, nil, err
	}
	zones := profile.Zones()
	commands := make(map[model.SurfaceZone]model.ZoneCommand, len(zones))
	for index, zone := range zones {
		selected := assigned[index%len(assigned)]
		nozzle := selected.Nozzles[index%len(selected.Nozzles)]
		commands[zone] = model.ZoneCommand{
			Zone: zone, TruckID: selected.ID, Nozzle: nozzle,
			FluidType: "TYPE_IV", FluidPercent: 50, FlowLPM: 30,
			Sequence: uint64(index + 1),
		}
	}
	plan := model.SprayPlan{OperationID: operationID, Revision: uuid.NewString(), Commands: commands}
	if err := plan.Validate(); err != nil {
		i.dispatcher.Release(operationID)
		return model.SprayPlan{}, nil, fmt.Errorf("build spray inventory: %w", err)
	}
	return plan, assigned, nil
}

func Coverage(plan model.SprayPlan) []model.SurfaceZone {
	zones := make([]model.SurfaceZone, 0, len(plan.Commands))
	for zone := range plan.Commands {
		zones = append(zones, zone)
	}
	sort.Slice(zones, func(i, j int) bool { return zones[i] < zones[j] })
	return zones
}

func MissingCoverage(plan model.SprayPlan, profile model.AircraftProfile) []model.SurfaceZone {
	missing := make([]model.SurfaceZone, 0)
	for _, zone := range profile.RequiredZones {
		if _, ok := plan.Commands[zone]; !ok {
			missing = append(missing, zone)
		}
	}
	return missing
}
