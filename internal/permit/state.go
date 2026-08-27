package permit

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-156/internal/model"
)

type Registry struct {
	mu      sync.RWMutex
	permits map[string]model.ReleasePermit
}

func NewRegistry() *Registry {
	return &Registry{permits: make(map[string]model.ReleasePermit)}
}

func (r *Registry) Put(permit model.ReleasePermit) error {
	if permit.ID == "" || permit.OperationID == "" || permit.ExpiresAt.IsZero() {
		return errors.New("permit identity and expiry are required")
	}
	r.mu.Lock()
	r.permits[permit.OperationID] = permit
	r.mu.Unlock()
	return nil
}

func (r *Registry) Get(operationID string) (model.ReleasePermit, bool) {
	r.mu.RLock()
	permit, ok := r.permits[operationID]
	r.mu.RUnlock()
	return permit, ok
}

func (r *Registry) Revoke(operationID, reason string) (model.ReleasePermit, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	permit, ok := r.permits[operationID]
	if !ok {
		return model.ReleasePermit{}, errors.New("permit not found")
	}
	permit.Revoked = true
	permit.Reason = reason
	r.permits[operationID] = permit
	return permit, nil
}

func (r *Registry) List() []model.ReleasePermit {
	r.mu.RLock()
	permits := make([]model.ReleasePermit, 0, len(r.permits))
	for _, permit := range r.permits {
		permits = append(permits, permit)
	}
	r.mu.RUnlock()
	sort.Slice(permits, func(i, j int) bool { return permits[i].IssuedAt.Before(permits[j].IssuedAt) })
	return permits
}

func (r *Registry) Expire(now time.Time) []model.ReleasePermit {
	expired := make([]model.ReleasePermit, 0)
	for _, permit := range r.List() {
		if !permit.Revoked && !permit.ExpiresAt.After(now) {
			revoked, err := r.Revoke(permit.OperationID, "holdover elapsed")
			if err == nil {
				expired = append(expired, revoked)
			}
		}
	}
	return expired
}
