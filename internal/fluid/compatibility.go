package fluid

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
)

type CompatibilityRule struct {
	FluidType      string `json:"fluid_type"`
	Precipitation  string `json:"precipitation"`
	MinimumPercent int    `json:"minimum_percent"`
	MaximumPercent int    `json:"maximum_percent"`
	MinimumTempC   int    `json:"minimum_temp_c"`
}

func (r CompatibilityRule) Validate() error {
	if r.FluidType == "" || r.Precipitation == "" {
		return errors.New("fluid and precipitation are required")
	}
	if r.MinimumPercent < 0 || r.MaximumPercent > 100 || r.MinimumPercent > r.MaximumPercent {
		return errors.New("invalid fluid percentage range")
	}
	return nil
}

type CompatibilityTable struct {
	mu      sync.RWMutex
	path    string
	rules   []CompatibilityRule
	once    sync.Once
	loadErr error
}

func NewCompatibilityTable(path string) *CompatibilityTable {
	return &CompatibilityTable{path: path}
}

func (t *CompatibilityTable) Load() error {
	t.once.Do(func() {
		t.loadErr = t.load()
	})
	return t.loadErr
}

func (t *CompatibilityTable) load() error {
	data, err := os.ReadFile(t.path)
	if err != nil {
		return fmt.Errorf("blend table unavailable: %w", err)
	}
	var rules []CompatibilityRule
	if err := json.Unmarshal(data, &rules); err != nil {
		return fmt.Errorf("decode blend table: %w", err)
	}
	if len(rules) == 0 {
		return errors.New("blend table has no rules")
	}
	for _, rule := range rules {
		if err := rule.Validate(); err != nil {
			return err
		}
	}
	t.mu.Lock()
	t.rules = append([]CompatibilityRule(nil), rules...)
	t.mu.Unlock()
	return nil
}

func (t *CompatibilityTable) Rules() ([]CompatibilityRule, error) {
	t.mu.RLock()
	rules := append([]CompatibilityRule(nil), t.rules...)
	t.mu.RUnlock()
	if len(rules) == 0 {
		if err := t.Load(); err != nil {
			return nil, err
		}
		t.mu.RLock()
		rules = append([]CompatibilityRule(nil), t.rules...)
		t.mu.RUnlock()
	}
	return rules, nil
}

func (t *CompatibilityTable) Match(fluidType, precipitation string, temperatureC float64) ([]CompatibilityRule, error) {
	rules, err := t.Rules()
	if err != nil {
		return nil, err
	}
	matches := make([]CompatibilityRule, 0)
	for _, rule := range rules {
		if rule.FluidType == fluidType && rule.Precipitation == precipitation && temperatureC >= float64(rule.MinimumTempC) {
			matches = append(matches, rule)
		}
	}
	if len(matches) == 0 {
		return nil, errors.New("no compatible blend rule")
	}
	return matches, nil
}
