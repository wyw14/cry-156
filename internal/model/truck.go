package model

import (
	"errors"
	"time"
)

type TruckStatus string

const (
	TruckAvailable TruckStatus = "available"
	TruckAssigned  TruckStatus = "assigned"
	TruckSpraying  TruckStatus = "spraying"
	TruckStopped   TruckStatus = "stopped"
	TruckFaulted   TruckStatus = "faulted"
)

type Truck struct {
	ID           string      `json:"id"`
	Status       TruckStatus `json:"status"`
	SessionID    string      `json:"session_id"`
	OperationID  string      `json:"operation_id,omitempty"`
	Nozzles      []string    `json:"nozzles"`
	TankLiters   int64       `json:"tank_liters"`
	LastSequence uint64      `json:"last_sequence"`
	UpdatedAt    time.Time   `json:"updated_at"`
}

func (t Truck) Validate() error {
	if t.ID == "" || t.SessionID == "" {
		return errors.New("truck and session identifiers are required")
	}
	if len(t.Nozzles) == 0 {
		return errors.New("truck must report nozzles")
	}
	if t.TankLiters < 0 {
		return errors.New("truck tank cannot be negative")
	}
	return nil
}

func (t Truck) Clone() Truck {
	clone := t
	clone.Nozzles = append([]string(nil), t.Nozzles...)
	return clone
}

type TelemetryFrame struct {
	TruckID    string   `json:"truck_id"`
	SessionID  string   `json:"session_id"`
	Sequence   uint64   `json:"sequence"`
	TankLiters int64    `json:"tank_liters"`
	Nozzles    []string `json:"nozzles"`
	Emergency  bool     `json:"emergency"`
}

func (f TelemetryFrame) Validate() error {
	if f.TruckID == "" || f.SessionID == "" || f.Sequence == 0 {
		return errors.New("telemetry identity is incomplete")
	}
	if f.TankLiters < 0 {
		return errors.New("telemetry tank cannot be negative")
	}
	return nil
}

type Incident struct {
	ID          string    `json:"id"`
	OperationID string    `json:"operation_id,omitempty"`
	Severity    string    `json:"severity"`
	Message     string    `json:"message"`
	OccurredAt  time.Time `json:"occurred_at"`
}
