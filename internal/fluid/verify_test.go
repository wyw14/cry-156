package fluid

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFluidTableCanRecoverAfterTransientLoadFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "compatibility.json")
	table := NewCompatibilityTable(path)
	if err := table.Load(); err == nil {
		t.Fatal("missing table unexpectedly loaded")
	}
	data := []byte(`[{"fluid_type":"TYPE_IV","precipitation":"snow","minimum_percent":40,"maximum_percent":70,"minimum_temp_c":-30}]`)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := table.Load(); err != nil {
		t.Fatalf("table did not recover after file restoration: %v", err)
	}
	rules, err := table.Rules()
	if err != nil || len(rules) != 1 {
		t.Fatalf("recovered table has %d rules and error %v", len(rules), err)
	}
}
