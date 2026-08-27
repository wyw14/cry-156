package operation

import (
	"context"
	"errors"
	"time"

	"github.com/wyw14/cry-156/internal/model"
	"github.com/wyw14/cry-156/internal/weather"
)

type WeatherGate struct {
	evaluator *weather.Evaluator
	stations  *weather.StationStore
	policy    HoldPolicy
}

func NewWeatherGate(evaluator *weather.Evaluator, stations *weather.StationStore) *WeatherGate {
	return &WeatherGate{evaluator: evaluator, stations: stations, policy: NewHoldPolicy()}
}

func (g *WeatherGate) Record(observation model.WeatherObservation) error {
	if err := g.evaluator.Evaluate(observation); err != nil && !weather.IsRecoverable(err) {
		return err
	}
	return g.stations.Record(observation)
}

func (g *WeatherGate) Evaluate(store *Store, operationID, stationID string) (model.WeatherObservation, WeatherDecision, error) {
	observation, err := g.stations.Latest(stationID)
	if err != nil {
		return model.WeatherObservation{}, WeatherFail, err
	}
	evaluation := g.evaluator.Evaluate(observation)
	if _, err := g.policy.Apply(store, operationID, evaluation); err != nil {
		return model.WeatherObservation{}, WeatherFail, err
	}
	return observation, g.policy.Decide(evaluation), evaluation
}

func (g *WeatherGate) Pull(ctx context.Context, client *weather.Client, store *Store, operationID, stationID string) (model.WeatherObservation, WeatherDecision, error) {
	observation, err := client.Fetch(ctx, stationID)
	if err != nil {
		return model.WeatherObservation{}, WeatherFail, err
	}
	if err := g.stations.Record(observation); err != nil {
		return model.WeatherObservation{}, WeatherFail, err
	}
	return g.Evaluate(store, operationID, stationID)
}

func CurrentObservation(stationID string) model.WeatherObservation {
	return model.WeatherObservation{
		StationID: stationID, TemperatureC: -4, Precipitation: "snow",
		WindKPH: 12, ObservedAt: time.Now().UTC(),
	}
}

func EnsureProceed(decision WeatherDecision, err error) error {
	if decision == WeatherProceed && err == nil {
		return nil
	}
	if err != nil {
		return err
	}
	return errors.New("weather does not allow spraying")
}
