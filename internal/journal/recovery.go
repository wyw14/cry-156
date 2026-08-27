package journal

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"

	"github.com/wyw14/cry-156/internal/model"
)

func (s *Store) LoadSnapshots() ([]model.Operation, error) {
	paths, err := filepath.Glob(filepath.Join(s.dir, "snapshots", "*.json"))
	if err != nil {
		return nil, err
	}
	operations := make([]model.Operation, 0, len(paths))
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		var operation model.Operation
		if err := json.Unmarshal(data, &operation); err != nil {
			return nil, err
		}
		if err := operation.Validate(); err != nil {
			return nil, err
		}
		operations = append(operations, operation)
	}
	sort.Slice(operations, func(i, j int) bool { return operations[i].CreatedAt.Before(operations[j].CreatedAt) })
	return operations, nil
}

func RebuildState(events []Event, operation model.Operation) (model.Operation, error) {
	for _, event := range events {
		if event.OperationID != operation.ID {
			continue
		}
		if event.Kind == "state_changed" {
			var updated model.Operation
			if err := event.Decode(&updated); err != nil {
				return model.Operation{}, err
			}
			if updated.ID == operation.ID {
				operation = updated
			}
		}
	}
	return operation, nil
}
