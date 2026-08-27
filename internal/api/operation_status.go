package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (s *Server) operationStatus(writer http.ResponseWriter, request *http.Request) {
	operationValue, err := s.runtime.Operation(chi.URLParam(request, "operationID"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, operationValue)
}

func (s *Server) listHoldover(writer http.ResponseWriter, _ *http.Request) {
	writeJSON(writer, http.StatusOK, s.runtime.Holdovers())
}

func (s *Server) listPermits(writer http.ResponseWriter, _ *http.Request) {
	writeJSON(writer, http.StatusOK, s.runtime.Permits())
}

func (s *Server) listIncidents(writer http.ResponseWriter, _ *http.Request) {
	writeJSON(writer, http.StatusOK, s.runtime.Incidents())
}

func (s *Server) listRunoff(writer http.ResponseWriter, _ *http.Request) {
	writeJSON(writer, http.StatusOK, s.runtime.RunoffRecords())
}
