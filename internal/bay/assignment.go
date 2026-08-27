package bay

import (
	"errors"
	"sort"

	"github.com/wyw14/cry-156/internal/aircraft"
	"github.com/wyw14/cry-156/internal/model"
)

var ErrNoCompatibleBay = errors.New("no compatible deicing bay")

type Assigner struct {
	registry  *Registry
	envelopes map[string]aircraft.BayEnvelope
}

func NewAssigner(registry *Registry) *Assigner {
	return &Assigner{
		registry: registry,
		envelopes: map[string]aircraft.BayEnvelope{
			"M": {SizeClass: "M", MaxLengthMeters: 50, MaxSpanMeters: 45},
			"H": {SizeClass: "H", MaxLengthMeters: 80, MaxSpanMeters: 70},
			"J": {SizeClass: "J", MaxLengthMeters: 90, MaxSpanMeters: 85},
		},
	}
}

func (a *Assigner) Candidates(profile model.AircraftProfile) []Snapshot {
	candidates := make([]Snapshot, 0)
	for _, snapshot := range a.registry.List() {
		envelope, ok := a.envelopes[snapshot.SizeClass]
		if !ok || snapshot.Status != Available || !envelope.Accepts(profile) {
			continue
		}
		candidates = append(candidates, snapshot)
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].SizeClass == candidates[j].SizeClass {
			return candidates[i].ID < candidates[j].ID
		}
		return candidates[i].SizeClass < candidates[j].SizeClass
	})
	return candidates
}

func (a *Assigner) Assign(operationID string, profile model.AircraftProfile) (Snapshot, error) {
	candidates := a.Candidates(profile)
	for _, candidate := range candidates {
		state, err := a.registry.Get(candidate.ID)
		if err != nil {
			continue
		}
		reserved, err := state.Reserve(operationID)
		if err == nil {
			return reserved, nil
		}
	}
	return Snapshot{}, ErrNoCompatibleBay
}

func (a *Assigner) Position(operationID, bayID string) (Snapshot, error) {
	state, err := a.registry.Get(bayID)
	if err != nil {
		return Snapshot{}, err
	}
	return state.Position(operationID)
}

func (a *Assigner) State(bayID string) (*State, error) {
	return a.registry.Get(bayID)
}
