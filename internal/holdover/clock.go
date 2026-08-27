package holdover

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-156/internal/model"
)

type timerHandle interface {
	Channel() <-chan time.Time
	Stop() bool
	Reset(time.Duration) bool
}

type stdlibTimer struct {
	timer *time.Timer
}

func (t *stdlibTimer) Channel() <-chan time.Time {
	return t.timer.C
}

func (t *stdlibTimer) Stop() bool {
	return t.timer.Stop()
}

func (t *stdlibTimer) Reset(duration time.Duration) bool {
	return t.timer.Reset(duration)
}

type timerFactory func(time.Duration) timerHandle

type Clock struct {
	mu        sync.Mutex
	timer     timerHandle
	factory   timerFactory
	window    model.HoldoverWindow
	remaining time.Duration
}

func NewClock() *Clock {
	return newClockWithFactory(func(duration time.Duration) timerHandle {
		return &stdlibTimer{timer: time.NewTimer(duration)}
	})
}

func newClockWithFactory(factory timerFactory) *Clock {
	return &Clock{factory: factory}
}

func (c *Clock) Start(window model.HoldoverWindow) error {
	duration := time.Until(window.ExpiresAt)
	if window.OperationID == "" || duration <= 0 {
		return errors.New("holdover window is not active")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.stopAndDrainLocked()
	c.timer = c.factory(duration)
	c.window = window
	c.window.Paused = false
	c.remaining = duration
	return nil
}

func (c *Clock) Pause(reason string) (model.HoldoverWindow, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.timer == nil || c.window.OperationID == "" {
		return model.HoldoverWindow{}, errors.New("holdover clock is not running")
	}
	c.remaining = time.Until(c.window.ExpiresAt)
	if c.remaining < 0 {
		c.remaining = 0
	}
	c.stopAndDrainLocked()
	c.window.Paused = true
	c.window.Reason = reason
	return c.window, nil
}

func (c *Clock) Resume(duration time.Duration) (model.HoldoverWindow, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.timer == nil || !c.window.Paused {
		return model.HoldoverWindow{}, errors.New("holdover clock is not paused")
	}
	if duration <= 0 {
		duration = c.remaining
	}
	if duration <= 0 {
		return model.HoldoverWindow{}, errors.New("holdover duration is exhausted")
	}
	c.stopAndDrainLocked()
	c.timer.Reset(duration)
	now := time.Now().UTC()
	c.window.StartsAt = now
	c.window.ExpiresAt = now.Add(duration)
	c.window.Paused = false
	c.window.Reason = ""
	c.remaining = duration
	return c.window, nil
}

func (c *Clock) Wait(ctx context.Context) error {
	c.mu.Lock()
	if c.timer == nil {
		c.mu.Unlock()
		return errors.New("holdover clock is not running")
	}
	channel := c.timer.Channel()
	c.mu.Unlock()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-channel:
		return nil
	}
}

func (c *Clock) Snapshot() model.HoldoverWindow {
	c.mu.Lock()
	window := c.window
	c.mu.Unlock()
	return window
}

func (c *Clock) stopAndDrainLocked() {
	if c.timer == nil {
		return
	}
	if !c.timer.Stop() {
		select {
		case <-c.timer.Channel():
		default:
		}
	}
}
