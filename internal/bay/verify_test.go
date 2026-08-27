package bay

import (
	"testing"
	"time"
)

func TestBayNotificationAllowsStateLookup(t *testing.T) {
	state := NewState("D91", "H")
	callback := make(chan struct{})
	state.Subscribe(func(Snapshot) {
		_ = state.Snapshot()
		close(callback)
	})
	transition := make(chan struct{})
	go func() {
		state.Transition(Reserved, "operation-91")
		close(transition)
	}()
	select {
	case <-callback:
	case <-time.After(300 * time.Millisecond):
		t.Fatal("bay listener could not query state")
	}
	select {
	case <-transition:
	case <-time.After(300 * time.Millisecond):
		t.Fatal("bay transition did not return")
	}
}
