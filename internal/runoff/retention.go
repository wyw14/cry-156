package runoff

import (
	"sort"
	"sync"
	"time"
)

type Retention struct {
	mu      sync.Mutex
	records []DrainRecord
	keepFor time.Duration
}

func NewRetention(keepFor time.Duration) *Retention {
	if keepFor <= 0 {
		keepFor = 30 * 24 * time.Hour
	}
	return &Retention{keepFor: keepFor}
}

func (r *Retention) Add(record DrainRecord) {
	r.mu.Lock()
	r.records = append(r.records, record)
	sort.Slice(r.records, func(i, j int) bool { return r.records[i].ClosedAt.Before(r.records[j].ClosedAt) })
	r.mu.Unlock()
}

func (r *Retention) Prune(now time.Time) []DrainRecord {
	cutoff := now.Add(-r.keepFor)
	r.mu.Lock()
	index := 0
	for index < len(r.records) && r.records[index].ClosedAt.Before(cutoff) {
		index++
	}
	removed := append([]DrainRecord(nil), r.records[:index]...)
	r.records = append([]DrainRecord(nil), r.records[index:]...)
	r.mu.Unlock()
	return removed
}

func (r *Retention) List() []DrainRecord {
	r.mu.Lock()
	records := append([]DrainRecord(nil), r.records...)
	r.mu.Unlock()
	return records
}
