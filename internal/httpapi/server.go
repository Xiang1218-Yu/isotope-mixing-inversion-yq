package httpapi

import (
	"log"
	"net/http"

	"isotope-mixing-inversion-yq/internal/application"
	"isotope-mixing-inversion-yq/internal/config"
	"isotope-mixing-inversion-yq/internal/queue"
)

type Server struct {
	handler http.Handler
}

func NewServer(cfg config.Config, logger *log.Logger, catalog *application.CatalogService, samples *application.SampleService, qc *application.QCService, scenarios *application.ScenarioService, inversions *application.InversionService, reviews *application.ReviewService, evidence *application.EvidenceService, dashboard *application.DashboardService, jobs *queue.Queue) *Server {
	handlers := NewHandlers(catalog, samples, qc, scenarios, inversions, reviews, evidence, dashboard)
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", handlers.health)
	mux.HandleFunc("/v1/panels", handlers.panels)
	mux.HandleFunc("/v1/panels/", handlers.panelSubresource)
	mux.HandleFunc("/v1/samples", handlers.samples)
	mux.HandleFunc("/v1/runs", handlers.runs)
	mux.HandleFunc("/v1/qc", handlers.qualityControl)
	mux.HandleFunc("/v1/models", handlers.models)
	mux.HandleFunc("/v1/scenarios", handlers.scenarios)
	mux.HandleFunc("/v1/inversions", handlers.inversions)
	mux.HandleFunc("/v1/results", handlers.results)
	mux.HandleFunc("/v1/results/", handlers.resultSubresource)
	mux.HandleFunc("/v1/reviews", handlers.reviews)
	mux.HandleFunc("/v1/recompute", handlers.recompute)
	mux.HandleFunc("/v1/dashboard", handlers.dashboard)
	mux.HandleFunc("/v1/jobs", handlers.jobCollection)
	mux.HandleFunc("/v1/jobs/", handlers.job)
	mux.HandleFunc("/v1/evidence/", handlers.evidenceBundle)
	return &Server{handler: withRequestID(withRateLimit(withLogging(mux, logger), cfg.RequestBurst, cfg.RequestWindow))}
}

func (s *Server) Handler() http.Handler {
	return s.handler
}
