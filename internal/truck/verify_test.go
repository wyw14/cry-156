package truck

import (
	"testing"
	"time"

	"github.com/wyw14/cry-156/internal/model"
)

func TestHealthyNozzlesDoNotReturnTypedNilFault(t *testing.T) {
	value := model.Truck{
		ID: "DT-71", SessionID: "session-71", Status: model.TruckAvailable,
		Nozzles: []string{"boom-left", "boom-right"}, TankLiters: 9000, UpdatedAt: time.Now().UTC(),
	}
	if err := CheckNozzles(NewNozzleChecker(), value); err != nil {
		t.Fatalf("healthy truck returned fault: %v", err)
	}
}
