package truck

import (
	"fmt"
	"strings"

	"github.com/wyw14/cry-156/internal/model"
)

type NozzleFault struct {
	TruckID string
	Nozzle  string
	Reason  string
}

func (f *NozzleFault) Error() string {
	if f == nil {
		return "<nil>"
	}
	return fmt.Sprintf("truck %s nozzle %s: %s", f.TruckID, f.Nozzle, f.Reason)
}

type NozzleChecker struct{}

func NewNozzleChecker() NozzleChecker {
	return NozzleChecker{}
}

func (NozzleChecker) Inspect(truck model.Truck) *NozzleFault {
	if len(truck.Nozzles) == 0 {
		return &NozzleFault{TruckID: truck.ID, Nozzle: "unknown", Reason: "no nozzles reported"}
	}
	for _, nozzle := range truck.Nozzles {
		name := strings.TrimSpace(nozzle)
		if name == "" {
			return &NozzleFault{TruckID: truck.ID, Nozzle: "unnamed", Reason: "empty nozzle identity"}
		}
		if strings.HasPrefix(name, "fault:") {
			return &NozzleFault{TruckID: truck.ID, Nozzle: strings.TrimPrefix(name, "fault:"), Reason: "self-check failed"}
		}
	}
	return nil
}

func CheckNozzles(checker NozzleChecker, truck model.Truck) error {
	fault := checker.Inspect(truck)
	if fault == nil {
		return nil
	}
	return fault
}

func Healthy(truck model.Truck) bool {
	return CheckNozzles(NewNozzleChecker(), truck) == nil
}
