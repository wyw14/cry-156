package service

import (
	"context"
	"net/http"
	"time"

	"github.com/wyw14/cry-156/internal/model"
	"github.com/wyw14/cry-156/internal/operation"
	"github.com/wyw14/cry-156/internal/weather"
)

func (r *Runtime) IngestWeather(ctx context.Context, observations []model.WeatherObservation) error {
	stream := make(chan model.WeatherObservation, len(observations))
	for _, observation := range observations {
		stream <- observation
	}
	close(stream)
	var deliveryError error
	r.receiver.Consume(ctx, stream, func(observation model.WeatherObservation) {
		if deliveryError == nil {
			deliveryError = r.weather.Record(observation)
		}
	})
	return deliveryError
}

func (r *Runtime) PullWeather(ctx context.Context, operationID, stationID, sourceURL string) (model.WeatherObservation, operation.WeatherDecision, error) {
	client, err := weather.NewClient(http.DefaultClient, sourceURL, 5*time.Second)
	if err != nil {
		return model.WeatherObservation{}, operation.WeatherFail, err
	}
	return r.weather.Pull(ctx, client, r.operations, operationID, stationID)
}

func (r *Runtime) WeatherObservations() []model.WeatherObservation {
	return r.stations.List()
}
