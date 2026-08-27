package spray

import (
	"errors"
	"sort"

	"github.com/google/uuid"
	"github.com/wyw14/cry-156/internal/model"
)

type PreviewRequest struct {
	ReplacementTruck string `json:"replacement_truck"`
	FluidPercent     int    `json:"fluid_percent"`
}

func Preview(plan model.SprayPlan, request PreviewRequest) (model.SprayPlan, error) {
	if request.ReplacementTruck == "" {
		return model.SprayPlan{}, errors.New("replacement truck is required")
	}
	if request.FluidPercent < 0 || request.FluidPercent > 100 {
		return model.SprayPlan{}, errors.New("preview fluid percent is invalid")
	}
	preview := plan.Clone()
	preview.Revision = uuid.NewString()
	preview.Approved = false
	for zone, command := range preview.Commands {
		command.TruckID = request.ReplacementTruck
		command.FluidPercent = request.FluidPercent
		preview.Commands[zone] = command
	}
	Normalize(preview.Commands)
	return preview, preview.Validate()
}

func Normalize(commands map[model.SurfaceZone]model.ZoneCommand) {
	zones := make([]model.SurfaceZone, 0, len(commands))
	for zone := range commands {
		zones = append(zones, zone)
	}
	sort.Slice(zones, func(i, j int) bool { return zones[i] < zones[j] })
	for index, zone := range zones {
		command := commands[zone]
		command.Zone = zone
		command.Sequence = uint64(index + 1)
		if command.FlowLPM < 10 {
			command.FlowLPM = 10
		}
		commands[zone] = command
	}
}

func Approve(plan model.SprayPlan) (model.SprayPlan, error) {
	approved := plan.Clone()
	approved.Approved = true
	approved.Revision = uuid.NewString()
	return approved, approved.Validate()
}
