package holdover

import (
	"errors"
	"sort"
	"sync"

	"github.com/wyw14/cry-156/internal/model"
)

type Registry struct {
	mu     sync.RWMutex
	clocks map[string]*Clock
}

func NewRegistry() *Registry {
	return &Registry{clocks: make(map[string]*Clock)}
}

func (r *Registry) Start(window model.HoldoverWindow) (*Clock, error) {
	clock := NewClock()
	if err := clock.Start(window); err != nil {
		return nil, err
	}
	r.mu.Lock()
	if previous := r.clocks[window.OperationID]; previous != nil {
		_, _ = previous.Pause("replaced")
	}
	r.clocks[window.OperationID] = clock
	r.mu.Unlock()
	return clock, nil
}

func (r *Registry) Get(operationID string) (*Clock, error) {
	r.mu.RLock()
	clock := r.clocks[operationID]
	r.mu.RUnlock()
	if clock == nil {
		return nil, errors.New("holdover clock not found")
	}
	return clock, nil
}

func (r *Registry) List() []model.HoldoverWindow {
	r.mu.RLock()
	clocks := make([]*Clock, 0, len(r.clocks))
	for _, clock := range r.clocks {
		clocks = append(clocks, clock)
	}
	r.mu.RUnlock()
	windows := make([]model.HoldoverWindow, 0, len(clocks))
	for _, clock := range clocks {
		windows = append(windows, clock.Snapshot())
	}
	sort.Slice(windows, func(i, j int) bool { return windows[i].ExpiresAt.Before(windows[j].ExpiresAt) })
	return windows
}

func (r *Registry) Expire(operationID string) {
	r.mu.Lock()
	delete(r.clocks, operationID)
	r.mu.Unlock()
}
