package aircraft

import (
	"fmt"
	"strings"

	"github.com/wyw14/cry-156/internal/model"
)

type BayEnvelope struct {
	SizeClass       string  `json:"size_class"`
	MaxLengthMeters float64 `json:"max_length_meters"`
	MaxSpanMeters   float64 `json:"max_span_meters"`
}

func (e BayEnvelope) Accepts(profile model.AircraftProfile) bool {
	if profile.LengthMeters > e.MaxLengthMeters || profile.SpanMeters > e.MaxSpanMeters {
		return false
	}
	classes := map[string]int{"M": 1, "H": 2, "J": 3}
	return classes[strings.ToUpper(e.SizeClass)] >= classes[strings.ToUpper(profile.MinimumBaySize)]
}

func ValidateRegistration(identity model.AircraftIdentity, profile model.AircraftProfile) error {
	if err := identity.Validate(); err != nil {
		return err
	}
	if NormalizeTypeCode(identity.TypeCode) != NormalizeTypeCode(profile.TypeCode) {
		return fmt.Errorf("registration type %s does not match profile %s", identity.TypeCode, profile.TypeCode)
	}
	return nil
}
