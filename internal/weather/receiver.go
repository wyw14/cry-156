package weather

import (
	"context"
	"sync"

	"github.com/wyw14/cry-156/internal/model"
)

type Receiver struct {
	mu        sync.Mutex
	delivered uint64
	closed    bool
}

func NewReceiver() *Receiver {
	return &Receiver{}
}

func (r *Receiver) Consume(ctx context.Context, stream <-chan model.WeatherObservation, deliver func(model.WeatherObservation)) {
	for {
		select {
		case <-ctx.Done():
			return
		case observation, ok := <-stream:
			if !ok {
				r.mu.Lock()
				r.closed = true
				r.mu.Unlock()
				return
			}
			deliver(observation)
			r.mu.Lock()
			r.delivered++
			r.mu.Unlock()
		}
	}
}

func (r *Receiver) Stats() (uint64, bool) {
	r.mu.Lock()
	delivered, closed := r.delivered, r.closed
	r.mu.Unlock()
	return delivered, closed
}
