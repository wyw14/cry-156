package operation

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-156/internal/model"
)

var ErrOperationNotFound = errors.New("operation not found")

type Store struct {
	mu          sync.RWMutex
	operations  map[string]model.Operation
	broadcaster *Broadcaster
}

func NewStore(broadcaster *Broadcaster) *Store {
	return &Store{operations: make(map[string]model.Operation), broadcaster: broadcaster}
}

func (s *Store) Put(operation model.Operation) error {
	if err := operation.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	if _, exists := s.operations[operation.ID]; exists {
		s.mu.Unlock()
		return errors.New("operation already exists")
	}
	s.operations[operation.ID] = operation.Clone()
	s.mu.Unlock()
	s.broadcaster.Publish(operation.Clone())
	return nil
}

func (s *Store) Get(id string) (model.Operation, error) {
	s.mu.RLock()
	operation, ok := s.operations[id]
	s.mu.RUnlock()
	if !ok {
		return model.Operation{}, ErrOperationNotFound
	}
	return operation.Clone(), nil
}

func (s *Store) Update(id string, apply func(*model.Operation) error) (model.Operation, error) {
	s.mu.Lock()
	operation, ok := s.operations[id]
	if !ok {
		s.mu.Unlock()
		return model.Operation{}, ErrOperationNotFound
	}
	if err := apply(&operation); err != nil {
		s.mu.Unlock()
		return model.Operation{}, err
	}
	operation.UpdatedAt = time.Now().UTC()
	s.operations[id] = operation.Clone()
	s.mu.Unlock()
	s.broadcaster.Publish(operation.Clone())
	return operation.Clone(), nil
}

func (s *Store) Transition(id string, next model.OperationState, reason string) (model.Operation, error) {
	return s.Update(id, func(operation *model.Operation) error {
		change, err := model.NewStateChange(id, operation.State, next, reason, time.Now().UTC())
		if err != nil {
			return err
		}
		operation.State = change.To
		if next == model.StateFailed {
			operation.FailureMessage = reason
		} else {
			operation.FailureMessage = ""
		}
		return nil
	})
}

func (s *Store) List() []model.Operation {
	s.mu.RLock()
	operations := make([]model.Operation, 0, len(s.operations))
	for _, operation := range s.operations {
		operations = append(operations, operation.Clone())
	}
	s.mu.RUnlock()
	sort.Slice(operations, func(i, j int) bool { return operations[i].CreatedAt.Before(operations[j].CreatedAt) })
	return operations
}

func (s *Store) Restore(operations []model.Operation) error {
	for _, operation := range operations {
		if err := s.Put(operation); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) SubscriptionCount() int {
	return s.broadcaster.Count()
}
