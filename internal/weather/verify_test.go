package weather

import (
	"context"
	"testing"
	"time"

	"github.com/wyw14/cry-156/internal/model"
)

func TestClosedWeatherStreamProducesNoObservation(t *testing.T) {
	stream := make(chan model.WeatherObservation)
	close(stream)
	receiver := NewReceiver()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	delivered := 0
	receiver.Consume(ctx, stream, func(model.WeatherObservation) { delivered++ })
	count, closed := receiver.Stats()
	if delivered != 0 || count != 0 {
		t.Fatalf("closed stream delivered %d zero observations", delivered)
	}
	if !closed {
		t.Fatal("receiver did not mark the stream closed")
	}
}
