package spray

import (
	"context"
	"errors"
	"time"

	"github.com/wyw14/cry-156/internal/model"
	"github.com/wyw14/cry-156/internal/truck"
)

type CommandResult struct {
	OperationID string            `json:"operation_id"`
	Command     model.ZoneCommand `json:"command"`
	StartedAt   time.Time         `json:"started_at"`
	CompletedAt time.Time         `json:"completed_at"`
	Error       string            `json:"error,omitempty"`
}

type Worker struct {
	dispatcher *truck.Dispatcher
}

func NewWorker(dispatcher *truck.Dispatcher) *Worker {
	return &Worker{dispatcher: dispatcher}
}

func (w *Worker) Run(ctx context.Context, plan model.SprayPlan, emit func(CommandResult)) error {
	if !plan.Approved {
		return errors.New("cannot execute unapproved plan")
	}
	for _, command := range plan.OrderedCommands() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		result := CommandResult{OperationID: plan.OperationID, Command: command, StartedAt: time.Now().UTC()}
		_, err := w.dispatcher.MarkSpraying(command.TruckID, plan.OperationID)
		if err != nil && !errors.Is(err, truck.ErrTruckBusy) {
			result.Error = err.Error()
		}
		select {
		case <-ctx.Done():
			result.Error = ctx.Err().Error()
			result.CompletedAt = time.Now().UTC()
			w.record(result, emit)
			return ctx.Err()
		case <-time.After(5 * time.Millisecond):
		}
		result.CompletedAt = time.Now().UTC()
		w.record(result, emit)
	}
	return nil
}

func (w *Worker) record(result CommandResult, emit func(CommandResult)) {
	if emit != nil {
		emit(result)
	}
}
