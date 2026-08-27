package fluid

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRejectedBlendReturnsPumpCapacity(t *testing.T) {
	path := filepath.Join(t.TempDir(), "table.json")
	data := []byte(`[{"fluid_type":"TYPE_IV","precipitation":"snow","minimum_percent":40,"maximum_percent":70,"minimum_temp_c":-30}]`)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	table := NewCompatibilityTable(path)
	if err := table.Load(); err != nil {
		t.Fatal(err)
	}
	admission := NewAdmission(30)
	mixer := NewMixer(admission, NewValidator(table))
	rejected := BlendRequest{OperationID: "operation-05", FluidType: "TYPE_IV", FluidPercent: 10, FlowLPM: 30, TemperatureC: -5, Precipitation: "snow"}
	if _, err := mixer.Mix(context.Background(), rejected); err == nil {
		t.Fatal("invalid blend unexpectedly succeeded")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	valid := BlendRequest{OperationID: "operation-05-next", FluidType: "TYPE_IV", FluidPercent: 50, FlowLPM: 30, TemperatureC: -5, Precipitation: "snow"}
	if _, err := mixer.Mix(ctx, valid); err != nil {
		t.Fatalf("normal blend could not use returned capacity: %v", err)
	}
}
