package api

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/wyw14/cry-156/internal/model"
	"github.com/wyw14/cry-156/internal/spray"
)

type moveRequest struct {
	BayID string `json:"bay_id"`
}

func (s *Server) moveAircraft(writer http.ResponseWriter, request *http.Request) {
	var input moveRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, err)
		return
	}
	operationValue, err := s.runtime.Operation(chi.URLParam(request, "operationID"))
	if err != nil {
		writeError(writer, err)
		return
	}
	if operationValue.BayID != input.BayID {
		writeError(writer, errors.New("operation is already positioned in another deicing bay"))
		return
	}
	writeJSON(writer, http.StatusOK, operationValue)
}

func (s *Server) previewSpray(writer http.ResponseWriter, request *http.Request) {
	var input spray.PreviewRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, err)
		return
	}
	preview, err := s.runtime.PreviewSpray(chi.URLParam(request, "operationID"), input)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, preview)
}

type emergencyRequest struct {
	Reason string `json:"reason"`
}

func (s *Server) emergencyStop(writer http.ResponseWriter, request *http.Request) {
	var input emergencyRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, err)
		return
	}
	updated, err := s.runtime.EmergencyStop(chi.URLParam(request, "operationID"), input.Reason)
	if err != nil && !errors.Is(err, model.ErrInvalidTransition) {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, updated)
}
