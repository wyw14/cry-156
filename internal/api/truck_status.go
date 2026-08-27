package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (s *Server) listTrucks(writer http.ResponseWriter, request *http.Request) {
	if request.URL.Query().Get("availability") == "available" {
		writeJSON(writer, http.StatusOK, s.runtime.AvailableTrucks())
		return
	}
	writeJSON(writer, http.StatusOK, s.runtime.Trucks())
}

func (s *Server) truckStatus(writer http.ResponseWriter, request *http.Request) {
	truckValue, err := s.runtime.Truck(chi.URLParam(request, "truckID"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, truckValue)
}

func (s *Server) ingestTelemetry(writer http.ResponseWriter, request *http.Request) {
	updated, err := s.runtime.IngestTelemetry(request.Body)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, updated)
}

func (s *Server) listBays(writer http.ResponseWriter, _ *http.Request) {
	writeJSON(writer, http.StatusOK, s.runtime.Bays())
}
