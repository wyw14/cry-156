package operation

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-156/internal/aircraft"
	"github.com/wyw14/cry-156/internal/bay"
	"github.com/wyw14/cry-156/internal/journal"
	"github.com/wyw14/cry-156/internal/model"
	"github.com/wyw14/cry-156/internal/spray"
)

type CreateRequest struct {
	Aircraft  model.AircraftIdentity `json:"aircraft"`
	StationID string                 `json:"station_id"`
}

type Coordinator struct {
	store       *Store
	catalog     *aircraft.Catalog
	assigner    *bay.Assigner
	controller  *spray.Controller
	weather     *WeatherGate
	journal     *journal.Store
	bayListener *BayListener
	mu          sync.Mutex
	detached    map[string]context.CancelFunc
}

func NewCoordinator(store *Store, catalog *aircraft.Catalog, assigner *bay.Assigner, controller *spray.Controller, weather *WeatherGate, journalStore *journal.Store) *Coordinator {
	return &Coordinator{
		store: store, catalog: catalog, assigner: assigner, controller: controller,
		weather: weather, journal: journalStore, bayListener: NewBayListener(store), detached: make(map[string]context.CancelFunc),
	}
}

func (c *Coordinator) Create(requestContext context.Context, request CreateRequest) (model.Operation, error) {
	if err := request.Aircraft.Validate(); err != nil {
		return model.Operation{}, err
	}
	profile, err := c.catalog.Get(request.Aircraft.TypeCode)
	if err != nil {
		return model.Operation{}, err
	}
	if err := aircraft.ValidateRegistration(request.Aircraft, profile); err != nil {
		return model.Operation{}, err
	}
	now := time.Now().UTC()
	operation := model.Operation{
		ID: uuid.NewString(), Aircraft: request.Aircraft, Profile: profile,
		State: model.StateRequested, CreatedAt: now, UpdatedAt: now,
	}
	reserved, err := c.assigner.Assign(operation.ID, profile)
	if err != nil {
		return model.Operation{}, err
	}
	operation.BayID = reserved.ID
	if err := c.store.Put(operation); err != nil {
		return model.Operation{}, err
	}
	positioned, err := c.assigner.Position(operation.ID, reserved.ID)
	if err != nil {
		return model.Operation{}, err
	}
	state, _ := c.assigner.State(positioned.ID)
	cancelBayListener := c.bayListener.Attach(state)
	operation, err = c.store.Transition(operation.ID, model.StatePositioned, "aircraft positioned")
	if err != nil {
		cancelBayListener()
		return model.Operation{}, err
	}
	plan, err := c.controller.Prepare(operation)
	if err != nil {
		cancelBayListener()
		return model.Operation{}, err
	}
	operation, err = AttachPlan(c.store, operation.ID, plan)
	if err != nil {
		cancelBayListener()
		return model.Operation{}, err
	}
	observation := CurrentObservation(request.StationID)
	if err := c.weather.Record(observation); err != nil {
		cancelBayListener()
		return model.Operation{}, err
	}
	_, decision, weatherErr := c.weather.Evaluate(c.store, operation.ID, request.StationID)
	if err := EnsureProceed(decision, weatherErr); err != nil {
		cancelBayListener()
		return model.Operation{}, err
	}
	operation, err = c.store.Transition(operation.ID, model.StateSpraying, "spray started")
	if err != nil {
		cancelBayListener()
		return model.Operation{}, err
	}
	operationContext, cancel := context.WithCancel(context.WithoutCancel(requestContext))
	c.mu.Lock()
	c.detached[operation.ID] = cancel
	c.mu.Unlock()
	if err := c.controller.Start(operationContext, plan, observation, func(workerErr error) {
		c.completeSpray(operation.ID, workerErr)
		cancelBayListener()
	}); err != nil {
		cancel()
		return model.Operation{}, err
	}
	_ = c.journal.Record(operation.ID, "operation_created", operation)
	_ = c.journal.WriteSnapshot(operation)
	return operation, nil
}

func (c *Coordinator) completeSpray(operationID string, workerErr error) {
	c.mu.Lock()
	if cancel := c.detached[operationID]; cancel != nil {
		cancel()
		delete(c.detached, operationID)
	}
	c.mu.Unlock()
	if workerErr != nil {
		_ = c.journal.Record(operationID, "spray_worker_stopped", map[string]string{"error": workerErr.Error()})
		return
	}
	operation, err := c.store.Transition(operationID, model.StateInspecting, "spray commands completed")
	if err == nil {
		_ = c.journal.Record(operationID, "state_changed", operation)
		_ = c.journal.WriteSnapshot(operation)
	}
}

func (c *Coordinator) EmergencyStop(operationID, reason string) (model.Operation, error) {
	if _, err := c.controller.EmergencyStop(operationID, reason); err != nil {
		return model.Operation{}, err
	}
	c.mu.Lock()
	if cancel := c.detached[operationID]; cancel != nil {
		cancel()
		delete(c.detached, operationID)
	}
	c.mu.Unlock()
	operation, err := c.store.Transition(operationID, model.StateStopped, reason)
	if err != nil && !errors.Is(err, model.ErrInvalidTransition) {
		return model.Operation{}, err
	}
	_ = c.journal.WriteSnapshot(operation)
	return operation, nil
}

func (c *Coordinator) Get(operationID string) (model.Operation, error) {
	return c.store.Get(operationID)
}

func (c *Coordinator) List() []model.Operation {
	return c.store.List()
}

func (c *Coordinator) Subscribe(buffer int) Subscription {
	return c.store.broadcaster.Subscribe(buffer)
}
