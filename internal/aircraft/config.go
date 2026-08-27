package aircraft

import (
	"fmt"
	"strings"

	"github.com/wyw14/cry-156/internal/model"
)

func NormalizeTypeCode(value string) string {
	return strings.ToUpper(strings.TrimSpace(value))
}

func BuildProfile(code, wake string, length, span float64, bay string, zones ...model.SurfaceZone) (model.AircraftProfile, error) {
	profile := model.AircraftProfile{
		TypeCode:       NormalizeTypeCode(code),
		WakeClass:      strings.ToUpper(strings.TrimSpace(wake)),
		LengthMeters:   length,
		SpanMeters:     span,
		MinimumBaySize: strings.ToUpper(strings.TrimSpace(bay)),
		RequiredZones:  append([]model.SurfaceZone(nil), zones...),
	}
	if err := profile.Validate(); err != nil {
		return model.AircraftProfile{}, fmt.Errorf("profile %s: %w", code, err)
	}
	return profile, nil
}

func DefaultProfiles() ([]model.AircraftProfile, error) {
	definitions := []struct {
		code   string
		wake   string
		length float64
		span   float64
		bay    string
		zones  []model.SurfaceZone
	}{
		{"A320", "M", 37.57, 35.8, "M", []model.SurfaceZone{model.ZoneLeftWing, model.ZoneRightWing, model.ZoneTail, model.ZoneFuselage}},
		{"B738", "M", 39.5, 35.8, "M", []model.SurfaceZone{model.ZoneLeftWing, model.ZoneRightWing, model.ZoneTail, model.ZoneFuselage}},
		{"A359", "H", 66.8, 64.75, "H", []model.SurfaceZone{model.ZoneLeftWing, model.ZoneRightWing, model.ZoneTail, model.ZoneFuselage, model.ZoneNose}},
		{"B77W", "H", 73.86, 64.8, "H", []model.SurfaceZone{model.ZoneLeftWing, model.ZoneRightWing, model.ZoneTail, model.ZoneFuselage, model.ZoneNose}},
	}
	profiles := make([]model.AircraftProfile, 0, len(definitions))
	for _, definition := range definitions {
		profile, err := BuildProfile(definition.code, definition.wake, definition.length, definition.span, definition.bay, definition.zones...)
		if err != nil {
			return nil, err
		}
		profiles = append(profiles, profile)
	}
	return profiles, nil
}
