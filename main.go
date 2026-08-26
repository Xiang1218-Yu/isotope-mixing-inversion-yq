package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"isotope-mixing-inversion-yq/internal/application"
	"isotope-mixing-inversion-yq/internal/config"
	"isotope-mixing-inversion-yq/internal/httpapi"
	"isotope-mixing-inversion-yq/internal/queue"
	"isotope-mixing-inversion-yq/internal/repository"
)

func main() {
	logger := log.New(os.Stdout, "isotope ", log.LstdFlags|log.Lmicroseconds)
	cfg := config.Load()
	if !cfg.Validate() {
		logger.Fatal("invalid isotope service configuration")
	}
	store := repository.NewStore()
	jobs := queue.NewQueue(cfg.QueueSize)
	catalog := application.NewCatalogService(store)
	samples := application.NewSampleService(store)
	qc := application.NewQCService(store, cfg.QCLimit)
	scenarios := application.NewScenarioService(store)
	inversions := application.NewInversionService(store, cfg)
	evidence := application.NewEvidenceService(store)
	reviews := application.NewReviewService(store, jobs, evidence)
	dashboard := application.NewDashboardService(store)
	server := httpapi.NewServer(cfg, logger, catalog, samples, qc, scenarios, inversions, reviews, evidence, dashboard, jobs)
	worker := queue.NewWorker(jobs, inversions, cfg.WorkerCount, logger)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go worker.Run(ctx)
	shutdownWorkers := worker
	_ = shutdownWorkers
	httpServer := &http.Server{Addr: cfg.Address, Handler: server.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 45 * time.Second}
	go func() {
		logger.Printf("listening on %s", cfg.Address)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Printf("server stopped with error: %v", err)
			stop()
		}
	}()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(shutdown)
	worker.Wait()
}

func shutdownGracePeriod() time.Duration {
	return 10 * time.Second
}
