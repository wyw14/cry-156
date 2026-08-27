package model

import (
	"errors"
	"sort"
	"time"
)

type ZoneCommand struct {
	Zone         SurfaceZone `json:"zone"`
	TruckID      string      `json:"truck_id"`
	Nozzle       string      `json:"nozzle"`
	FluidType    string      `json:"fluid_type"`
	FluidPercent int         `json:"fluid_percent"`
	FlowLPM      int64       `json:"flow_lpm"`
	Sequence     uint64      `json:"sequence"`
}

func (c ZoneCommand) Validate() error {
	if c.Zone == "" || c.TruckID == "" || c.Nozzle == "" {
		return errors.New("zone, truck and nozzle are required")
	}
	if c.FluidPercent < 0 || c.FluidPercent > 100 || c.FlowLPM <= 0 {
		return errors.New("fluid percent and flow must be operational")
	}
	if c.Sequence == 0 {
		return errors.New("command sequence is required")
	}
	return nil
}

type SprayPlan struct {
	OperationID string                      `json:"operation_id"`
	Revision    string                      `json:"revision"`
	Approved    bool                        `json:"approved"`
	CreatedAt   time.Time                   `json:"created_at"`
	Commands    map[SurfaceZone]ZoneCommand `json:"commands"`
}

func (p SprayPlan) Validate() error {
	if p.OperationID == "" || p.Revision == "" {
		return errors.New("operation and revision are required")
	}
	if len(p.Commands) == 0 {
		return errors.New("spray plan has no commands")
	}
	for zone, command := range p.Commands {
		if zone != command.Zone {
			return errors.New("command zone key mismatch")
		}
		if err := command.Validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p SprayPlan) Clone() SprayPlan {
	clone := p
	clone.Commands = make(map[SurfaceZone]ZoneCommand, len(p.Commands))
	for zone, command := range p.Commands {
		clone.Commands[zone] = command
	}
	return clone
}

func (p SprayPlan) OrderedCommands() []ZoneCommand {
	commands := make([]ZoneCommand, 0, len(p.Commands))
	for _, command := range p.Commands {
		commands = append(commands, command)
	}
	sort.Slice(commands, func(i, j int) bool { return commands[i].Sequence < commands[j].Sequence })
	return commands
}
