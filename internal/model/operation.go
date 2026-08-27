package model

import (
	"errors"
	"time"
)

type Operation struct {
	ID             string             `json:"id"`
	Aircraft       AircraftIdentity   `json:"aircraft"`
	Profile        AircraftProfile    `json:"profile"`
	BayID          string             `json:"bay_id"`
	State          OperationState     `json:"state"`
	Plan           SprayPlan          `json:"plan"`
	Inspection     InspectionEvidence `json:"inspection"`
	Holdover       HoldoverWindow     `json:"holdover"`
	Permit         ReleasePermit      `json:"permit"`
	CreatedAt      time.Time          `json:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"`
	FailureMessage string             `json:"failure_message,omitempty"`
}

func (o Operation) Validate() error {
	if o.ID == "" {
		return errors.New("operation id is required")
	}
	if err := o.Aircraft.Validate(); err != nil {
		return err
	}
	if err := o.Profile.Validate(); err != nil {
		return err
	}
	if o.BayID == "" {
		return errors.New("operation bay is required")
	}
	return nil
}

func (o Operation) Clone() Operation {
	clone := o
	clone.Profile.RequiredZones = append([]SurfaceZone(nil), o.Profile.RequiredZones...)
	clone.Plan = o.Plan.Clone()
	clone.Inspection.ClearedZones = append([]SurfaceZone(nil), o.Inspection.ClearedZones...)
	return clone
}

type InspectionEvidence struct {
	OperationID  string        `json:"operation_id"`
	Inspector    string        `json:"inspector"`
	ClearedZones []SurfaceZone `json:"cleared_zones"`
	Contaminated bool          `json:"contaminated"`
	ObservedAt   time.Time     `json:"observed_at"`
}

type WeatherObservation struct {
	StationID     string    `json:"station_id"`
	TemperatureC  float64   `json:"temperature_c"`
	Precipitation string    `json:"precipitation"`
	WindKPH       float64   `json:"wind_kph"`
	ObservedAt    time.Time `json:"observed_at"`
}

type HoldoverWindow struct {
	OperationID string    `json:"operation_id"`
	StartsAt    time.Time `json:"starts_at"`
	ExpiresAt   time.Time `json:"expires_at"`
	Paused      bool      `json:"paused"`
	Reason      string    `json:"reason,omitempty"`
}

func (w HoldoverWindow) Active(at time.Time) bool {
	return !w.Paused && !w.ExpiresAt.IsZero() && at.Before(w.ExpiresAt)
}

type ReleasePermit struct {
	ID          string    `json:"id"`
	OperationID string    `json:"operation_id"`
	IssuedAt    time.Time `json:"issued_at"`
	ExpiresAt   time.Time `json:"expires_at"`
	Revoked     bool      `json:"revoked"`
	Reason      string    `json:"reason,omitempty"`
}

func (p ReleasePermit) Valid(at time.Time) bool {
	return p.ID != "" && !p.Revoked && at.Before(p.ExpiresAt)
}
