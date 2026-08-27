package runoff

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-156/internal/model"
)

type Monitor struct {
	mu        sync.RWMutex
	incidents []model.Incident
	limit     int64
}

func NewMonitor(limit int64) *Monitor {
	if limit < 1 {
		limit = 10000
	}
	return &Monitor{limit: limit}
}

func (m *Monitor) Observe(operationID string, liters int64) (model.Incident, bool, error) {
	if liters < 0 {
		return model.Incident{}, false, errors.New("runoff reading cannot be negative")
	}
	if liters <= m.limit {
		return model.Incident{}, false, nil
	}
	incident := model.Incident{
		ID: uuid.NewString(), OperationID: operationID, Severity: "critical",
		Message: "runoff containment threshold exceeded", OccurredAt: time.Now().UTC(),
	}
	m.mu.Lock()
	m.incidents = append(m.incidents, incident)
	m.mu.Unlock()
	return incident, true, nil
}

func (m *Monitor) Record(incident model.Incident) error {
	if incident.ID == "" || incident.Message == "" || incident.OccurredAt.IsZero() {
		return errors.New("incident identity is incomplete")
	}
	m.mu.Lock()
	m.incidents = append(m.incidents, incident)
	m.mu.Unlock()
	return nil
}

func (m *Monitor) List() []model.Incident {
	m.mu.RLock()
	incidents := append([]model.Incident(nil), m.incidents...)
	m.mu.RUnlock()
	sort.Slice(incidents, func(i, j int) bool { return incidents[i].OccurredAt.After(incidents[j].OccurredAt) })
	return incidents
}
