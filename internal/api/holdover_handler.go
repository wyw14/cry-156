package api

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/wyw14/cry-156/internal/model"
)

type recheckRequest struct {
	Reason string `json:"reason"`
}

func (s *Server) requestRecheck(writer http.ResponseWriter, request *http.Request) {
	var input recheckRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, err)
		return
	}
	if err := s.runtime.RequestRecheck(chi.URLParam(request, "operationID"), input.Reason); err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, map[string]string{"status": "recheck_pending"})
}

type completeRecheckRequest struct {
	Inspector    string              `json:"inspector"`
	ClearedZones []model.SurfaceZone `json:"cleared_zones"`
	Contaminated bool                `json:"contaminated"`
	Minutes      int                 `json:"minutes"`
}

func (s *Server) completeRecheck(writer http.ResponseWriter, request *http.Request) {
	var input completeRecheckRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, err)
		return
	}
	id := chi.URLParam(request, "operationID")
	evidence := model.InspectionEvidence{
		OperationID: id, Inspector: input.Inspector, ClearedZones: input.ClearedZones,
		Contaminated: input.Contaminated, ObservedAt: time.Now().UTC(),
	}
	window, err := s.runtime.CompleteRecheck(id, evidence, time.Duration(input.Minutes)*time.Minute)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, window)
}

func (s *Server) listInspections(writer http.ResponseWriter, _ *http.Request) {
	writeJSON(writer, http.StatusOK, s.runtime.Inspections())
}
