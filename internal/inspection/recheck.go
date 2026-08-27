package inspection

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-156/internal/model"
)

type RecheckStatus string

const (
	RecheckPending RecheckStatus = "pending"
	RecheckClear   RecheckStatus = "clear"
	RecheckRepeat  RecheckStatus = "repeat_spray"
)

type Recheck struct {
	OperationID string        `json:"operation_id"`
	Status      RecheckStatus `json:"status"`
	RequestedAt time.Time     `json:"requested_at"`
	CompletedAt time.Time     `json:"completed_at,omitempty"`
	Reason      string        `json:"reason"`
}

type RecheckQueue struct {
	mu    sync.RWMutex
	items map[string]Recheck
}

func NewRecheckQueue() *RecheckQueue {
	return &RecheckQueue{items: make(map[string]Recheck)}
}

func (q *RecheckQueue) Request(operationID, reason string) (Recheck, error) {
	if operationID == "" || reason == "" {
		return Recheck{}, errors.New("recheck operation and reason are required")
	}
	item := Recheck{OperationID: operationID, Status: RecheckPending, RequestedAt: time.Now().UTC(), Reason: reason}
	q.mu.Lock()
	q.items[operationID] = item
	q.mu.Unlock()
	return item, nil
}

func (q *RecheckQueue) Complete(operationID string, evidence model.InspectionEvidence) (Recheck, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	item, ok := q.items[operationID]
	if !ok || item.Status != RecheckPending {
		return Recheck{}, errors.New("recheck is not pending")
	}
	if evidence.Contaminated {
		item.Status = RecheckRepeat
	} else {
		item.Status = RecheckClear
	}
	item.CompletedAt = time.Now().UTC()
	q.items[operationID] = item
	return item, nil
}

func (q *RecheckQueue) Get(operationID string) (Recheck, bool) {
	q.mu.RLock()
	item, ok := q.items[operationID]
	q.mu.RUnlock()
	return item, ok
}
