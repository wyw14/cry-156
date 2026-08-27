package model

import (
	"errors"
	"sort"
)

type SurfaceZone string

const (
	ZoneLeftWing  SurfaceZone = "left_wing"
	ZoneRightWing SurfaceZone = "right_wing"
	ZoneTail      SurfaceZone = "tail"
	ZoneFuselage  SurfaceZone = "fuselage"
	ZoneNose      SurfaceZone = "nose"
)

type AircraftProfile struct {
	TypeCode       string        `json:"type_code"`
	WakeClass      string        `json:"wake_class"`
	LengthMeters   float64       `json:"length_meters"`
	SpanMeters     float64       `json:"span_meters"`
	RequiredZones  []SurfaceZone `json:"required_zones"`
	MinimumBaySize string        `json:"minimum_bay_size"`
}

func (p AircraftProfile) Validate() error {
	if p.TypeCode == "" || p.WakeClass == "" {
		return errors.New("aircraft type and wake class are required")
	}
	if p.LengthMeters <= 0 || p.SpanMeters <= 0 {
		return errors.New("aircraft dimensions must be positive")
	}
	if len(p.RequiredZones) == 0 {
		return errors.New("aircraft needs at least one surface zone")
	}
	seen := map[SurfaceZone]bool{}
	for _, zone := range p.RequiredZones {
		if seen[zone] {
			return errors.New("aircraft surface zones must be unique")
		}
		seen[zone] = true
	}
	return nil
}

func (p AircraftProfile) Zones() []SurfaceZone {
	zones := append([]SurfaceZone(nil), p.RequiredZones...)
	sort.Slice(zones, func(i, j int) bool { return zones[i] < zones[j] })
	return zones
}

type AircraftIdentity struct {
	Registration string `json:"registration"`
	Flight       string `json:"flight"`
	TypeCode     string `json:"type_code"`
}

func (a AircraftIdentity) Validate() error {
	if a.Registration == "" {
		return errors.New("aircraft registration is required")
	}
	if a.TypeCode == "" {
		return errors.New("aircraft type code is required")
	}
	return nil
}
