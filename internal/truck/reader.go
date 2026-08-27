package truck

import (
	"bufio"
	"errors"
	"fmt"
	"io"

	"github.com/wyw14/cry-156/internal/model"
)

type Reader struct {
	reader  *bufio.Reader
	decoder Decoder
	limit   int
}

func NewReader(source io.Reader) *Reader {
	return NewReaderSize(source, 4096, 1024*1024)
}

func NewReaderSize(source io.Reader, bufferSize, limit int) *Reader {
	if bufferSize < 16 {
		bufferSize = 16
	}
	if limit < bufferSize {
		limit = bufferSize
	}
	return &Reader{reader: bufio.NewReaderSize(source, bufferSize), decoder: NewDecoder(), limit: limit}
}

func (r *Reader) ReadOne() (model.TelemetryFrame, error) {
	line, err := r.readFullLine()
	if err != nil {
		return model.TelemetryFrame{}, err
	}
	return r.decoder.Decode(line)
}

func (r *Reader) ReadAll(accept func(model.TelemetryFrame) error) error {
	for {
		frame, err := r.ReadOne()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := accept(frame); err != nil {
			return err
		}
	}
}

func (r *Reader) readFullLine() ([]byte, error) {
	var line []byte
	for {
		fragment, isPrefix, err := r.reader.ReadLine()
		if err != nil {
			if errors.Is(err, io.EOF) && len(line) > 0 {
				return line, nil
			}
			return nil, err
		}
		if len(line)+len(fragment) > r.limit {
			return nil, fmt.Errorf("telemetry line exceeds %d bytes", r.limit)
		}
		line = append(line, fragment...)
		if !isPrefix {
			return line, nil
		}
	}
}
