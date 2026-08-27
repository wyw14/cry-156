package api

import (
	"net/http"
	"path/filepath"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/wyw14/cry-156/internal/service"
)

type Server struct {
	runtime *service.Runtime
	webRoot string
}

func NewServer(runtime *service.Runtime, webRoot string) *Server {
	if webRoot == "" {
		webRoot = "web"
	}
	return &Server{runtime: runtime, webRoot: filepath.Clean(webRoot)}
}

func (s *Server) Router() http.Handler {
	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Recoverer)
	router.Get("/healthz", s.health)
	router.Route("/api", func(api chi.Router) {
		api.Get("/operations", s.listOperations)
		api.Post("/operations", s.createOperation)
		api.Get("/operations/stream", s.operationStream)
		api.Get("/operations/{operationID}", s.operationStatus)
		api.Post("/operations/{operationID}/move", s.moveAircraft)
		api.Post("/operations/{operationID}/preview", s.previewSpray)
		api.Post("/operations/{operationID}/emergency", s.emergencyStop)
		api.Post("/operations/{operationID}/inspection", s.submitInspection)
		api.Post("/operations/{operationID}/recheck", s.requestRecheck)
		api.Post("/operations/{operationID}/recheck/complete", s.completeRecheck)
		api.Post("/operations/{operationID}/weather/pull", s.pullWeather)
		api.Post("/operations/{operationID}/permit", s.issuePermit)
		api.Post("/operations/{operationID}/release", s.releaseOperation)
		api.Get("/bays", s.listBays)
		api.Get("/trucks", s.listTrucks)
		api.Get("/trucks/{truckID}", s.truckStatus)
		api.Post("/trucks/telemetry", s.ingestTelemetry)
		api.Get("/holdover", s.listHoldover)
		api.Get("/inspections", s.listInspections)
		api.Get("/permits", s.listPermits)
		api.Get("/weather", s.listWeather)
		api.Post("/weather", s.ingestWeather)
		api.Get("/incidents", s.listIncidents)
		api.Get("/runoff", s.listRunoff)
	})
	files := http.StripPrefix("/web/", http.FileServer(http.Dir(s.webRoot)))
	router.Handle("/web/*", files)
	router.Get("/", func(writer http.ResponseWriter, request *http.Request) {
		http.Redirect(writer, request, "/web/bays.html", http.StatusTemporaryRedirect)
	})
	return router
}

func (s *Server) health(writer http.ResponseWriter, _ *http.Request) {
	writeJSON(writer, http.StatusOK, s.runtime.Health())
}
