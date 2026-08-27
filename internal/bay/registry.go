package bay

import (
	"errors"
	"sort"
	"sync"
)

var ErrUnknownBay = errors.New("unknown bay")

type Registry struct {
	mu   sync.RWMutex
	bays map[string]*State
}

func NewRegistry(states ...*State) *Registry {
	registry := &Registry{bays: make(map[string]*State, len(states))}
	for _, state := range states {
		registry.bays[state.Snapshot().ID] = state
	}
	return registry
}

func DefaultRegistry() *Registry {
	return NewRegistry(
		NewState("D01", "M"),
		NewState("D02", "M"),
		NewState("D11", "H"),
		NewState("D12", "H"),
		NewState("D20", "J"),
	)
}

func (r *Registry) Get(id string) (*State, error) {
	r.mu.RLock()
	state, ok := r.bays[id]
	r.mu.RUnlock()
	if !ok {
		return nil, ErrUnknownBay
	}
	return state, nil
}

func (r *Registry) List() []Snapshot {
	r.mu.RLock()
	values := make([]*State, 0, len(r.bays))
	for _, state := range r.bays {
		values = append(values, state)
	}
	r.mu.RUnlock()
	snapshots := make([]Snapshot, 0, len(values))
	for _, state := range values {
		snapshots = append(snapshots, state.Snapshot())
	}
	sort.Slice(snapshots, func(i, j int) bool { return snapshots[i].ID < snapshots[j].ID })
	return snapshots
}

func (r *Registry) ReleaseOperation(operationID string) {
	for _, snapshot := range r.List() {
		if snapshot.OperationID == operationID {
			state, err := r.Get(snapshot.ID)
			if err == nil {
				_, _ = state.Release(operationID)
			}
		}
	}
}
