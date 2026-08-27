package spray

import (
	"errors"
	"sync"

	"github.com/wyw14/cry-156/internal/model"
)

type Planner struct {
	mu        sync.RWMutex
	inventory *Inventory
	plans     map[string]model.SprayPlan
}

func NewPlanner(inventory *Inventory) *Planner {
	return &Planner{inventory: inventory, plans: make(map[string]model.SprayPlan)}
}

func (p *Planner) Create(operationID string, profile model.AircraftProfile) (model.SprayPlan, error) {
	plan, _, err := p.inventory.Reserve(operationID, profile)
	if err != nil {
		return model.SprayPlan{}, err
	}
	p.mu.Lock()
	p.plans[operationID] = plan.Clone()
	p.mu.Unlock()
	return plan, nil
}

func (p *Planner) Get(operationID string) (model.SprayPlan, error) {
	p.mu.RLock()
	plan, ok := p.plans[operationID]
	p.mu.RUnlock()
	if !ok {
		return model.SprayPlan{}, errors.New("spray plan not found")
	}
	return plan.Clone(), nil
}

func (p *Planner) Preview(operationID string, request PreviewRequest) (model.SprayPlan, error) {
	plan, err := p.Get(operationID)
	if err != nil {
		return model.SprayPlan{}, err
	}
	return Preview(plan, request)
}

func (p *Planner) Approve(operationID string, preview model.SprayPlan) (model.SprayPlan, error) {
	if preview.OperationID != operationID {
		return model.SprayPlan{}, errors.New("preview operation mismatch")
	}
	approved, err := Approve(preview)
	if err != nil {
		return model.SprayPlan{}, err
	}
	p.mu.Lock()
	p.plans[operationID] = approved.Clone()
	p.mu.Unlock()
	return approved, nil
}

func (p *Planner) Remove(operationID string) {
	p.mu.Lock()
	delete(p.plans, operationID)
	p.mu.Unlock()
}
