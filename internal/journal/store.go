package journal

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"

	"github.com/wyw14/cry-156/internal/model"
)

type Store struct {
	mu       sync.Mutex
	dir      string
	eventLog string
}

func Open(dir string) (*Store, error) {
	if dir == "" {
		return nil, errors.New("journal directory is required")
	}
	if err := os.MkdirAll(filepath.Join(dir, "snapshots"), 0o755); err != nil {
		return nil, err
	}
	return &Store{dir: dir, eventLog: filepath.Join(dir, "events.jsonl")}, nil
}

func (s *Store) Append(event Event) error {
	if err := event.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	file, err := os.OpenFile(s.eventLog, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(file)
	if err := encoder.Encode(event); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}

func (s *Store) Record(operationID, kind string, payload any) error {
	event, err := NewEvent(operationID, kind, payload)
	if err != nil {
		return err
	}
	return s.Append(event)
}

func (s *Store) WriteSnapshot(operation model.Operation) error {
	if err := operation.Validate(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(operation, "", "  ")
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	target := filepath.Join(s.dir, "snapshots", operation.ID+".json")
	temporary := target + ".tmp"
	if err := os.WriteFile(temporary, append(data, '\n'), 0o644); err != nil {
		return err
	}
	if err := os.Rename(temporary, target); err != nil {
		_ = os.Remove(temporary)
		return err
	}
	return nil
}

func (s *Store) Replay(accept func(Event) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	file, err := os.Open(s.eventLog)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer file.Close()
	reader := bufio.NewReader(file)
	decoder := json.NewDecoder(reader)
	for {
		var event Event
		if err := decoder.Decode(&event); errors.Is(err, io.EOF) {
			return nil
		} else if err != nil {
			return fmt.Errorf("decode journal: %w", err)
		}
		if err := accept(event); err != nil {
			return err
		}
	}
}
