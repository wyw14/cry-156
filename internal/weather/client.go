package weather

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/wyw14/cry-156/internal/model"
)

type HTTPDoer interface {
	Do(*http.Request) (*http.Response, error)
}

type Client struct {
	doer    HTTPDoer
	baseURL string
	timeout time.Duration
}

func NewClient(doer HTTPDoer, baseURL string, timeout time.Duration) (*Client, error) {
	if doer == nil {
		doer = http.DefaultClient
	}
	parsed, err := url.Parse(baseURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, errors.New("weather base URL is invalid")
	}
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	return &Client{doer: doer, baseURL: parsed.String(), timeout: timeout}, nil
}

func (c *Client) Fetch(ctx context.Context, stationID string) (model.WeatherObservation, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	endpoint, err := url.Parse(c.baseURL)
	if err != nil {
		return model.WeatherObservation{}, err
	}
	query := endpoint.Query()
	query.Set("station", stationID)
	endpoint.RawQuery = query.Encode()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return model.WeatherObservation{}, err
	}
	response, err := c.doer.Do(request)
	if err != nil {
		return model.WeatherObservation{}, err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
		return model.WeatherObservation{}, fmt.Errorf("weather source status %d: %s", response.StatusCode, string(body))
	}
	var observation model.WeatherObservation
	decoder := json.NewDecoder(io.LimitReader(response.Body, 64*1024))
	if err := decoder.Decode(&observation); err != nil {
		return model.WeatherObservation{}, fmt.Errorf("decode weather response: %w", err)
	}
	return observation, nil
}
