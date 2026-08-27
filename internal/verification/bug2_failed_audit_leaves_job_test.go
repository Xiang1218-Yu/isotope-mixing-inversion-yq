package verification

import (
	"testing"

	"isotope-mixing-inversion-yq/internal/application"
	"isotope-mixing-inversion-yq/internal/domain"
	"isotope-mixing-inversion-yq/internal/queue"
	"isotope-mixing-inversion-yq/internal/repository"
)

func TestBug2FailedAuditLeavesJob(t *testing.T) {
	store := repository.NewStore()
	_ = store.SaveSample(domain.MixtureSample{ID:"sample-1", PanelID:"panel-1"}, 0)
	_ = store.SaveScenario(domain.MixingScenario{ID:"scenario-1", SampleID:"sample-1", PanelID:"panel-1", ModelID:"model-1"}, 0)
	jobs := queue.NewQueue(4)
	service := application.NewReviewService(store, jobs)
	if _, err := service.EnqueueRecompute(application.RecomputeRequest{SampleID:"sample-1", ScenarioID:"scenario-1", IdempotencyKey:"retry-me"}, ""); err == nil { t.Fatal("expected audit validation error") }
	if got := len(jobs.List()); got != 0 { t.Fatalf("failed request left %d queued job(s)", got) }
}

func TestBug2AuditedEnqueue(t *testing.T) {
	store := repository.NewStore()
	_ = store.SaveSample(domain.MixtureSample{ID:"sample-1", PanelID:"panel-1"}, 0)
	_ = store.SaveScenario(domain.MixingScenario{ID:"scenario-1", SampleID:"sample-1", PanelID:"panel-1", ModelID:"model-1"}, 0)
	jobs := queue.NewQueue(4)
	service := application.NewReviewService(store, jobs)
	if _, err := service.EnqueueRecompute(application.RecomputeRequest{SampleID:"sample-1", ScenarioID:"scenario-1"}, "analyst"); err != nil { t.Fatal(err) }
	if got := len(jobs.List()); got != 1 { t.Fatalf("expected one queued job, got %d", got) }
}
