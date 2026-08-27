package aircraft

import (
	"errors"
	"sort"
	"sync"

	"github.com/wyw14/cry-156/internal/model"
)

var ErrUnknownAircraft = errors.New("unknown aircraft type")

type Catalog struct {
	mu       sync.RWMutex
	profiles map[string]model.AircraftProfile
}

func NewCatalog(profiles []model.AircraftProfile) (*Catalog, error) {
	catalog := &Catalog{profiles: make(map[string]model.AircraftProfile, len(profiles))}
	for _, profile := range profiles {
		if err := catalog.Put(profile); err != nil {
			return nil, err
		}
	}
	return catalog, nil
}

func (c *Catalog) Put(profile model.AircraftProfile) error {
	if err := profile.Validate(); err != nil {
		return err
	}
	profile.TypeCode = NormalizeTypeCode(profile.TypeCode)
	c.mu.Lock()
	c.profiles[profile.TypeCode] = profile
	c.mu.Unlock()
	return nil
}

func (c *Catalog) Get(typeCode string) (model.AircraftProfile, error) {
	c.mu.RLock()
	profile, ok := c.profiles[NormalizeTypeCode(typeCode)]
	c.mu.RUnlock()
	if !ok {
		return model.AircraftProfile{}, ErrUnknownAircraft
	}
	profile.RequiredZones = append([]model.SurfaceZone(nil), profile.RequiredZones...)
	return profile, nil
}

func (c *Catalog) List() []model.AircraftProfile {
	c.mu.RLock()
	profiles := make([]model.AircraftProfile, 0, len(c.profiles))
	for _, profile := range c.profiles {
		profile.RequiredZones = append([]model.SurfaceZone(nil), profile.RequiredZones...)
		profiles = append(profiles, profile)
	}
	c.mu.RUnlock()
	sort.Slice(profiles, func(i, j int) bool { return profiles[i].TypeCode < profiles[j].TypeCode })
	return profiles
}
