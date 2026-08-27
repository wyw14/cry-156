package inspection

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-156/internal/model"
)

var ErrIncompleteInspection = errors.New("inspection does not cover every required zone")

type Store struct {
	mu       sync.RWMutex
	evidence map[string]model.InspectionEvidence
}

func NewStore() *Store {
	return &Store{evidence: make(map[string]model.InspectionEvidence)}
}

func Validate(evidence model.InspectionEvidence, required []model.SurfaceZone) error {
	if evidence.OperationID == "" || evidence.Inspector == "" {
		return errors.New("inspection operation and inspector are required")
	}
	if evidence.ObservedAt.IsZero() {
		return errors.New("inspection observation time is required")
	}
	cleared := make(map[model.SurfaceZone]bool, len(evidence.ClearedZones))
	for _, zone := range evidence.ClearedZones {
		cleared[zone] = true
	}
	for _, zone := range required {
		if !cleared[zone] {
			return ErrIncompleteInspection
		}
	}
	return nil
}

func (s *Store) Record(evidence model.InspectionEvidence, required []model.SurfaceZone) error {
	if evidence.ObservedAt.IsZero() {
		evidence.ObservedAt = time.Now().UTC()
	}
	if err := Validate(evidence, required); err != nil {
		return err
	}
	evidence.ClearedZones = append([]model.SurfaceZone(nil), evidence.ClearedZones...)
	s.mu.Lock()
	s.evidence[evidence.OperationID] = evidence
	s.mu.Unlock()
	return nil
}

func (s *Store) Get(operationID string) (model.InspectionEvidence, bool) {
	s.mu.RLock()
	evidence, ok := s.evidence[operationID]
	s.mu.RUnlock()
	evidence.ClearedZones = append([]model.SurfaceZone(nil), evidence.ClearedZones...)
	return evidence, ok
}

func (s *Store) List() []model.InspectionEvidence {
	s.mu.RLock()
	items := make([]model.InspectionEvidence, 0, len(s.evidence))
	for _, evidence := range s.evidence {
		evidence.ClearedZones = append([]model.SurfaceZone(nil), evidence.ClearedZones...)
		items = append(items, evidence)
	}
	s.mu.RUnlock()
	sort.Slice(items, func(i, j int) bool { return items[i].ObservedAt.Before(items[j].ObservedAt) })
	return items
}
