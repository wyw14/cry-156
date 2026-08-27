package bay

import (
	"errors"
	"sync"
	"time"
)

type Status string

const (
	Available     Status = "available"
	Reserved      Status = "reserved"
	Transitioning Status = "transitioning"
	Occupied      Status = "occupied"
	Closed        Status = "closed"
)

var ErrBayUnavailable = errors.New("bay is unavailable")

type Snapshot struct {
	ID          string    `json:"id"`
	SizeClass   string    `json:"size_class"`
	Status      Status    `json:"status"`
	OperationID string    `json:"operation_id,omitempty"`
	Revision    uint64    `json:"revision"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Listener func(Snapshot)

type listenerEntry struct {
	operationID string
	listener    Listener
}

type State struct {
	mu        sync.RWMutex
	snapshot  Snapshot
	listeners map[uint64]listenerEntry
	next      uint64
}

func NewState(id, sizeClass string) *State {
	return &State{
		snapshot:  Snapshot{ID: id, SizeClass: sizeClass, Status: Available, UpdatedAt: time.Now().UTC()},
		listeners: make(map[uint64]listenerEntry),
	}
}

func (s *State) Snapshot() Snapshot {
	s.mu.RLock()
	snapshot := s.snapshot
	s.mu.RUnlock()
	return snapshot
}

func (s *State) Subscribe(listener Listener) func() {
	s.mu.Lock()
	s.next++
	id := s.next
	s.listeners[id] = listenerEntry{operationID: s.snapshot.OperationID, listener: listener}
	s.mu.Unlock()
	return func() {
		s.mu.Lock()
		delete(s.listeners, id)
		s.mu.Unlock()
	}
}

// Forget drops every listener still bound to operationID. Callers should invoke
// it once an operation has left the bay so that a stale listener cannot fire
// when the bay is reused.
func (s *State) Forget(operationID string) {
	if operationID == "" {
		return
	}
	s.mu.Lock()
	for id, entry := range s.listeners {
		if entry.operationID == operationID {
			delete(s.listeners, id)
		}
	}
	s.mu.Unlock()
}

func (s *State) Transition(status Status, operationID string) Snapshot {
	s.mu.Lock()
	s.snapshot.Status = status
	s.snapshot.OperationID = operationID
	s.snapshot.Revision++
	s.snapshot.UpdatedAt = time.Now().UTC()
	snapshot := s.snapshot
	listeners := make([]Listener, 0, len(s.listeners))
	for _, entry := range s.listeners {
		listeners = append(listeners, entry.listener)
	}
	s.mu.Unlock()
	// Dispatch outside the lock so callbacks may safely read bay state (and
	// re-entrant listeners cannot self-deadlock on s.mu).
	for _, listener := range listeners {
		listener(snapshot)
	}
	return snapshot
}

func (s *State) Reserve(operationID string) (Snapshot, error) {
	snapshot := s.Snapshot()
	if snapshot.Status != Available {
		return Snapshot{}, ErrBayUnavailable
	}
	return s.Transition(Reserved, operationID), nil
}

func (s *State) Position(operationID string) (Snapshot, error) {
	snapshot := s.Snapshot()
	if snapshot.Status != Reserved || snapshot.OperationID != operationID {
		return Snapshot{}, ErrBayUnavailable
	}
	s.Transition(Transitioning, operationID)
	return s.Transition(Occupied, operationID), nil
}

func (s *State) Release(operationID string) (Snapshot, error) {
	snapshot := s.Snapshot()
	if snapshot.OperationID != operationID {
		return Snapshot{}, ErrBayUnavailable
	}
	snapshot = s.Transition(Available, "")
	// The operation has left the bay: drop listeners bound to it so they cannot
	// fire on a subsequent (unrelated) transition when the bay is reused.
	s.Forget(operationID)
	return snapshot, nil
}
