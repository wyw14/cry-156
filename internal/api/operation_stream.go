package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func (s *Server) operationStream(writer http.ResponseWriter, request *http.Request) {
	flusher, ok := writer.(http.Flusher)
	if !ok {
		writeError(writer, fmt.Errorf("streaming is unavailable"))
		return
	}
	writer.Header().Set("Content-Type", "text/event-stream")
	writer.Header().Set("Cache-Control", "no-cache")
	writer.Header().Set("Connection", "keep-alive")
	subscription := s.runtime.SubscribeOperations(8)
	defer subscription.Cancel()
	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()
	for {
		select {
		case <-request.Context().Done():
			return
		case operationValue, open := <-subscription.Updates:
			if !open {
				return
			}
			payload, err := json.Marshal(operationValue)
			if err != nil {
				return
			}
			_, _ = fmt.Fprintf(writer, "event: operation\ndata: %s\n\n", payload)
			flusher.Flush()
		case <-heartbeat.C:
			_, _ = fmt.Fprint(writer, ": keepalive\n\n")
			flusher.Flush()
		}
	}
}
