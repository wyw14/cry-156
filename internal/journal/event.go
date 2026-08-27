package journal

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

type Event struct {
	ID          string          `json:"id"`
	OperationID string          `json:"operation_id"`
	Kind        string          `json:"kind"`
	OccurredAt  time.Time       `json:"occurred_at"`
	Payload     json.RawMessage `json:"payload"`
}

func NewEvent(operationID, kind string, payload any) (Event, error) {
	if operationID == "" || kind == "" {
		return Event{}, errors.New("event operation and kind are required")
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return Event{}, err
	}
	return Event{ID: uuid.NewString(), OperationID: operationID, Kind: kind, OccurredAt: time.Now().UTC(), Payload: data}, nil
}

func (e Event) Validate() error {
	if e.ID == "" || e.OperationID == "" || e.Kind == "" {
		return errors.New("event identity is incomplete")
	}
	if e.OccurredAt.IsZero() || !json.Valid(e.Payload) {
		return errors.New("event timestamp or payload is invalid")
	}
	return nil
}

func (e Event) Decode(target any) error {
	if err := e.Validate(); err != nil {
		return err
	}
	return json.Unmarshal(e.Payload, target)
}
