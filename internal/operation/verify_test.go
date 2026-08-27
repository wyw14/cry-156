package operation

import (
	"testing"
	"time"

	"github.com/wyw14/cry-156/internal/model"
)

func TestSlowOperationStreamCannotDelayEmergencyStop(t *testing.T) {
	broadcaster := NewBroadcaster()
	_ = broadcaster.Subscribe(1)
	broadcaster.Publish(model.Operation{ID: "operation-06", State: model.StateSpraying})
	finished := make(chan struct{})
	go func() {
		broadcaster.Publish(model.Operation{ID: "operation-06", State: model.StateStopped})
		close(finished)
	}()
	select {
	case <-finished:
	case <-time.After(200 * time.Millisecond):
		t.Fatal("slow operation stream delayed emergency stop publication")
	}
}
