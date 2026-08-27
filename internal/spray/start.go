package spray

import (
	"context"
	"errors"

	"github.com/wyw14/cry-156/internal/fluid"
	"github.com/wyw14/cry-156/internal/model"
)

type Starter struct {
	mixer *fluid.Mixer
}

func NewStarter(mixer *fluid.Mixer) *Starter {
	return &Starter{mixer: mixer}
}

func (s *Starter) Prepare(ctx context.Context, plan model.SprayPlan, observation model.WeatherObservation) ([]fluid.Batch, error) {
	if !plan.Approved {
		return nil, errors.New("spray plan is not approved")
	}
	batches := make([]fluid.Batch, 0, len(plan.Commands))
	for _, command := range plan.OrderedCommands() {
		request := fluid.RequestFromCommand(plan.OperationID, command, observation)
		batch, err := s.mixer.Mix(ctx, request)
		if err != nil {
			for range batches {
				s.mixer.Finish(plan.OperationID)
			}
			return nil, err
		}
		batches = append(batches, batch)
	}
	return batches, nil
}

func (s *Starter) Finish(operationID string) {
	s.mixer.Finish(operationID)
}

func (s *Starter) Capacity() (int64, int64) {
	return s.mixer.Capacity()
}
