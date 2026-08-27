package spray

import (
	"context"
	"errors"
	"sync"

	"github.com/wyw14/cry-156/internal/journal"
	"github.com/wyw14/cry-156/internal/model"
	"github.com/wyw14/cry-156/internal/truck"
)

type Controller struct {
	planner    *Planner
	starter    *Starter
	dispatcher *truck.Dispatcher
	journal    *journal.Store
	mu         sync.Mutex
	cancel     map[string]context.CancelFunc
}

func NewController(planner *Planner, starter *Starter, dispatcher *truck.Dispatcher, store *journal.Store) *Controller {
	return &Controller{planner: planner, starter: starter, dispatcher: dispatcher, journal: store, cancel: make(map[string]context.CancelFunc)}
}

func (c *Controller) Prepare(operation model.Operation) (model.SprayPlan, error) {
	plan, err := c.planner.Create(operation.ID, operation.Profile)
	if err != nil {
		return model.SprayPlan{}, err
	}
	approved, err := c.planner.Approve(operation.ID, plan)
	if err != nil {
		c.dispatcher.Release(operation.ID)
		return model.SprayPlan{}, err
	}
	if err := c.journal.Record(operation.ID, "spray_plan_approved", approved); err != nil {
		c.dispatcher.Release(operation.ID)
		return model.SprayPlan{}, err
	}
	return approved, nil
}

func (c *Controller) Start(ctx context.Context, plan model.SprayPlan, observation model.WeatherObservation, complete func(error)) error {
	if !plan.Approved {
		return errors.New("spray plan is not approved")
	}
	if _, err := c.starter.Prepare(ctx, plan, observation); err != nil {
		return err
	}
	workerContext, cancel := context.WithCancel(ctx)
	c.mu.Lock()
	if prior := c.cancel[plan.OperationID]; prior != nil {
		prior()
	}
	c.cancel[plan.OperationID] = cancel
	c.mu.Unlock()
	worker := NewWorker(c.dispatcher)
	go func() {
		err := worker.Run(workerContext, plan, func(result CommandResult) {
			_ = c.journal.Record(plan.OperationID, "spray_command_completed", result)
		})
		c.starter.Finish(plan.OperationID)
		c.mu.Lock()
		delete(c.cancel, plan.OperationID)
		c.mu.Unlock()
		if complete != nil {
			complete(err)
		}
	}()
	return nil
}

func (c *Controller) Preview(operationID string, request PreviewRequest) (model.SprayPlan, error) {
	return c.planner.Preview(operationID, request)
}

func (c *Controller) Finish(operationID string) {
	c.mu.Lock()
	if cancel := c.cancel[operationID]; cancel != nil {
		cancel()
		delete(c.cancel, operationID)
	}
	c.mu.Unlock()
	c.starter.Finish(operationID)
	c.dispatcher.Release(operationID)
	c.planner.Remove(operationID)
}

func (c *Controller) Running(operationID string) bool {
	c.mu.Lock()
	_, ok := c.cancel[operationID]
	c.mu.Unlock()
	return ok
}

func (c *Controller) Capacity() (int64, int64) {
	return c.starter.Capacity()
}
