package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/wyw14/cry-156/internal/model"
)

type weatherIngestRequest struct {
	Observations []model.WeatherObservation `json:"observations"`
}

func (s *Server) ingestWeather(writer http.ResponseWriter, request *http.Request) {
	var input weatherIngestRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, err)
		return
	}
	if err := s.runtime.IngestWeather(request.Context(), input.Observations); err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, s.runtime.WeatherObservations())
}

func (s *Server) listWeather(writer http.ResponseWriter, _ *http.Request) {
	writeJSON(writer, http.StatusOK, s.runtime.WeatherObservations())
}

type weatherPullRequest struct {
	StationID string `json:"station_id"`
	SourceURL string `json:"source_url"`
}

func (s *Server) pullWeather(writer http.ResponseWriter, request *http.Request) {
	var input weatherPullRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, err)
		return
	}
	observation, decision, err := s.runtime.PullWeather(
		request.Context(), chi.URLParam(request, "operationID"), input.StationID, input.SourceURL,
	)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"observation": observation, "decision": decision})
}
