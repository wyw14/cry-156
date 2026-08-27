package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/wyw14/cry-156/internal/bay"
	"github.com/wyw14/cry-156/internal/operation"
	"github.com/wyw14/cry-156/internal/truck"
)

type errorResponse struct {
	Error string `json:"error"`
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(value)
}

func writeError(writer http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	switch {
	case errors.Is(err, operation.ErrOperationNotFound), errors.Is(err, bay.ErrUnknownBay), errors.Is(err, truck.ErrUnknownTruck):
		status = http.StatusNotFound
	case errors.Is(err, bay.ErrBayUnavailable), errors.Is(err, truck.ErrTruckBusy):
		status = http.StatusConflict
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		status = http.StatusRequestTimeout
	}
	writeJSON(writer, status, errorResponse{Error: err.Error()})
}

func decodeJSON(request *http.Request, target any) error {
	decoder := json.NewDecoder(io.LimitReader(request.Body, 1024*1024))
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}
