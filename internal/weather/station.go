package weather

import (
	"errors"
	"sort"
	"sync"

	"github.com/wyw14/cry-156/internal/model"
)

var ErrNoWeather = errors.New("no weather observation")

type StationStore struct {
	mu     sync.RWMutex
	latest map[string]model.WeatherObservation
}

func NewStationStore() *StationStore {
	return &StationStore{latest: make(map[string]model.WeatherObservation)}
}

func (s *StationStore) Record(observation model.WeatherObservation) error {
	if observation.StationID == "" || observation.ObservedAt.IsZero() {
		return errors.New("station and observation time are required")
	}
	s.mu.Lock()
	current, exists := s.latest[observation.StationID]
	if !exists || observation.ObservedAt.After(current.ObservedAt) {
		s.latest[observation.StationID] = observation
	}
	s.mu.Unlock()
	return nil
}

func (s *StationStore) Latest(stationID string) (model.WeatherObservation, error) {
	s.mu.RLock()
	observation, ok := s.latest[stationID]
	s.mu.RUnlock()
	if !ok {
		return model.WeatherObservation{}, ErrNoWeather
	}
	return observation, nil
}

func (s *StationStore) List() []model.WeatherObservation {
	s.mu.RLock()
	observations := make([]model.WeatherObservation, 0, len(s.latest))
	for _, observation := range s.latest {
		observations = append(observations, observation)
	}
	s.mu.RUnlock()
	sort.Slice(observations, func(i, j int) bool { return observations[i].StationID < observations[j].StationID })
	return observations
}
