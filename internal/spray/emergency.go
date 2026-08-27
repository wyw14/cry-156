package spray

import (
	"errors"

	"github.com/wyw14/cry-156/internal/model"
)

type EmergencyResult struct {
	OperationID string        `json:"operation_id"`
	Stopped     []model.Truck `json:"stopped_trucks"`
	Reason      string        `json:"reason"`
}

func (c *Controller) EmergencyStop(operationID, reason string) (EmergencyResult, error) {
	if operationID == "" || reason == "" {
		return EmergencyResult{}, errors.New("operation and emergency reason are required")
	}
	c.mu.Lock()
	if cancel := c.cancel[operationID]; cancel != nil {
		cancel()
		delete(c.cancel, operationID)
	}
	c.mu.Unlock()
	stopped := c.dispatcher.Stop(operationID)
	result := EmergencyResult{OperationID: operationID, Stopped: stopped, Reason: reason}
	if err := c.journal.Record(operationID, "emergency_stop", result); err != nil {
		return EmergencyResult{}, err
	}
	return result, nil
}
