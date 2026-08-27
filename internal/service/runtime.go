package service

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/wyw14/cry-156/internal/aircraft"
	"github.com/wyw14/cry-156/internal/bay"
	"github.com/wyw14/cry-156/internal/fluid"
	"github.com/wyw14/cry-156/internal/holdover"
	"github.com/wyw14/cry-156/internal/inspection"
	"github.com/wyw14/cry-156/internal/journal"
	"github.com/wyw14/cry-156/internal/model"
	"github.com/wyw14/cry-156/internal/operation"
	"github.com/wyw14/cry-156/internal/permit"
	"github.com/wyw14/cry-156/internal/runoff"
	"github.com/wyw14/cry-156/internal/spray"
	"github.com/wyw14/cry-156/internal/truck"
	"github.com/wyw14/cry-156/internal/weather"
)

type Config struct {
	DataDir           string
	FluidTablePath    string
	PumpCapacityLPM   int64
	RunoffLimitLiters int64
}

func DefaultConfig() Config {
	dataDir := os.Getenv("AERODEICE_DATA_DIR")
	if dataDir == "" {
		dataDir = "data"
	}
	fluidPath := os.Getenv("AERODEICE_FLUID_TABLE")
	if fluidPath == "" {
		fluidPath = filepath.Join("config", "fluid-compatibility.json")
	}
	return Config{DataDir: dataDir, FluidTablePath: fluidPath, PumpCapacityLPM: 240, RunoffLimitLiters: 15000}
}

type Runtime struct {
	startedAt   time.Time
	catalog     *aircraft.Catalog
	bays        *bay.Registry
	fleet       *truck.Fleet
	dispatcher  *truck.Dispatcher
	coordinator *operation.Coordinator
	operations  *operation.Store
	weather     *operation.WeatherGate
	stations    *weather.StationStore
	receiver    *weather.Receiver
	inspections *inspection.Store
	rechecks    *inspection.RecheckQueue
	holdovers   *holdover.Registry
	calculator  *holdover.Calculator
	permits     *permit.Registry
	issuer      *permit.Issuer
	runoff      *runoff.Controller
	monitor     *runoff.Monitor
	retention   *runoff.Retention
	journal     *journal.Store
	spray       *spray.Controller
	selector    *spray.TruckSelector
}

func NewRuntime(config Config) (*Runtime, error) {
	if config.DataDir == "" || config.FluidTablePath == "" {
		return nil, errors.New("data directory and fluid table are required")
	}
	profiles, err := aircraft.DefaultProfiles()
	if err != nil {
		return nil, err
	}
	catalog, err := aircraft.NewCatalog(profiles)
	if err != nil {
		return nil, err
	}
	journalStore, err := journal.Open(config.DataDir)
	if err != nil {
		return nil, err
	}
	bayRegistry := bay.DefaultRegistry()
	fleet := truck.DefaultFleet()
	dispatcher := truck.NewDispatcher(fleet)
	table := fluid.NewCompatibilityTable(config.FluidTablePath)
	if err := table.Load(); err != nil {
		return nil, err
	}
	admission := fluid.NewAdmission(config.PumpCapacityLPM)
	mixer := fluid.NewMixer(admission, fluid.NewValidator(table))
	planner := spray.NewPlanner(spray.NewInventory(dispatcher))
	starter := spray.NewStarter(mixer)
	sprayController := spray.NewController(planner, starter, dispatcher, journalStore)
	broadcaster := operation.NewBroadcaster()
	operationStore := operation.NewStore(broadcaster)
	stationStore := weather.NewStationStore()
	receiver := weather.NewReceiver()
	weatherGate := operation.NewWeatherGate(weather.DefaultEvaluator(), stationStore)
	assigner := bay.NewAssigner(bayRegistry)
	coordinator := operation.NewCoordinator(operationStore, catalog, assigner, sprayController, weatherGate, journalStore)
	permitRegistry := permit.NewRegistry()
	runtime := &Runtime{
		startedAt: time.Now().UTC(), catalog: catalog, bays: bayRegistry, fleet: fleet,
		dispatcher: dispatcher, coordinator: coordinator, operations: operationStore,
		weather: weatherGate, stations: stationStore, receiver: receiver, inspections: inspection.NewStore(),
		rechecks: inspection.NewRecheckQueue(), holdovers: holdover.NewRegistry(), calculator: holdover.DefaultCalculator(),
		permits: permitRegistry, issuer: permit.NewIssuer(permitRegistry),
		runoff: runoff.NewController(bayRegistry, dispatcher, journalStore), monitor: runoff.NewMonitor(config.RunoffLimitLiters),
		retention: runoff.NewRetention(30 * 24 * time.Hour), journal: journalStore,
		spray: sprayController, selector: spray.NewTruckSelector(fleet),
	}
	if err := runtime.restore(); err != nil {
		return nil, err
	}
	return runtime, nil
}

func (r *Runtime) restore() error {
	operations, err := r.journal.LoadSnapshots()
	if err != nil {
		return err
	}
	events := make([]journal.Event, 0)
	if err := r.journal.Replay(func(event journal.Event) error {
		events = append(events, event)
		return nil
	}); err != nil {
		return err
	}
	rebuilt := make([]model.Operation, 0, len(operations))
	for _, operationValue := range operations {
		current, err := journal.RebuildState(events, operationValue)
		if err != nil {
			return err
		}
		rebuilt = append(rebuilt, current)
	}
	return r.operations.Restore(rebuilt)
}

type Health struct {
	Status        string        `json:"status"`
	Uptime        time.Duration `json:"uptime"`
	Operations    int           `json:"operations"`
	Active        int           `json:"active_operations"`
	Bays          int           `json:"bays"`
	Trucks        int           `json:"trucks"`
	AircraftTypes int           `json:"aircraft_types"`
	PumpInUse     int64         `json:"pump_in_use_lpm"`
	PumpCapacity  int64         `json:"pump_capacity_lpm"`
	RunoffLiters  int64         `json:"runoff_liters"`
	WeatherFrames uint64        `json:"weather_frames"`
	WeatherClosed bool          `json:"weather_stream_closed"`
	ValidPermits  int           `json:"valid_permits"`
	RunningSprays int           `json:"running_sprays"`
	Subscriptions int           `json:"subscriptions"`
}

func (r *Runtime) Health() Health {
	operations := r.operations.List()
	active := 0
	running := 0
	for _, operationValue := range operations {
		if !model.TerminalState(operationValue.State) {
			active++
		}
		if r.spray.Running(operationValue.ID) {
			running++
		}
	}
	inUse, capacity := r.spray.Capacity()
	weatherFrames, weatherClosed := r.receiver.Stats()
	return Health{
		Status: "ok", Uptime: time.Since(r.startedAt), Operations: len(operations), Active: active,
		Bays: len(r.bays.List()), Trucks: len(r.fleet.List()), AircraftTypes: len(r.catalog.List()),
		PumpInUse: inUse, PumpCapacity: capacity, RunoffLiters: r.runoff.TotalLiters(),
		WeatherFrames: weatherFrames, WeatherClosed: weatherClosed, ValidPermits: len(r.permits.List()),
		RunningSprays: running, Subscriptions: r.operations.SubscriptionCount(),
	}
}
