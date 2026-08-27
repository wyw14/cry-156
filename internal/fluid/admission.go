package fluid

import (
	"context"
	"errors"
	"sync"
)

var ErrCapacityExceeded = errors.New("mixer capacity unavailable")

type Admission struct {
	mu       sync.Mutex
	capacity int64
	inUse    int64
	changed  chan struct{}
}

func NewAdmission(capacity int64) *Admission {
	if capacity < 1 {
		capacity = 1
	}
	return &Admission{capacity: capacity, changed: make(chan struct{})}
}

func (a *Admission) Acquire(ctx context.Context, weight int64) error {
	if weight < 1 || weight > a.capacity {
		return ErrCapacityExceeded
	}
	for {
		a.mu.Lock()
		if a.inUse+weight <= a.capacity {
			a.inUse += weight
			a.mu.Unlock()
			return nil
		}
		changed := a.changed
		a.mu.Unlock()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-changed:
		}
	}
}

func (a *Admission) Release(weight int64) {
	if weight < 1 {
		return
	}
	a.mu.Lock()
	a.inUse -= weight
	if a.inUse < 0 {
		a.inUse = 0
	}
	close(a.changed)
	a.changed = make(chan struct{})
	a.mu.Unlock()
}

func (a *Admission) InUse() int64 {
	a.mu.Lock()
	value := a.inUse
	a.mu.Unlock()
	return value
}

func (a *Admission) Capacity() int64 {
	a.mu.Lock()
	value := a.capacity
	a.mu.Unlock()
	return value
}
