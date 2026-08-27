package weather

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type trackingBody struct {
	io.Reader
	closed bool
}

func (b *trackingBody) Close() error {
	b.closed = true
	return nil
}

type failureDoer struct {
	body *trackingBody
}

func (d failureDoer) Do(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusServiceUnavailable, Body: d.body, Header: make(http.Header)}, nil
}

func TestWeatherClientClosesFailureResponses(t *testing.T) {
	body := &trackingBody{Reader: strings.NewReader("temporarily unavailable")}
	client, err := NewClient(failureDoer{body: body}, "https://weather.invalid/observation", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Fetch(context.Background(), "APRON-10"); err == nil {
		t.Fatal("failure response unexpectedly succeeded")
	}
	if !body.closed {
		t.Fatal("failure response body was not closed")
	}
}
