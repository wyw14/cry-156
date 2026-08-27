package runoff

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-156/internal/bay"
	"github.com/wyw14/cry-156/internal/journal"
	"github.com/wyw14/cry-156/internal/model"
	"github.com/wyw14/cry-156/internal/truck"
)

type DrainRecord struct {
	ID          string    `json:"id"`
	OperationID string    `json:"operation_id"`
	BayID       string    `json:"bay_id"`
	Liters      int64     `json:"liters"`
	ClosedAt    time.Time `json:"closed_at"`
}

type Controller struct {
	mu         sync.RWMutex
	bays       *bay.Registry
	dispatcher *truck.Dispatcher
	journal    *journal.Store
	records    map[string]DrainRecord
}

func NewController(bays *bay.Registry, dispatcher *truck.Dispatcher, store *journal.Store) *Controller {
	return &Controller{bays: bays, dispatcher: dispatcher, journal: store, records: make(map[string]DrainRecord)}
}

func (c *Controller) Close(operation model.Operation, liters int64) (DrainRecord, error) {
	if operation.ID == "" || operation.BayID == "" {
		return DrainRecord{}, errors.New("operation and bay are required")
	}
	if liters < 0 {
		return DrainRecord{}, errors.New("runoff liters cannot be negative")
	}
	record := DrainRecord{
		ID: uuid.NewString(), OperationID: operation.ID, BayID: operation.BayID,
		Liters: liters, ClosedAt: time.Now().UTC(),
	}
	c.dispatcher.Release(operation.ID)
	c.bays.ReleaseOperation(operation.ID)
	c.mu.Lock()
	c.records[operation.ID] = record
	c.mu.Unlock()
	if err := c.journal.Record(operation.ID, "runoff_closed", record); err != nil {
		return DrainRecord{}, err
	}
	return record, nil
}

func (c *Controller) TotalLiters() int64 {
	c.mu.RLock()
	var total int64
	for _, record := range c.records {
		total += record.Liters
	}
	c.mu.RUnlock()
	return total
}
