package operation

import (
	"sync"

	"github.com/wyw14/cry-156/internal/model"
)

type Subscription struct {
	ID      uint64
	Updates <-chan model.Operation
	cancel  func()
}

func (s Subscription) Cancel() {
	if s.cancel != nil {
		s.cancel()
	}
}

type subscriber struct {
	channel chan model.Operation
}

type Broadcaster struct {
	mu          sync.Mutex
	next        uint64
	subscribers map[uint64]subscriber
}

func NewBroadcaster() *Broadcaster {
	return &Broadcaster{subscribers: make(map[uint64]subscriber)}
}

func (b *Broadcaster) Subscribe(buffer int) Subscription {
	if buffer < 1 {
		buffer = 1
	}
	channel := make(chan model.Operation, buffer)
	b.mu.Lock()
	b.next++
	id := b.next
	b.subscribers[id] = subscriber{channel: channel}
	b.mu.Unlock()
	return Subscription{ID: id, Updates: channel, cancel: func() { b.remove(id) }}
}

func (b *Broadcaster) remove(id uint64) {
	b.mu.Lock()
	entry, ok := b.subscribers[id]
	if ok {
		delete(b.subscribers, id)
		close(entry.channel)
	}
	b.mu.Unlock()
}

// Publish fans an operation update out to every subscriber.
//
// The send is non-blocking on purpose: a slow consumer (e.g. a bay screen
// streaming /api/operations/stream over a poor network that cannot drain its
// buffer) must never be allowed to stall the control plane. State transitions
// such as an emergency stop route through Store.Update -> Publish, so a
// blocking send here would delay device control until the lagging subscriber
// caught up. The store holds the authoritative state; a dropped notification is
// recovered by the next publish, the SSE heartbeat, or the polling clients.
func (b *Broadcaster) Publish(operation model.Operation) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, entry := range b.subscribers {
		select {
		case entry.channel <- operation.Clone():
		default:
			// Subscriber buffer is full; drop this update rather than block
			// the publisher and every pending state transition behind it.
		}
	}
}

func (b *Broadcaster) Count() int {
	b.mu.Lock()
	count := len(b.subscribers)
	b.mu.Unlock()
	return count
}
