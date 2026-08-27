package api

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/wyw14/cry-156/internal/model"
	"github.com/wyw14/cry-156/internal/operation"
)

func (s *Server) listOperations(writer http.ResponseWriter, _ *http.Request) {
	writeJSON(writer, http.StatusOK, s.runtime.Operations())
}

func (s *Server) createOperation(writer http.ResponseWriter, request *http.Request) {
	var input operation.CreateRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, err)
		return
	}
	created, err := s.runtime.CreateOperation(request.Context(), input)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, created)
}

type inspectionRequest struct {
	Inspector     string              `json:"inspector"`
	ClearedZones  []model.SurfaceZone `json:"cleared_zones"`
	Contaminated  bool                `json:"contaminated"`
	StationID     string              `json:"station_id"`
	TemperatureC  float64             `json:"temperature_c"`
	Precipitation string              `json:"precipitation"`
	WindKPH       float64             `json:"wind_kph"`
}

func (s *Server) submitInspection(writer http.ResponseWriter, request *http.Request) {
	var input inspectionRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, err)
		return
	}
	id := chi.URLParam(request, "operationID")
	now := time.Now().UTC()
	evidence := model.InspectionEvidence{
		OperationID: id, Inspector: input.Inspector, ClearedZones: input.ClearedZones,
		Contaminated: input.Contaminated, ObservedAt: now,
	}
	observation := model.WeatherObservation{
		StationID: input.StationID, TemperatureC: input.TemperatureC,
		Precipitation: input.Precipitation, WindKPH: input.WindKPH, ObservedAt: now,
	}
	updated, err := s.runtime.SubmitInspection(id, evidence, observation)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, updated)
}

func (s *Server) issuePermit(writer http.ResponseWriter, request *http.Request) {
	permitValue, err := s.runtime.IssuePermit(chi.URLParam(request, "operationID"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, permitValue)
}

type releaseRequest struct {
	RunoffLiters int64 `json:"runoff_liters"`
}

func (s *Server) releaseOperation(writer http.ResponseWriter, request *http.Request) {
	var input releaseRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, err)
		return
	}
	operationValue, record, err := s.runtime.ReleaseOperation(chi.URLParam(request, "operationID"), input.RunoffLiters)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"operation": operationValue, "runoff": record})
}
