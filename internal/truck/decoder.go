package truck

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/wyw14/cry-156/internal/model"
)

const TelemetryPrefix = "TELEMETRY "

var ErrUnknownTelemetryPrefix = errors.New("unknown telemetry prefix")

type Decoder struct{}

func NewDecoder() Decoder {
	return Decoder{}
}

func (Decoder) Decode(line []byte) (model.TelemetryFrame, error) {
	line = bytes.TrimSpace(line)
	if !bytes.HasPrefix(line, []byte(TelemetryPrefix)) {
		return model.TelemetryFrame{}, fmt.Errorf("%w: %q", ErrUnknownTelemetryPrefix, firstToken(line))
	}
	payload := bytes.TrimSpace(bytes.TrimPrefix(line, []byte(TelemetryPrefix)))
	if len(payload) == 0 {
		return model.TelemetryFrame{}, errors.New("telemetry payload is empty")
	}
	var frame model.TelemetryFrame
	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&frame); err != nil {
		return model.TelemetryFrame{}, fmt.Errorf("decode telemetry: %w", err)
	}
	if err := frame.Validate(); err != nil {
		return model.TelemetryFrame{}, fmt.Errorf("validate telemetry: %w", err)
	}
	return frame, nil
}

func firstToken(line []byte) string {
	fields := bytes.Fields(line)
	if len(fields) == 0 {
		return ""
	}
	if len(fields[0]) > 32 {
		return string(fields[0][:32])
	}
	return string(fields[0])
}
