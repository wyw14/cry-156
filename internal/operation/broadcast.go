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

func (b *Broadcaster) Publish(operation model.Operation) {
	b.mu.Lock()
	subscribers := make([]subscriber, 0, len(b.subscribers))
	for _, entry := range b.subscribers {
		subscribers = append(subscribers, entry)
	}
	b.mu.Unlock()
	for _, entry := range subscribers {
		select {
		case entry.channel <- operation.Clone():
		default:
			select {
			case <-entry.channel:
			default:
			}
			select {
			case entry.channel <- operation.Clone():
			default:
			}
		}
	}
}

func (b *Broadcaster) Count() int {
	b.mu.Lock()
	count := len(b.subscribers)
	b.mu.Unlock()
	return count
}
