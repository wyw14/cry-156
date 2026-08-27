package weather

import (
	"errors"
	"testing"
	"time"

	"github.com/wyw14/cry-156/internal/model"
)

func TestWindHoldIdentityCrossesServiceBoundary(t *testing.T) {
	evaluator := DefaultEvaluator()
	err := evaluator.Evaluate(model.WeatherObservation{
		StationID: "APRON-08", TemperatureC: -3, Precipitation: "snow",
		WindKPH: 70, ObservedAt: time.Now().UTC(),
	})
	if !errors.Is(err, ErrWindTemporarilyUnsafe) {
		t.Fatalf("wind hold identity was lost: %v", err)
	}
	if !IsRecoverable(err) {
		t.Fatalf("wind hold was classified as permanent: %v", err)
	}
}
